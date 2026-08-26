package valve

import (
	"sync"
	"time"

	"tankfarm/internal/event"
	"tankfarm/internal/model"
	"tankfarm/internal/store"
)

type Switcher struct {
	mu     sync.Mutex
	valves map[string]*Valve
	store  *store.Store
	bus    *event.Bus
}

func NewSwitcher(st *store.Store, b *event.Bus) *Switcher {
	return &Switcher{
		valves: make(map[string]*Valve),
		store:  st,
		bus:    b,
	}
}

func (s *Switcher) Register(v *Valve) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.valves[v.ID] = v
}

func (s *Switcher) Valve(id string) (*Valve, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.valves[id]
	return v, ok
}

func (s *Switcher) AllValves() []*Valve {
	s.mu.Lock()
	defer s.mu.Unlock()
	valves := make([]*Valve, 0, len(s.valves))
	for _, v := range s.valves {
		valves = append(valves, v)
	}
	return valves
}

func (s *Switcher) PersistValvePositions() error {
	s.mu.Lock()
	valves := make([]*Valve, 0, len(s.valves))
	for _, v := range s.valves {
		valves = append(valves, v)
	}
	s.mu.Unlock()
	for _, v := range valves {
		pos := model.ValvePosition{
			ID:        v.ID,
			Name:      v.Name,
			Position:  v.PositionOf(),
			Persisted: true,
			UpdatedAt: time.Now().Unix(),
		}
		if err := s.store.PersistValvePosition(pos); err != nil {
			return err
		}
		v.MarkPersisted()
	}
	s.bus.Publish(model.Event{
		Type:  model.EventValvePersisted,
		At:    time.Now().Unix(),
		Value: model.ValveEvent{ValveID: "all", Position: model.PositionClosed},
	})
	return nil
}

func (s *Switcher) LoadValvePosition(id string) (model.ValvePosition, error) {
	return s.store.LoadValvePosition(id)
}

func (s *Switcher) RestoreValvePositions(positions []model.ValvePosition) {
	for _, pos := range positions {
		if v, ok := s.Valve(pos.ID); ok {
			v.SetPosition(pos.Position)
			v.MarkPersisted()
		}
	}
}
