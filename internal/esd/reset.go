package esd

import (
	"time"

	"tankfarm/internal/model"
)

func (e *Esd) TestReset(release ReleaseGate) error {
	if err := release.Release(e.tankID); err != nil {
		return err
	}
	e.mu.Lock()
	e.state.TestActive = false
	e.state.Latched = false
	e.mu.Unlock()
	e.bus.Publish(model.Event{
		Type:  model.EventLatchCleared,
		At:    time.Now().Unix(),
		Value: model.EsdEvent{TankID: e.tankID, Latched: false},
	})
	return nil
}
