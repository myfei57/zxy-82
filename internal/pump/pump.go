package pump

import (
	"sync"

	"tankfarm/internal/event"
	"tankfarm/internal/model"
)

type Pump struct {
	id       string
	name     string
	valveID  string
	running  bool
	setpoint float64
	mu       sync.Mutex
	bus      *event.Bus
}

func NewPump(id string, name string, valveID string, b *event.Bus) *Pump {
	return &Pump{id: id, name: name, valveID: valveID, bus: b}
}

func (p *Pump) ID() string {
	return p.id
}

func (p *Pump) Name() string {
	return p.name
}

func (p *Pump) ValveID() string {
	return p.valveID
}

func (p *Pump) Running() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.running
}

func (p *Pump) State() model.PumpState {
	p.mu.Lock()
	defer p.mu.Unlock()
	return model.PumpState{
		ID:       p.id,
		Name:     p.name,
		Running:  p.running,
		Setpoint: p.setpoint,
		HeaderID: "header-main",
	}
}
