package pump

import "tankfarm/internal/model"

func (p *Pump) Setpoint(header HeaderWriter, v float64) error {
	if v < 0 {
		return model.ErrNegativeSetpoint
	}
	p.mu.Lock()
	p.setpoint = v
	p.mu.Unlock()
	return header.WriteSetpoint(v)
}
