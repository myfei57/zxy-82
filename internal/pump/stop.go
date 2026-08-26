package pump

import (
	"time"

	"tankfarm/internal/model"
)

func (p *Pump) Stop(gate EsdGate) error {
	if !gate.EsdClosed() {
		if err := gate.CloseEsd(); err != nil {
			return err
		}
	}
	p.mu.Lock()
	p.running = false
	p.mu.Unlock()
	p.bus.Publish(model.Event{
		Type:  model.EventPumpStopped,
		At:    time.Now().Unix(),
		Value: model.PumpEvent{PumpID: p.id, Running: false},
	})
	return nil
}
