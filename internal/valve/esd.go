package valve

import "tankfarm/internal/model"

func (s *Switcher) CloseEsd() error {
	v, ok := s.Valve(model.ValveIDEsd)
	if !ok {
		return model.ErrUnknownTank
	}
	v.SetPosition(model.PositionClosed)
	return nil
}

func (s *Switcher) ESDOpen() error {
	v, ok := s.Valve(model.ValveIDEsd)
	if !ok {
		return model.ErrUnknownTank
	}
	v.SetPosition(model.PositionOpen)
	return nil
}

func (s *Switcher) EsdClosed() bool {
	v, ok := s.Valve(model.ValveIDEsd)
	if !ok {
		return false
	}
	return v.IsClosed()
}
