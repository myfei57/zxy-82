package pump

import (
	"time"

	"tankfarm/internal/model"
)

func (p *Pump) Stop(gate EsdGate) error {
	// The shutoff valve must close before the pump stops. Stopping the pump
	// while the valve is still open induces a pressure surge (water hammer)
	// in the line; the high-level interlock may only stop the pump once the
	// shutoff valve has closed. If the valve fails to close, the pump keeps
	// running rather than slamming the column to a halt against an open line.
	if err := gate.CloseEsd(); err != nil {
		return err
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
