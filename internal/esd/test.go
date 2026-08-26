package esd

import (
	"time"

	"tankfarm/internal/model"
)

func (e *Esd) TestStart(latch LatchSetter) error {
	if err := latch.Set(); err != nil {
		return err
	}
	e.mu.Lock()
	e.state.TestActive = true
	e.state.Latched = true
	e.mu.Unlock()
	e.bus.Publish(model.Event{
		Type:  model.EventLatchSet,
		At:    time.Now().Unix(),
		Value: model.EsdEvent{TankID: e.tankID, Latched: true},
	})
	return nil
}
