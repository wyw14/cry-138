package campaign

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-138/internal/model"
)

type State struct {
	mu        sync.RWMutex
	campaigns map[string]model.Campaign
}

func NewState() *State {
	return &State{campaigns: make(map[string]model.Campaign)}
}

func (s *State) Create(value model.Campaign) error {
	if err := model.ValidateCampaign(value); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.campaigns[value.ID]; exists {
		return errors.New("campaign already exists")
	}
	s.campaigns[value.ID] = value
	return nil
}

func (s *State) Transition(id string, next model.CampaignPhase, now time.Time) (model.Campaign, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.campaigns[id]
	if !ok {
		return model.Campaign{}, errors.New("campaign not found")
	}
	if !model.ValidTransition(value.Phase, next) {
		return model.Campaign{}, errors.New("campaign transition is invalid")
	}
	value.Phase = next
	value.CommandEpoch++
	value.UpdatedAt = now
	s.campaigns[id] = value
	return value, nil
}

func (s *State) Stop(id, reason string, now time.Time) (model.Campaign, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.campaigns[id]
	if !ok {
		return model.Campaign{}, errors.New("campaign not found")
	}
	value.Phase = model.PhaseStopped
	value.CommandEpoch++
	value.StopReason = reason
	value.UpdatedAt = now
	s.campaigns[id] = value
	return value, nil
}

func (s *State) Get(id string) (model.Campaign, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.campaigns[id]
	return value, ok
}

func (s *State) All() []model.Campaign {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]model.Campaign, 0, len(s.campaigns))
	for _, value := range s.campaigns {
		values = append(values, value)
	}
	sort.Slice(values, func(i, j int) bool { return values[i].ID < values[j].ID })
	return values
}

func (s *State) ResumeWithVentProof(campaignID string, command model.Command, proof model.Proof) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.campaigns[campaignID]
	if !ok {
		return errors.New("campaign not found")
	}
	if command.CampaignID != value.ID || proof.CampaignID != value.ID {
		return errors.New("vent proof belongs to another campaign")
	}
	if proof.CommandID != command.ID || proof.Kind != "closed" || !proof.Accepted {
		return errors.New("current vent closure proof is required")
	}
	return nil
}
