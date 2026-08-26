package pump

import (
	"sync"
	"time"

	"tankfarm/internal/event"
	"tankfarm/internal/model"
)

type HeaderArbiter struct {
	mu       sync.Mutex
	bus      *event.Bus
	writer   HeaderWriter
	demands  map[string]float64
	lastPump string
	value    float64
}

func NewHeaderArbiter(writer HeaderWriter, b *event.Bus) *HeaderArbiter {
	return &HeaderArbiter{writer: writer, bus: b, demands: make(map[string]float64)}
}

func (h *HeaderArbiter) Write(pumpID string, v float64) error {
	if v < 0 {
		return model.ErrNegativeSetpoint
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.demands[pumpID] = v
	h.lastPump = pumpID
	h.value = v
	if err := h.writer.WriteSetpoint(v); err != nil {
		delete(h.demands, pumpID)
		return err
	}
	h.bus.Publish(model.Event{
		Type:  model.EventSetpointWritten,
		At:    time.Now().Unix(),
		Value: model.HeaderEvent{Setpoint: v},
	})
	return nil
}

func (h *HeaderArbiter) LastWriter() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.lastPump
}

func (h *HeaderArbiter) Value() float64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.value
}

func (h *HeaderArbiter) Demands() map[string]float64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make(map[string]float64, len(h.demands))
	for pumpID, value := range h.demands {
		out[pumpID] = value
	}
	return out
}
