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
	lastPump string
	value    float64
}

func NewHeaderArbiter(writer HeaderWriter, b *event.Bus) *HeaderArbiter {
	return &HeaderArbiter{writer: writer, bus: b}
}

func (h *HeaderArbiter) Write(pumpID string, v float64) error {
	if v < 0 {
		return model.ErrNegativeSetpoint
	}
	h.lastPump = pumpID
	h.value = v
	if err := h.writer.WriteSetpoint(v); err != nil {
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
	return map[string]float64{h.lastPump: h.value}
}
