package inert

import "tankfarm/internal/model"

func (n *Inert) SetPressure(tankID string, pressure float64) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	state, ok := n.states[tankID]
	if !ok {
		return model.ErrUnknownTank
	}
	state.Pressure = pressure
	state.Confirmed = pressure >= model.InertLowKPa && pressure <= model.InertHighKPa
	n.states[tankID] = state
	return nil
}
