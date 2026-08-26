package inert

func (n *Inert) Check(tankID string) (bool, error) {
	state, err := n.State(tankID)
	if err != nil {
		return false, err
	}
	return state.Confirmed, nil
}
