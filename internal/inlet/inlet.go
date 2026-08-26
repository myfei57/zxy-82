package inlet

import (
	"sync"

	"tankfarm/internal/event"
)

type Inlet struct {
	tankID  string
	valveID string
	open    bool
	mu      sync.Mutex
	bus     *event.Bus
	latch   LatchControl
}

func NewInlet(tankID string, valveID string, b *event.Bus, latch LatchControl) *Inlet {
	return &Inlet{tankID: tankID, valveID: valveID, bus: b, latch: latch}
}

func (in *Inlet) OpenState() bool {
	in.mu.Lock()
	defer in.mu.Unlock()
	return in.open
}

func (in *Inlet) TankID() string {
	return in.tankID
}

func (in *Inlet) ValveID() string {
	return in.valveID
}

func (in *Inlet) markOpen() {
	in.mu.Lock()
	defer in.mu.Unlock()
	in.open = true
}
