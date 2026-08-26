package inlet

import (
	"testing"

	"tankfarm/internal/event"
	"tankfarm/internal/model"
)

type fakeChecker struct {
	confirmed bool
	err       error
	tankID    string
	calls     int
}

func (f *fakeChecker) Check(tankID string) (bool, error) {
	f.tankID = tankID
	f.calls++
	return f.confirmed, f.err
}

type fakeOpener struct {
	opened   bool
	openErr  error
}

func (f *fakeOpener) OpenValve(id string) error {
	if f.openErr != nil {
		return f.openErr
	}
	f.opened = true
	return nil
}

func (f *fakeOpener) CloseValve(id string) error { return nil }

func newInlet() *Inlet {
	return NewInlet(model.TankIDMain, model.ValveIDInlet, event.NewBus(), nil)
}

func TestOpenBlocksWhenInertNotConfirmed(t *testing.T) {
	in := newInlet()
	opener := &fakeOpener{}
	checker := &fakeChecker{confirmed: false}
	if err := in.Open(model.TankIDMain, checker, opener); err != model.ErrInertNotConfirmed {
		t.Fatalf("expected ErrInertNotConfirmed, got %v", err)
	}
	if opener.opened {
		t.Fatal("inlet valve must not open when inert pressure is not confirmed")
	}
	if in.OpenState() {
		t.Fatal("inlet must not be marked open when inert pressure is not confirmed")
	}
	if checker.tankID != model.TankIDMain {
		t.Fatalf("inert check ran against %q, want %q", checker.tankID, model.TankIDMain)
	}
}

func TestOpenChecksInertBeforeValve(t *testing.T) {
	in := newInlet()
	opener := &fakeOpener{}
	checker := &fakeChecker{err: model.ErrUnknownTank}
	if err := in.Open(model.TankIDMain, checker, opener); err != model.ErrUnknownTank {
		t.Fatalf("expected ErrUnknownTank, got %v", err)
	}
	if opener.opened {
		t.Fatal("inlet valve must not open when inert check errors")
	}
}

func TestOpenProceedsWhenInertConfirmed(t *testing.T) {
	in := newInlet()
	opener := &fakeOpener{}
	checker := &fakeChecker{confirmed: true}
	if err := in.Open(model.TankIDMain, checker, opener); err != nil {
		t.Fatalf("expected open to succeed, got %v", err)
	}
	if !opener.opened {
		t.Fatal("inlet valve must open when inert pressure is confirmed")
	}
	if !in.OpenState() {
		t.Fatal("inlet must be marked open after successful open")
	}
	if checker.calls != 1 {
		t.Fatalf("expected exactly one inert check, got %d", checker.calls)
	}
}
