package inert

import (
	"time"

	"tankfarm/internal/model"
)

type VentControl interface {
	VentOpen() error
	VentClose() error
	VentIsOpen() bool
}

func (n *Inert) Alarm(tankID string, vent VentControl) error {
	n.mu.Lock()
	state, ok := n.states[tankID]
	if !ok {
		n.mu.Unlock()
		return model.ErrUnknownTank
	}
	state.Alarm = true
	state.Confirmed = false
	n.states[tankID] = state
	n.mu.Unlock()
	if err := vent.VentOpen(); err != nil {
		return err
	}
	n.bus.Publish(model.Event{
		Type:  model.EventAlarmRaised,
		At:    time.Now().Unix(),
		Value: model.InertEvent{TankID: tankID, Alarm: true},
	})
	return nil
}

func (n *Inert) AlarmClear(tankID string, vent VentControl) error {
	n.mu.Lock()
	state, ok := n.states[tankID]
	if !ok {
		n.mu.Unlock()
		return model.ErrUnknownTank
	}
	state.Alarm = false
	state.Confirmed = state.Pressure >= model.InertLowKPa && state.Pressure <= model.InertHighKPa
	n.states[tankID] = state
	n.mu.Unlock()
	if err := n.ReleaseVentLatch(tankID, vent); err != nil {
		return err
	}
	n.bus.Publish(model.Event{
		Type:  model.EventAlarmCleared,
		At:    time.Now().Unix(),
		Value: model.InertEvent{TankID: tankID, Alarm: false},
	})
	return nil
}
