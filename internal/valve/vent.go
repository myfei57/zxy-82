package valve

import "tankfarm/internal/model"

func (s *Switcher) VentOpen() error {
	v, ok := s.Valve(model.ValveIDVent)
	if !ok {
		return model.ErrUnknownTank
	}
	v.SetPosition(model.PositionOpen)
	return nil
}

func (s *Switcher) VentClose() error {
	v, ok := s.Valve(model.ValveIDVent)
	if !ok {
		return model.ErrUnknownTank
	}
	v.SetPosition(model.PositionClosed)
	return nil
}

func (s *Switcher) VentIsOpen() bool {
	v, ok := s.Valve(model.ValveIDVent)
	if !ok {
		return false
	}
	return v.IsOpen()
}
