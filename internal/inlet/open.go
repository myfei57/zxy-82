package inlet

import (
	"time"

	"tankfarm/internal/model"
)

type InertChecker interface {
	Check(tankID string) (bool, error)
}

type ValveOpener interface {
	OpenValve(id string) error
	CloseValve(id string) error
}

func (in *Inlet) Open(tankID string, checker InertChecker, opener ValveOpener) error {
	confirmed, err := checker.Check(in.tankID)
	if err != nil {
		return err
	}
	if !confirmed {
		return model.ErrInertNotConfirmed
	}
	if err := opener.OpenValve(in.valveID); err != nil {
		return err
	}
	in.markOpen()
	in.bus.Publish(model.Event{
		Type:  model.EventInletOpened,
		At:    time.Now().Unix(),
		Value: model.InletEvent{TankID: tankID, Open: true},
	})
	return nil
}
