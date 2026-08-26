package valve

import (
	"time"

	"tankfarm/internal/model"
)

func (s *Switcher) CloseEsd() error {
	v, ok := s.Valve(model.ValveIDEsd)
	if !ok {
		return model.ErrUnknownTank
	}
	v.SetPosition(model.PositionClosed)
	if err := s.PersistValvePositions(); err != nil {
		return err
	}
	s.bus.Publish(model.Event{
		Type:  model.EventEsdClosed,
		At:    time.Now().Unix(),
		Value: model.EsdEvent{TankID: model.TankIDMain, Latched: true},
	})
	return nil
}

func (s *Switcher) ESDOpen() error {
	v, ok := s.Valve(model.ValveIDEsd)
	if !ok {
		return model.ErrUnknownTank
	}
	v.SetPosition(model.PositionOpen)
	s.bus.Publish(model.Event{
		Type:  model.EventEsdOpened,
		At:    time.Now().Unix(),
		Value: model.EsdEvent{TankID: model.TankIDMain, Latched: false},
	})
	return nil
}

func (s *Switcher) EsdClosed() bool {
	v, ok := s.Valve(model.ValveIDEsd)
	if !ok {
		return false
	}
	return v.IsClosed()
}
