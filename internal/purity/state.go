package purity

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-138/internal/model"
)

type State struct {
	mu       sync.RWMutex
	readings map[string]model.QualityEvidence
}

func NewState() *State {
	return &State{readings: make(map[string]model.QualityEvidence)}
}

func (s *State) Record(value model.QualityEvidence) error {
	if value.CampaignID == "" || value.SourceID == "" {
		return errors.New("quality evidence identity is required")
	}
	if value.StackGeneration < 1 || value.RecordedAt.IsZero() {
		return errors.New("quality evidence generation and time are required")
	}
	value.DerivedFrom = ""
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.readings[value.SourceID]
	if ok && value.RecordedAt.Before(current.RecordedAt) {
		return errors.New("quality evidence moved backwards")
	}
	s.readings[value.SourceID] = value
	return nil
}

func (s *State) Latest(sourceID string) (model.QualityEvidence, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.readings[sourceID]
	return value, ok
}

func (s *State) Timeout(sourceID, campaignID string, generation int64, now time.Time) model.QualityEvidence {
	s.mu.RLock()
	defer s.mu.RUnlock()
	last := s.readings[sourceID]
	last.ID = ""
	last.CampaignID = campaignID
	last.StackGeneration = generation
	last.Fresh = false
	last.RecordedAt = now
	return last
}

func (s *State) InvalidateGeneration(campaignID string, generation int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, value := range s.readings {
		if value.CampaignID == campaignID && value.StackGeneration != generation {
			value.Fresh = false
			s.readings[key] = value
		}
	}
}

func (s *State) Values() []model.QualityEvidence {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.QualityEvidence, 0, len(s.readings))
	for _, value := range s.readings {
		result = append(result, value)
	}
	return result
}
