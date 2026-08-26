package tank

import (
	"time"

	"tankfarm/internal/event"
	"tankfarm/internal/model"
)

type ValveSwitcher interface {
	SwitchOpen(target model.ValvePosition) error
	SwitchClose(target model.ValvePosition) error
	PositionOf(id string) string
}

func Handoff(bus *event.Bus, switcher ValveSwitcher, newTank *Tank, oldTank *Tank) error {
	if err := switcher.SwitchClose(oldTank.Position()); err != nil {
		return err
	}
	if err := switcher.SwitchOpen(newTank.Position()); err != nil {
		return err
	}
	bus.Publish(model.Event{
		Type:  model.EventTankSwitched,
		At:    time.Now().Unix(),
		Value: model.TankEvent{NewTankID: newTank.ID(), OldTankID: oldTank.ID()},
	})
	return nil
}

func RetryHandoff(bus *event.Bus, switcher ValveSwitcher, newTank *Tank, oldTank *Tank) error {
	if switcher.PositionOf(oldTank.Position().ID) != model.PositionClosed {
		if err := switcher.SwitchClose(oldTank.Position()); err != nil {
			return err
		}
	}
	if switcher.PositionOf(newTank.Position().ID) != model.PositionOpen {
		if err := switcher.SwitchOpen(newTank.Position()); err != nil {
			return err
		}
	}
	bus.Publish(model.Event{
		Type:  model.EventTankSwitched,
		At:    time.Now().Unix(),
		Value: model.TankEvent{NewTankID: newTank.ID(), OldTankID: oldTank.ID()},
	})
	return nil
}
