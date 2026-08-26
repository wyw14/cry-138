package journal

import (
	"errors"
	"sync"

	"github.com/wyw14/cry-138/internal/model"
)

type State struct {
	mu       sync.RWMutex
	sequence int64
	events   []model.Event
}

func NewState() *State {
	return &State{events: make([]model.Event, 0, 64)}
}

func (s *State) Apply(event model.Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if event.Sequence <= s.sequence {
		return errors.New("event sequence did not advance")
	}
	s.sequence = event.Sequence
	s.events = append(s.events, event)
	return nil
}

func (s *State) NextSequence() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sequence + 1
}

func (s *State) Sequence() int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sequence
}

func (s *State) Recent(limit int) []model.Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 || limit > len(s.events) {
		limit = len(s.events)
	}
	start := len(s.events) - limit
	result := make([]model.Event, limit)
	copy(result, s.events[start:])
	return result
}

func (s *State) Restore(events []model.Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events[:0], events...)
	s.sequence = 0
	for _, event := range events {
		if event.Sequence > s.sequence {
			s.sequence = event.Sequence
		}
	}
}
