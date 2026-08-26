package esd

import (
	"sync"

	"tankfarm/internal/event"
	"tankfarm/internal/model"
)

type Esd struct {
	tankID string
	state  model.EsdState
	mu     sync.Mutex
	bus    *event.Bus
}

func NewEsd(tankID string, b *event.Bus) *Esd {
	return &Esd{
		tankID: tankID,
		bus:    b,
		state:  model.EsdState{TankID: tankID},
	}
}

func (e *Esd) TankID() string {
	return e.tankID
}

func (e *Esd) State() model.EsdState {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.state
}
