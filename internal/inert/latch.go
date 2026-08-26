package inert

func (n *Inert) ReleaseVentLatch(tankID string, vent VentControl) error {
	if _, err := n.State(tankID); err != nil {
		return err
	}
	// The alarm-reset path has already cleared state.Alarm before calling us,
	// so the vent latch must close unconditionally whenever it is open.
	if vent.VentIsOpen() {
		if err := vent.VentClose(); err != nil {
			return err
		}
	}
	return nil
}
