package verifycase

import (
	"testing"

	"tankfarm/internal/event"
	"tankfarm/internal/model"
	"tankfarm/internal/tank"
)

type recordingSwitcher struct {
	newOpened      bool
	closeBeforeOpen bool
}

func (r *recordingSwitcher) SwitchOpen(target model.ValvePosition) error {
	r.newOpened = true
	return nil
}

func (r *recordingSwitcher) SwitchClose(target model.ValvePosition) error {
	if !r.newOpened {
		r.closeBeforeOpen = true
	}
	return nil
}

func (r *recordingSwitcher) PositionOf(id string) string {
	if id == model.ValveIDOldTank {
		return model.PositionOpen
	}
	return model.PositionClosed
}

func TestTkmSwitchOrder(t *testing.T) {
	bus := event.NewBus()
	newTank := tank.NewTank(model.TankIDNew, "new tank", 10000)
	oldTank := tank.NewTank(model.TankIDOld, "old tank", 10000)
	first := &recordingSwitcher{}
	if err := tank.Handoff(bus, first, newTank, oldTank); err != nil {
		t.Fatal(err)
	}
	if first.closeBeforeOpen {
		t.Fatal("changeover closed the old tank before the new tank opened")
	}
	second := &recordingSwitcher{}
	if err := tank.RetryHandoff(bus, second, newTank, oldTank); err != nil {
		t.Fatal(err)
	}
	if second.closeBeforeOpen {
		t.Fatal("retry path closed the old tank before the new tank opened")
	}
}
