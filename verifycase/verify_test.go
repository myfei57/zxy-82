package verifycase

import (
	"errors"
	"testing"

	"tankfarm/internal/esd"
	"tankfarm/internal/event"
	"tankfarm/internal/model"
	"tankfarm/internal/pump"
)

type failingEsdGate struct{}

func (failingEsdGate) CloseEsd() error {
	return errors.New("esd close failed")
}

func (failingEsdGate) EsdClosed() bool {
	return false
}

type highReader struct{}

func (highReader) High(tankID string) (bool, error) {
	return true, nil
}

type startablePersister struct{}

func (startablePersister) PersistValvePositions() error {
	return nil
}

func (startablePersister) LoadValvePosition(id string) (model.ValvePosition, error) {
	return model.ValvePosition{ID: id, Name: id, Position: model.PositionOpen, Persisted: true}, nil
}

func TestTkmOverfillOrder(t *testing.T) {
	bus := event.NewBus()
	tripEsd := esd.NewEsd(model.TankIDMain, bus)
	first := pump.NewPump(model.PumpIDTransferA, "transfer pump A", model.ValveIDInlet, bus)
	if err := first.Start(startablePersister{}); err != nil {
		t.Fatal(err)
	}
	gate := failingEsdGate{}
	if err := tripEsd.Trip(highReader{}, gate, first); err == nil {
		t.Fatal("trip must fail when the esd valve cannot close")
	}
	if !first.Running() {
		t.Fatal("pump stopped before the esd valve closed on the trip path")
	}
	second := pump.NewPump(model.PumpIDTransferA, "transfer pump A", model.ValveIDInlet, bus)
	if err := second.Start(startablePersister{}); err != nil {
		t.Fatal(err)
	}
	if err := tripEsd.ReTrip(highReader{}, gate, second); err == nil {
		t.Fatal("re-trip must fail when the esd valve cannot close")
	}
	if !second.Running() {
		t.Fatal("pump stopped before the esd valve closed on the re-trip path")
	}
}
