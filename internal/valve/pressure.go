package valve

import (
	"sync"
	"time"

	"tankfarm/internal/event"
	"tankfarm/internal/model"
	"tankfarm/internal/store"
)

type Header struct {
	mu       sync.Mutex
	setpoint float64
	store    *store.Store
	bus      *event.Bus
}

type SetpointRecord struct {
	Value float64 `json:"value"`
	At    int64   `json:"at"`
}

func NewHeader(st *store.Store, b *event.Bus) *Header {
	h := &Header{store: st, bus: b}
	if v, err := st.LoadHeaderSetpoint(); err == nil {
		h.setpoint = v
	}
	return h
}

func (h *Header) WriteSetpoint(v float64) error {
	h.setpoint = v
	if err := h.store.PersistHeaderSetpoint(v); err != nil {
		return err
	}
	h.bus.Publish(model.Event{
		Type:  model.EventSetpointWritten,
		At:    time.Now().Unix(),
		Value: model.HeaderEvent{Setpoint: v},
	})
	return nil
}

func (h *Header) ReadSetpoint() float64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.setpoint
}

func (h *Header) History() []SetpointRecord {
	return nil
}
