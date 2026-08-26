package level

import (
	"time"

	"tankfarm/internal/model"
)

func (lv *Level) GaugeSwitch(tankID string, gaugeID string) error {
	lv.mu.Lock()
	defer lv.mu.Unlock()
	state, ok := lv.states[tankID]
	if !ok {
		return model.ErrUnknownTank
	}
	state.GaugeID = gaugeID
	// A fresh gauge must be confirmed before its reading may feed the
	// interlock. Invalidate the previous confirmation and raise a new
	// confirm sequence so ReadConfirmed rejects the stale pre-switch
	// reading until ConfirmGauge accepts the pending switch.
	state.Confirmed = false
	state.ConfirmSeq++
	lv.states[tankID] = state
	lv.bus.Publish(model.Event{
		Type:  model.EventGaugeSwitched,
		At:    time.Now().Unix(),
		Value: model.LevelEvent{TankID: tankID, Reading: state.Reading},
	})
	return nil
}

func (lv *Level) ConfirmGauge(tankID string) error {
	lv.mu.Lock()
	defer lv.mu.Unlock()
	state, ok := lv.states[tankID]
	if !ok {
		return model.ErrUnknownTank
	}
	state.AcceptedSeq = state.ConfirmSeq
	state.Confirmed = true
	lv.states[tankID] = state
	return lv.persistGauge(state)
}

func (lv *Level) ReadConfirmed(tankID string) (float64, error) {
	lv.mu.Lock()
	defer lv.mu.Unlock()
	state, ok := lv.states[tankID]
	if !ok {
		return 0, model.ErrUnknownTank
	}
	if !state.Confirmed || state.AcceptedSeq != state.ConfirmSeq {
		return 0, model.ErrGaugeNotConfirmed
	}
	return state.Reading, nil
}

func (lv *Level) ReadRaw(tankID string) (float64, error) {
	lv.mu.Lock()
	defer lv.mu.Unlock()
	state, ok := lv.states[tankID]
	if !ok {
		return 0, model.ErrUnknownTank
	}
	return state.Reading, nil
}

func (lv *Level) GaugeOf(tankID string) (string, error) {
	lv.mu.Lock()
	defer lv.mu.Unlock()
	state, ok := lv.states[tankID]
	if !ok {
		return "", model.ErrUnknownTank
	}
	return state.GaugeID, nil
}

func (lv *Level) IsConfirmed(tankID string) bool {
	lv.mu.Lock()
	defer lv.mu.Unlock()
	state, ok := lv.states[tankID]
	if !ok {
		return false
	}
	return state.Confirmed && state.AcceptedSeq == state.ConfirmSeq
}

func (lv *Level) RestoreGauge(state model.GaugeState) error {
	lv.mu.Lock()
	defer lv.mu.Unlock()
	current, ok := lv.states[state.TankID]
	if !ok {
		return model.ErrUnknownTank
	}
	current.GaugeID = state.GaugeID
	current.Confirmed = state.Confirmed
	current.ConfirmSeq = state.ConfirmSeq
	current.AcceptedSeq = state.AcceptedSeq
	lv.states[state.TankID] = current
	return nil
}

func (lv *Level) persistGauge(state model.LevelState) error {
	if lv.store == nil {
		return nil
	}
	return lv.store.PersistGauge(model.GaugeState{
		TankID:      state.TankID,
		GaugeID:     state.GaugeID,
		Confirmed:   state.Confirmed,
		ConfirmSeq:  state.ConfirmSeq,
		AcceptedSeq: state.AcceptedSeq,
	})
}
