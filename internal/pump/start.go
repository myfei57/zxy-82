package pump

import (
	"time"

	"tankfarm/internal/model"
)

func (p *Pump) Start(persister ValvePersister) error {
	p.mu.Lock()
	if p.running {
		p.mu.Unlock()
		return model.ErrAlreadyRunning
	}
	p.mu.Unlock()
	if err := persister.PersistValvePositions(); err != nil {
		return err
	}
	pos, err := persister.LoadValvePosition(p.valveID)
	if err != nil {
		return err
	}
	if pos.Position != model.PositionOpen {
		return model.ErrValveNotOpen
	}
	p.mu.Lock()
	p.running = true
	p.mu.Unlock()
	p.bus.Publish(model.Event{
		Type:  model.EventPumpStarted,
		At:    time.Now().Unix(),
		Value: model.PumpEvent{PumpID: p.id, Running: true},
	})
	return nil
}
