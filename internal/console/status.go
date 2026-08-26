package console

import (
	"sort"

	"tankfarm/internal/audit"
	"tankfarm/internal/level"
	"tankfarm/internal/model"
	"tankfarm/internal/tank"
	"tankfarm/internal/valve"
)

type ValveView struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Position  string `json:"position"`
	Persisted bool   `json:"persisted"`
}

type InertView struct {
	TankID    string  `json:"tank_id"`
	Pressure  float64 `json:"pressure"`
	Alarm     bool    `json:"alarm"`
	VentOpen  bool    `json:"vent_open"`
	Confirmed bool    `json:"confirmed"`
}

type LevelView struct {
	TankID    string  `json:"tank_id"`
	GaugeID   string  `json:"gauge_id"`
	Reading   float64 `json:"reading"`
	Raw       float64 `json:"raw"`
	Version   int64   `json:"version"`
	Offset    float64 `json:"offset"`
	Baseline  float64 `json:"baseline"`
	Confirmed bool    `json:"confirmed"`
	Remaining float64 `json:"remaining"`
}

type ArbiterView struct {
	LastPump string             `json:"last_pump"`
	Value    float64            `json:"value"`
	Demands  map[string]float64 `json:"demands"`
}

type InletView struct {
	TankID  string `json:"tank_id"`
	ValveID string `json:"valve_id"`
	Open    bool   `json:"open"`
}

type StateView struct {
	Pumps           []model.PumpState      `json:"pumps"`
	Valves          []ValveView            `json:"valves"`
	HeaderSetpoint  float64                `json:"header_setpoint"`
	InletOpen       bool                   `json:"inlet_open"`
	Inlet           InletView              `json:"inlet"`
	Inert           []InertView            `json:"inert"`
	Level           LevelView              `json:"level"`
	Esd             model.EsdState         `json:"esd"`
	LatchActive     bool                   `json:"latch_active"`
	Capacity        float64                `json:"capacity"`
	TankSummary     tank.Summary           `json:"tank_summary"`
	Arbiter         ArbiterView            `json:"arbiter"`
	AuditSummary    audit.Summary          `json:"audit_summary"`
	Audit           []model.AuditEntry     `json:"audit"`
	LevelUpdates    []level.UpdateRecord   `json:"level_updates"`
	SetpointHistory []valve.SetpointRecord `json:"setpoint_history"`
}

func (s *Services) StateView() StateView {
	pumps := make([]model.PumpState, 0, len(s.Pumps))
	for _, p := range s.Pumps {
		pumps = append(pumps, p.State())
	}
	sort.Slice(pumps, func(i int, j int) bool {
		return pumps[i].ID < pumps[j].ID
	})
	valves := make([]ValveView, 0)
	for _, v := range s.Valves.AllValves() {
		valves = append(valves, ValveView{
			ID:        v.ID,
			Name:      v.Name,
			Position:  v.PositionOf(),
			Persisted: v.Persisted(),
		})
	}
	sort.Slice(valves, func(i int, j int) bool {
		return valves[i].ID < valves[j].ID
	})
	inertViews := make([]InertView, 0, 3)
	for _, tankID := range []string{model.TankIDMain, model.TankIDNew, model.TankIDOld} {
		state, err := s.Inert.State(tankID)
		if err != nil {
			continue
		}
		inertViews = append(inertViews, InertView{
			TankID:    state.TankID,
			Pressure:  state.Pressure,
			Alarm:     state.Alarm,
			VentOpen:  s.Valves.VentIsOpen(),
			Confirmed: state.Confirmed,
		})
	}
	reading, version := s.LevelState.Snapshot()
	rawReading, _ := s.Level.ReadRaw(model.TankIDMain)
	gauge, _ := s.Level.GaugeOf(model.TankIDMain)
	baseline, _ := s.Level.Baseline(model.TankIDMain)
	offset := s.Level.CurrentOffset(model.TankIDMain)
	remaining := s.Capacity.Estimate(reading, s.MainTank.Capacity())
	auditEntries, _ := s.Audit.Recent("", 20)
	auditSummary, _ := s.Audit.Summarize()
	return StateView{
		Pumps:          pumps,
		Valves:         valves,
		HeaderSetpoint: s.Header.ReadSetpoint(),
		InletOpen:      s.Inlet.OpenState(),
		Inlet: InletView{
			TankID:  s.Inlet.TankID(),
			ValveID: s.Inlet.ValveID(),
			Open:    s.Inlet.OpenState(),
		},
		Inert: inertViews,
		Level: LevelView{
			TankID:    model.TankIDMain,
			GaugeID:   gauge,
			Reading:   reading,
			Raw:       rawReading,
			Version:   version,
			Offset:    offset,
			Baseline:  baseline,
			Confirmed: s.Level.IsConfirmed(model.TankIDMain),
			Remaining: remaining,
		},
		Esd:         s.Esd.State(),
		LatchActive: s.Latch.Active(),
		Capacity:    remaining,
		TankSummary: tank.BuildSummary(s.MainTank, s.LevelState, s.MainTank.Capacity()),
		Arbiter: ArbiterView{
			LastPump: s.Arbiter.LastWriter(),
			Value:    s.Arbiter.Value(),
			Demands:  s.Arbiter.Demands(),
		},
		AuditSummary:    auditSummary,
		Audit:           auditEntries,
		LevelUpdates:    s.Level.RecentUpdates(10),
		SetpointHistory: s.Header.History(),
	}
}
