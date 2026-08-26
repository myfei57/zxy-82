package esd

import (
	"time"

	"tankfarm/internal/model"
	"tankfarm/internal/pump"
)

type LevelReader interface {
	High(tankID string) (bool, error)
}

func (e *Esd) Trip(reader LevelReader, esdValve pump.EsdGate, p *pump.Pump) error {
	high, err := reader.High(e.tankID)
	if err != nil {
		return err
	}
	if !high {
		return nil
	}
	e.mu.Lock()
	e.state.TripCount++
	e.state.Latched = true
	e.mu.Unlock()
	if err := p.Stop(esdValve); err != nil {
		return err
	}
	e.bus.Publish(model.Event{
		Type:  model.EventEsdClosed,
		At:    time.Now().Unix(),
		Value: model.EsdEvent{TankID: e.tankID, Latched: true},
	})
	return nil
}

func (e *Esd) ReTrip(reader LevelReader, esdValve pump.EsdGate, p *pump.Pump) error {
	high, err := reader.High(e.tankID)
	if err != nil {
		return err
	}
	if !high {
		return nil
	}
	if esdValve.EsdClosed() && !p.Running() {
		return nil
	}
	e.mu.Lock()
	e.state.TripCount++
	e.state.Latched = true
	e.mu.Unlock()
	if err := p.Stop(esdValve); err != nil {
		return err
	}
	return nil
}
