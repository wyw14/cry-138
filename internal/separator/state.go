package separator

import (
	"errors"
	"sync"
	"time"
)

type State struct {
	mu          sync.RWMutex
	liquidLevel float64
	drainOpen   bool
	safe        bool
	lastError   string
	updatedAt   time.Time
}

func NewState() *State {
	return &State{safe: true}
}

func (s *State) Observe(level float64, now time.Time) error {
	if level < 0 || level > 100 {
		return errors.New("separator level is outside range")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.liquidLevel = level
	s.safe = level < 80 && s.lastError == ""
	s.updatedAt = now
	return nil
}

func (s *State) SetDrain(open bool, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.drainOpen = open
	s.updatedAt = now
}

func (s *State) Fail(message string, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastError = message
	s.safe = false
	s.updatedAt = now
}

func (s *State) Clear(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastError = ""
	s.safe = s.liquidLevel < 80
	s.updatedAt = now
}

func (s *State) Snapshot() (float64, bool, bool, string, time.Time) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.liquidLevel, s.drainOpen, s.safe, s.lastError, s.updatedAt
}
