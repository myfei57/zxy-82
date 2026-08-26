package valve

import (
	"sync"

	"tankfarm/internal/model"
)

type Valve struct {
	ID        string
	Name      string
	position  string
	persisted bool
	mu        sync.Mutex
}

func NewValve(id string, name string) *Valve {
	return &Valve{ID: id, Name: name, position: model.PositionClosed}
}

func (v *Valve) PositionOf() string {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.position
}

func (v *Valve) IsOpen() bool {
	return v.PositionOf() == model.PositionOpen
}

func (v *Valve) IsClosed() bool {
	return v.PositionOf() == model.PositionClosed
}

func (v *Valve) SetPosition(position string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.position = position
}

func (v *Valve) MarkPersisted() {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.persisted = true
}

func (v *Valve) Persisted() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.persisted
}
