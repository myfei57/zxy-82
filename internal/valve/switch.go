package valve

import "tankfarm/internal/model"

func (s *Switcher) SwitchOpen(target model.ValvePosition) error {
	return s.OpenValve(target.ID)
}

func (s *Switcher) SwitchClose(target model.ValvePosition) error {
	return s.CloseValve(target.ID)
}

func (s *Switcher) PositionOf(id string) string {
	v, ok := s.Valve(id)
	if !ok {
		return model.PositionClosed
	}
	return v.PositionOf()
}
