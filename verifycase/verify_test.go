package verifycase

import (
	"testing"

	"tankfarm/internal/event"
	"tankfarm/internal/inlet"
	"tankfarm/internal/model"
)

type unconfirmedChecker struct{}

func (unconfirmedChecker) Check(tankID string) (bool, error) {
	return false, nil
}

type recordingOpener struct {
	opened bool
	closed bool
}

func (r *recordingOpener) OpenValve(id string) error {
	r.opened = true
	return nil
}

func (r *recordingOpener) CloseValve(id string) error {
	r.closed = true
	return nil
}

func TestTkmFillAfterInertCheck(t *testing.T) {
	bus := event.NewBus()
	inletSvc := inlet.NewInlet(model.TankIDMain, model.ValveIDInlet, bus, nil)
	checker := unconfirmedChecker{}
	opener := &recordingOpener{}
	if err := inletSvc.Open(model.TankIDMain, checker, opener); err == nil {
		t.Fatal("fill path opened the inlet before the inert pressure was confirmed")
	}
	if opener.opened {
		t.Fatal("fill path opened the valve without inert confirmation")
	}
	opener.opened = false
	if err := inletSvc.Refill(model.TankIDMain, checker, opener); err == nil {
		t.Fatal("refill path opened the inlet before the inert pressure was confirmed")
	}
	if opener.opened {
		t.Fatal("refill path opened the valve without inert confirmation")
	}
}
