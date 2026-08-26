package valve

import (
	"sync"

	"tankfarm/internal/store"
)

type Latch struct {
	mu     sync.Mutex
	active bool
}

func NewLatch(st *store.Store, tankID string) *Latch {
	return &Latch{}
}

func (l *Latch) Set() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.active = true
	return nil
}

func (l *Latch) Clear() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.active = false
	return nil
}

func (l *Latch) Active() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.active
}
