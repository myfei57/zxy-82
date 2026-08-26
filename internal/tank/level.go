package tank

import "sync"

type LevelState struct {
	mu      sync.Mutex
	tankID  string
	reading float64
	version int64
}

func NewLevelState(tankID string, reading float64) *LevelState {
	return &LevelState{tankID: tankID, reading: reading}
}

func (s *LevelState) Add(delta float64) (float64, int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reading += delta
	s.version++
	return s.reading, s.version
}

func (s *LevelState) Snapshot() (float64, int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.reading, s.version
}

func (s *LevelState) Set(v float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reading = v
	s.version++
}

func (s *LevelState) Reading() float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.reading
}

func (s *LevelState) TankID() string {
	return s.tankID
}
