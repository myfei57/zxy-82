package inlet

import (
	"time"

	"tankfarm/internal/model"
)

type LatchControl interface {
	Active() bool
	Clear() error
}

func (in *Inlet) Release(tankID string) error {
	if in.latch.Active() {
		if err := in.latch.Clear(); err != nil {
			return err
		}
	}
	in.markOpen()
	in.bus.Publish(model.Event{
		Type:  model.EventInletReleased,
		At:    time.Now().Unix(),
		Value: model.InletEvent{TankID: tankID, Open: true},
	})
	return nil
}
