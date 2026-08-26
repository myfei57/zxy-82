package valve

import "tankfarm/internal/model"

func (s *Switcher) CloseValve(id string) error {
	v, ok := s.Valve(id)
	if !ok {
		return model.ErrUnknownTank
	}
	v.SetPosition(model.PositionClosed)
	return nil
}
