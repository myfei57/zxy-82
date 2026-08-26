package inlet

func (in *Inlet) Fill(tankID string, checker InertChecker, opener ValveOpener) error {
	return in.Open(tankID, checker, opener)
}

func (in *Inlet) Refill(tankID string, checker InertChecker, opener ValveOpener) error {
	return in.Open(tankID, checker, opener)
}
