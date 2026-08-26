package tank

import (
	"errors"
	"testing"

	"tankfarm/internal/event"
	"tankfarm/internal/model"
)

// fakeSwitcher records every open/close call in order so tests can assert
// that the changeover never dead-heads the pump by closing the old valve
// before the new valve is open.
type fakeSwitcher struct {
	positions map[string]string
	calls     []string
	openErr   error
	closeErr  error
}

func newFakeSwitcher() *fakeSwitcher {
	return &fakeSwitcher{positions: map[string]string{}}
}

func (f *fakeSwitcher) SwitchOpen(target model.ValvePosition) error {
	if f.openErr != nil {
		return f.openErr
	}
	f.positions[target.ID] = model.PositionOpen
	f.calls = append(f.calls, "open:"+target.ID)
	return nil
}

func (f *fakeSwitcher) SwitchClose(target model.ValvePosition) error {
	if f.closeErr != nil {
		return f.closeErr
	}
	f.positions[target.ID] = model.PositionClosed
	f.calls = append(f.calls, "close:"+target.ID)
	return nil
}

func (f *fakeSwitcher) PositionOf(id string) string {
	if p, ok := f.positions[id]; ok {
		return p
	}
	return model.PositionClosed
}

// TestHandoffOpensBeforeClose verifies the new tank valve is opened before
// the old tank valve is closed. Closing the old valve first would dead-head
// the pump, spiking discharge pressure and damaging the mechanical seal.
func TestHandoffOpensBeforeClose(t *testing.T) {
	bus := event.NewBus()
	sw := newFakeSwitcher()
	oldTank := NewTank(model.TankIDOld, "old tank", 10000)
	newTank := NewTank(model.TankIDNew, "new tank", 10000)

	if err := Handoff(bus, sw, newTank, oldTank); err != nil {
		t.Fatalf("Handoff failed: %v", err)
	}

	newID := newTank.Position().ID
	oldID := oldTank.Position().ID

	// The first changeover action must be opening the new tank valve; the
	// old valve must not be closed until the new path is established.
	first := sw.calls[0]
	if first != "open:"+newID {
		t.Fatalf("expected first action open:%s, got %q", newID, first)
	}
	closeIdx, openIdx := -1, -1
	for i, c := range sw.calls {
		if c == "close:"+oldID {
			closeIdx = i
		}
		if c == "open:"+newID {
			openIdx = i
		}
	}
	if closeIdx >= 0 && openIdx >= closeIdx {
		t.Fatalf("old valve closed at %d before new valve opened at %d", closeIdx, openIdx)
	}
}

func TestRetryHandoffOpensBeforeClose(t *testing.T) {
	bus := event.NewBus()
	sw := newFakeSwitcher()
	oldTank := NewTank(model.TankIDOld, "old tank", 10000)
	newTank := NewTank(model.TankIDNew, "new tank", 10000)
	// Pretend the changeover was interrupted mid-way: both valves closed.
	sw.positions[newTank.Position().ID] = model.PositionClosed
	sw.positions[oldTank.Position().ID] = model.PositionClosed

	if err := RetryHandoff(bus, sw, newTank, oldTank); err != nil {
		t.Fatalf("RetryHandoff failed: %v", err)
	}

	newID := newTank.Position().ID
	oldID := oldTank.Position().ID

	closeIdx, openIdx := -1, -1
	for i, c := range sw.calls {
		if c == "close:"+oldID {
			closeIdx = i
		}
		if c == "open:"+newID {
			openIdx = i
		}
	}
	if openIdx < 0 {
		t.Fatalf("new tank valve never opened")
	}
	if closeIdx >= 0 && openIdx >= closeIdx {
		t.Fatalf("old valve closed at %d before new valve opened at %d", closeIdx, openIdx)
	}
	if sw.PositionOf(newID) != model.PositionOpen {
		t.Fatalf("new tank valve not open after changeover")
	}
	if sw.PositionOf(oldID) != model.PositionClosed {
		t.Fatalf("old tank valve not closed after changeover")
	}
}

// TestHandoffSkipsOldCloseIfNewOpenFails ensures that when the new valve
// cannot be opened, the old valve is left open rather than dead-heading
// the pump against a closed downstream path.
func TestHandoffSkipsOldCloseIfNewOpenFails(t *testing.T) {
	bus := event.NewBus()
	sw := newFakeSwitcher()
	sw.openErr = errors.New("actuator jam")
	oldTank := NewTank(model.TankIDOld, "old tank", 10000)
	newTank := NewTank(model.TankIDNew, "new tank", 10000)

	err := Handoff(bus, sw, newTank, oldTank)
	if err == nil {
		t.Fatal("expected Handoff to return error when open fails")
	}
	for _, c := range sw.calls {
		if c == "close:"+oldTank.Position().ID {
			t.Fatalf("old valve closed even though new valve failed to open: %v", sw.calls)
		}
	}
}
