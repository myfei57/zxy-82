package valve

import "tankfarm/internal/model"

func (s *Switcher) OpenValve(id string) error {
	v, ok := s.Valve(id)
	if !ok {
		return model.ErrUnknownTank
	}
	v.SetPosition(model.PositionOpen)
	return nil
}
