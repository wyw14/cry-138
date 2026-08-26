package dryer

import (
	"errors"
	"sort"
	"sync"
	"time"
)

type Bed struct {
	ID             string
	Mode           string
	OutletIsolated bool
	Connected      bool
	DewPoint       float64
	Pressure       float64
	UpdatedAt      time.Time
}

type State struct {
	mu   sync.RWMutex
	beds map[string]Bed
}

func NewState(ids ...string) *State {
	beds := make(map[string]Bed, len(ids))
	for _, id := range ids {
		beds[id] = Bed{ID: id, Mode: "standby", OutletIsolated: true, DewPoint: -60}
	}
	return &State{beds: beds}
}

func (s *State) Update(bed Bed) error {
	if bed.ID == "" {
		return errors.New("dryer bed identity is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.beds[bed.ID]; !ok {
		return errors.New("dryer bed not found")
	}
	s.beds[bed.ID] = bed
	return nil
}

func (s *State) Get(id string) (Bed, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	bed, ok := s.beds[id]
	return bed, ok
}

func (s *State) All() []Bed {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]Bed, 0, len(s.beds))
	for _, value := range s.beds {
		values = append(values, value)
	}
	sort.Slice(values, func(i, j int) bool { return values[i].ID < values[j].ID })
	return values
}

func (s *State) Active() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, bed := range s.beds {
		if bed.Connected {
			return bed.ID
		}
	}
	return ""
}
