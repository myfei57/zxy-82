package level

import (
	"sync"

	"tankfarm/internal/event"
	"tankfarm/internal/model"
	"tankfarm/internal/store"
)

type Level struct {
	mu      sync.Mutex
	states  map[string]model.LevelState
	updates []UpdateRecord
	bus     *event.Bus
	store   *store.Store
}

func NewLevel(b *event.Bus, st *store.Store) *Level {
	return &Level{
		states: map[string]model.LevelState{
			model.TankIDMain: {TankID: model.TankIDMain, GaugeID: "gauge-a", Reading: 5200, Baseline: 5100, Offset: 100, Confirmed: true},
			model.TankIDNew:  {TankID: model.TankIDNew, GaugeID: "gauge-b", Reading: 3200, Baseline: 3100, Offset: 100, Confirmed: true},
			model.TankIDOld:  {TankID: model.TankIDOld, GaugeID: "gauge-c", Reading: 1800, Baseline: 1700, Offset: 100, Confirmed: true},
		},
		bus:   b,
		store: st,
	}
}
