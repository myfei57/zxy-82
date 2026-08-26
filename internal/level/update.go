package level

import (
	"time"

	"tankfarm/internal/model"
)

type TankLevel interface {
	Add(delta float64) (float64, int64)
	Snapshot() (float64, int64)
}

type UpdateRecord struct {
	TankID  string  `json:"tank_id"`
	Kind    string  `json:"kind"`
	Reading float64 `json:"reading"`
	Version int64   `json:"version"`
}

func (lv *Level) UpdateFill(tankID string, amount float64, target TankLevel) error {
	if amount <= 0 {
		return model.ErrNonPositive
	}
	reading, version := target.Add(amount)
	lv.record(tankID, "fill", reading, version)
	return nil
}

func (lv *Level) UpdateDraw(tankID string, amount float64, target TankLevel) error {
	if amount <= 0 {
		return model.ErrNonPositive
	}
	reading, version := target.Add(-amount)
	lv.record(tankID, "draw", reading, version)
	return nil
}

func (lv *Level) record(tankID string, kind string, reading float64, version int64) {
	lv.mu.Lock()
	defer lv.mu.Unlock()
	lv.updates = append(lv.updates, UpdateRecord{
		TankID:  tankID,
		Kind:    kind,
		Reading: reading,
		Version: version,
	})
	if len(lv.updates) > 200 {
		lv.updates = lv.updates[len(lv.updates)-200:]
	}
	lv.bus.Publish(model.Event{
		Type:  model.EventLevelUpdated,
		At:    time.Now().Unix(),
		Value: model.LevelEvent{TankID: tankID, Reading: reading},
	})
}

func (lv *Level) RecentUpdates(limit int) []UpdateRecord {
	lv.mu.Lock()
	defer lv.mu.Unlock()
	if limit <= 0 || limit > len(lv.updates) {
		limit = len(lv.updates)
	}
	out := make([]UpdateRecord, limit)
	copy(out, lv.updates[len(lv.updates)-limit:])
	return out
}
