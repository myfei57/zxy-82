package inert

func (n *Inert) ReleaseVentLatch(tankID string, vent VentControl) error {
	state, err := n.State(tankID)
	if err != nil {
		return err
	}
	if state.Alarm && vent.VentIsOpen() {
		if err := vent.VentClose(); err != nil {
			return err
		}
	}
	return nil
}
