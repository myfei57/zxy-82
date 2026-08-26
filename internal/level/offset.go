package level

import (
	"time"

	"tankfarm/internal/model"
)

func (lv *Level) Recalibrate(tankID string, offset float64) error {
	lv.mu.Lock()
	defer lv.mu.Unlock()
	state, ok := lv.states[tankID]
	if !ok {
		return model.ErrUnknownTank
	}
	state.Baseline = state.Reading - offset
	lv.states[tankID] = state
	if err := lv.store.PersistOffset(tankID, offset); err != nil {
		return err
	}
	if err := lv.store.PersistBaseline(tankID, state.Baseline); err != nil {
		return err
	}
	lv.bus.Publish(model.Event{
		Type:  model.EventRecalibrated,
		At:    time.Now().Unix(),
		Value: model.LevelEvent{TankID: tankID, Reading: state.Baseline},
	})
	return nil
}

func (lv *Level) CurrentOffset(tankID string) float64 {
	lv.mu.Lock()
	defer lv.mu.Unlock()
	state, ok := lv.states[tankID]
	if !ok {
		return 0
	}
	return state.Offset
}

func (lv *Level) Baseline(tankID string) (float64, error) {
	lv.mu.Lock()
	defer lv.mu.Unlock()
	state, ok := lv.states[tankID]
	if !ok {
		return 0, model.ErrUnknownTank
	}
	return state.Baseline, nil
}

func (lv *Level) RestoreBaseline(tankID string, baseline float64, offset float64) error {
	lv.mu.Lock()
	defer lv.mu.Unlock()
	state, ok := lv.states[tankID]
	if !ok {
		return model.ErrUnknownTank
	}
	state.Baseline = baseline
	state.Offset = offset
	lv.states[tankID] = state
	return nil
}
