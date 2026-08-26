package valve

import (
	"time"

	"tankfarm/internal/model"
)

func (s *Switcher) VentOpen() error {
	v, ok := s.Valve(model.ValveIDVent)
	if !ok {
		return model.ErrUnknownTank
	}
	v.SetPosition(model.PositionOpen)
	s.bus.Publish(model.Event{
		Type:  model.EventVentOpened,
		At:    time.Now().Unix(),
		Value: model.ValveEvent{ValveID: model.ValveIDVent, Position: model.PositionOpen},
	})
	return nil
}

func (s *Switcher) VentClose() error {
	v, ok := s.Valve(model.ValveIDVent)
	if !ok {
		return model.ErrUnknownTank
	}
	v.SetPosition(model.PositionClosed)
	if err := s.PersistValvePositions(); err != nil {
		return err
	}
	s.bus.Publish(model.Event{
		Type:  model.EventVentClosed,
		At:    time.Now().Unix(),
		Value: model.ValveEvent{ValveID: model.ValveIDVent, Position: model.PositionClosed},
	})
	return nil
}

func (s *Switcher) VentIsOpen() bool {
	v, ok := s.Valve(model.ValveIDVent)
	if !ok {
		return false
	}
	return v.IsOpen()
}
