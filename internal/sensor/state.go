package sensor

import (
	"sort"
	"sync"
	"time"
)

type Sample struct {
	SensorID string
	PPM      float64
	Online   bool
	At       time.Time
}

type State struct {
	mu      sync.RWMutex
	samples map[string][]Sample
	active  map[string]bool
}

func NewState() *State {
	return &State{samples: make(map[string][]Sample), active: make(map[string]bool)}
}

func (s *State) Add(sample Sample) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.samples[sample.SensorID] = append(s.samples[sample.SensorID], sample)
	s.active[sample.SensorID] = sample.Online && sample.PPM >= 100
}

func (s *State) Samples(sensorID string) []Sample {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := append([]Sample(nil), s.samples[sensorID]...)
	sort.Slice(values, func(i, j int) bool { return values[i].At.Before(values[j].At) })
	return values
}

func (s *State) Active() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]string, 0)
	for id, active := range s.active {
		if active {
			values = append(values, id)
		}
	}
	sort.Strings(values)
	return values
}

func (s *State) Latest(sensorID string) (Sample, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := s.samples[sensorID]
	if len(values) == 0 {
		return Sample{}, false
	}
	return values[len(values)-1], true
}
