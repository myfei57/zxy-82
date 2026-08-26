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
	reading, _ := target.Add(amount)
	lv.bus.Publish(model.Event{
		Type:  model.EventLevelUpdated,
		At:    time.Now().Unix(),
		Value: model.LevelEvent{TankID: tankID, Reading: reading},
	})
	return nil
}

func (lv *Level) UpdateDraw(tankID string, amount float64, target TankLevel) error {
	if amount <= 0 {
		return model.ErrNonPositive
	}
	reading, _ := target.Add(-amount)
	lv.bus.Publish(model.Event{
		Type:  model.EventLevelUpdated,
		At:    time.Now().Unix(),
		Value: model.LevelEvent{TankID: tankID, Reading: reading},
	})
	return nil
}

func (lv *Level) RecentUpdates(limit int) []UpdateRecord {
	return nil
}
