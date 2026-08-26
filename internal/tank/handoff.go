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

// Handoff performs a tank changeover while keeping the pump discharge path
// open at all times. The new tank valve is opened before the old tank valve
// is closed; closing the old valve first would dead-head the pump, spiking
// the discharge pressure and wrecking the mechanical seal.
func Handoff(bus *event.Bus, switcher ValveSwitcher, newTank *Tank, oldTank *Tank) error {
	if err := switcher.SwitchOpen(newTank.Position()); err != nil {
		return err
	}
	if err := switcher.SwitchClose(oldTank.Position()); err != nil {
		return err
	}
	bus.Publish(model.Event{
		Type:  model.EventTankSwitched,
		At:    time.Now().Unix(),
		Value: model.TankEvent{NewTankID: newTank.ID(), OldTankID: oldTank.ID()},
	})
	return nil
}

// RetryHandoff resumes an interrupted changeover using the same open-before-
// close ordering as Handoff: the new tank valve must read open before the
// old tank valve is closed, so the pump is never dead-headed.
func RetryHandoff(bus *event.Bus, switcher ValveSwitcher, newTank *Tank, oldTank *Tank) error {
	if switcher.PositionOf(newTank.Position().ID) != model.PositionOpen {
		if err := switcher.SwitchOpen(newTank.Position()); err != nil {
			return err
		}
	}
	if switcher.PositionOf(oldTank.Position().ID) != model.PositionClosed {
		if err := switcher.SwitchClose(oldTank.Position()); err != nil {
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
