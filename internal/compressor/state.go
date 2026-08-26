package compressor

import (
	"context"
	"sync"
	"time"
)

type State struct {
	mu       sync.RWMutex
	speed    float64
	target   float64
	running  bool
	campaign string
	updates  int64
}

func NewState() *State {
	return &State{}
}

func (s *State) Begin(campaignID string, target float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.campaign = campaignID
	s.target = target
	s.running = true
}

func (s *State) Step(amount float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running {
		return
	}
	s.speed += amount
	if s.speed >= s.target {
		s.speed = s.target
		s.running = false
	}
	s.updates++
}

func (s *State) Halt() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.running = false
	s.target = s.speed
}

func (s *State) Snapshot() (string, float64, float64, bool, int64) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.campaign, s.speed, s.target, s.running, s.updates
}

func (s *State) Ramp(ctx context.Context, interval time.Duration, amount float64, stopped chan<- struct{}) {
	defer close(stopped)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			s.Halt()
			return
		case <-ticker.C:
			s.Step(amount)
			_, _, _, running, _ := s.Snapshot()
			if !running {
				return
			}
		}
	}
}
