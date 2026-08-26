package store

import "tankfarm/internal/model"

type Snapshot struct {
	Valves         map[string]model.ValvePosition `json:"valves"`
	Baselines      map[string]float64             `json:"baselines"`
	Offsets        map[string]float64             `json:"offsets"`
	Gauges         map[string]model.GaugeState    `json:"gauges"`
	HeaderSetpoint float64                        `json:"header_setpoint"`
	EsdLatches     map[string]bool                `json:"esd_latches"`
}

func EmptySnapshot() Snapshot {
	return Snapshot{
		Valves:     make(map[string]model.ValvePosition),
		Baselines:  make(map[string]float64),
		Offsets:    make(map[string]float64),
		Gauges:     make(map[string]model.GaugeState),
		EsdLatches: make(map[string]bool),
	}
}

func (s *Store) SaveSnapshot(snap Snapshot) error {
	return s.Write(SnapshotKey(), snap)
}

func (s *Store) ReadSnapshot() (Snapshot, error) {
	var snap Snapshot
	if err := s.Read(SnapshotKey(), &snap); err != nil {
		return EmptySnapshot(), err
	}
	return snap, nil
}

func (s *Store) PersistValvePosition(pos model.ValvePosition) error {
	if err := s.Write(ValveKey(pos.ID), pos); err != nil {
		return err
	}
	snap, err := s.ReadSnapshot()
	if err != nil {
		snap = EmptySnapshot()
	}
	if snap.Valves == nil {
		snap.Valves = make(map[string]model.ValvePosition)
	}
	snap.Valves[pos.ID] = pos
	return s.SaveSnapshot(snap)
}

func (s *Store) LoadValvePosition(id string) (model.ValvePosition, error) {
	var pos model.ValvePosition
	if err := s.Read(ValveKey(id), &pos); err != nil {
		return model.ValvePosition{}, err
	}
	return pos, nil
}

func (s *Store) PersistHeaderSetpoint(v float64) error {
	if err := s.Write(HeaderKey(), v); err != nil {
		return err
	}
	snap, err := s.ReadSnapshot()
	if err != nil {
		snap = EmptySnapshot()
	}
	snap.HeaderSetpoint = v
	return s.SaveSnapshot(snap)
}

func (s *Store) LoadHeaderSetpoint() (float64, error) {
	var v float64
	if err := s.Read(HeaderKey(), &v); err != nil {
		return 0, err
	}
	return v, nil
}

func (s *Store) PersistBaseline(tankID string, v float64) error {
	if err := s.Write(BaselineKey(tankID), v); err != nil {
		return err
	}
	snap, err := s.ReadSnapshot()
	if err != nil {
		snap = EmptySnapshot()
	}
	if snap.Baselines == nil {
		snap.Baselines = make(map[string]float64)
	}
	snap.Baselines[tankID] = v
	return s.SaveSnapshot(snap)
}

func (s *Store) LoadBaseline(tankID string) (float64, error) {
	var v float64
	if err := s.Read(BaselineKey(tankID), &v); err != nil {
		return 0, err
	}
	return v, nil
}

func (s *Store) PersistOffset(tankID string, v float64) error {
	if err := s.Write(OffsetKey(tankID), v); err != nil {
		return err
	}
	snap, err := s.ReadSnapshot()
	if err != nil {
		snap = EmptySnapshot()
	}
	if snap.Offsets == nil {
		snap.Offsets = make(map[string]float64)
	}
	snap.Offsets[tankID] = v
	return s.SaveSnapshot(snap)
}

func (s *Store) LoadOffset(tankID string) (float64, error) {
	var v float64
	if err := s.Read(OffsetKey(tankID), &v); err != nil {
		return 0, err
	}
	return v, nil
}

func (s *Store) PersistGauge(state model.GaugeState) error {
	if err := s.Write(GaugeKey(state.TankID), state); err != nil {
		return err
	}
	snap, err := s.ReadSnapshot()
	if err != nil {
		snap = EmptySnapshot()
	}
	if snap.Gauges == nil {
		snap.Gauges = make(map[string]model.GaugeState)
	}
	snap.Gauges[state.TankID] = state
	return s.SaveSnapshot(snap)
}

func (s *Store) LoadGauge(tankID string) (model.GaugeState, error) {
	var state model.GaugeState
	if err := s.Read(GaugeKey(tankID), &state); err != nil {
		return model.GaugeState{}, err
	}
	return state, nil
}

func (s *Store) PersistEsdLatch(tankID string, v bool) error {
	if err := s.Write(EsdLatchKey(tankID), v); err != nil {
		return err
	}
	snap, err := s.ReadSnapshot()
	if err != nil {
		snap = EmptySnapshot()
	}
	if snap.EsdLatches == nil {
		snap.EsdLatches = make(map[string]bool)
	}
	snap.EsdLatches[tankID] = v
	return s.SaveSnapshot(snap)
}

func (s *Store) LoadEsdLatch(tankID string) (bool, error) {
	var v bool
	if err := s.Read(EsdLatchKey(tankID), &v); err != nil {
		return false, err
	}
	return v, nil
}
