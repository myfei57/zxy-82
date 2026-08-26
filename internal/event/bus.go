package event

import (
	"sync"

	"tankfarm/internal/model"
)

type Handler func(model.Event)

type Bus struct {
	mu   sync.Mutex
	subs map[string][]Handler
}

func NewBus() *Bus {
	return &Bus{subs: make(map[string][]Handler)}
}

func (b *Bus) Publish(ev model.Event) {
	b.mu.Lock()
	handlers := make([]Handler, 0)
	for _, handler := range b.subs[ev.Type] {
		handlers = append(handlers, handler)
	}
	b.mu.Unlock()
	for _, handler := range handlers {
		handler(ev)
	}
}

func (b *Bus) Subscribe(topic string, handler Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subs[topic] = append(b.subs[topic], handler)
}

func (b *Bus) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subs = make(map[string][]Handler)
}
