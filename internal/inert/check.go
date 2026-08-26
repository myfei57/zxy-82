package inert

import "tankfarm/internal/model"

func (n *Inert) Check(tankID string) (bool, error) {
	state, err := n.State(tankID)
	if err != nil {
		return false, err
	}
	return state.Confirmed &&
		state.Pressure >= model.InertLowKPa &&
		state.Pressure <= model.InertHighKPa, nil
}
