package tank

import "tankfarm/internal/model"

type Tank struct {
	id       string
	name     string
	capacity float64
}

func NewTank(id string, name string, capacity float64) *Tank {
	return &Tank{id: id, name: name, capacity: capacity}
}

func (t *Tank) ID() string {
	return t.id
}

func (t *Tank) Name() string {
	return t.name
}

func (t *Tank) Capacity() float64 {
	return t.capacity
}

func (t *Tank) Position() model.ValvePosition {
	return model.ValvePosition{
		ID:   "valve-" + t.id,
		Name: t.name,
	}
}
