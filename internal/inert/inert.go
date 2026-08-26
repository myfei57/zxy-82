package inert

import (
	"sync"

	"tankfarm/internal/event"
	"tankfarm/internal/model"
)

type Inert struct {
	mu     sync.Mutex
	states map[string]model.InertState
	bus    *event.Bus
}

func NewInert(b *event.Bus) *Inert {
	return &Inert{
		states: map[string]model.InertState{
			model.TankIDMain: {TankID: model.TankIDMain, Pressure: model.InertHighKPa - 10, Confirmed: true},
			model.TankIDNew:  {TankID: model.TankIDNew, Pressure: model.InertHighKPa - 10, Confirmed: true},
			model.TankIDOld:  {TankID: model.TankIDOld, Pressure: model.InertHighKPa - 10, Confirmed: true},
		},
		bus: b,
	}
}

func (n *Inert) State(tankID string) (model.InertState, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	state, ok := n.states[tankID]
	if !ok {
		return model.InertState{}, model.ErrUnknownTank
	}
	return state, nil
}
