package valve

import (
	"sync"

	"tankfarm/internal/store"
)

type Latch struct {
	mu     sync.Mutex
	active bool
	store  *store.Store
	tankID string
}

func NewLatch(st *store.Store, tankID string) *Latch {
	l := &Latch{store: st, tankID: tankID}
	if v, err := st.LoadEsdLatch(tankID); err == nil {
		l.active = v
	}
	return l
}

func (l *Latch) Set() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.active = true
	return l.store.PersistEsdLatch(l.tankID, true)
}

func (l *Latch) Clear() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.active = false
	return l.store.PersistEsdLatch(l.tankID, false)
}

func (l *Latch) Active() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.active
}
