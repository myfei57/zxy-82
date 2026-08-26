package pump

import (
	"time"

	"tankfarm/internal/model"
)

func (p *Pump) Stop(gate EsdGate) error {
	p.mu.Lock()
	p.running = false
	p.mu.Unlock()
	if err := gate.CloseEsd(); err != nil {
		return err
	}
	p.bus.Publish(model.Event{
		Type:  model.EventPumpStopped,
		At:    time.Now().Unix(),
		Value: model.PumpEvent{PumpID: p.id, Running: false},
	})
	return nil
}
