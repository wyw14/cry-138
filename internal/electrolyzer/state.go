package electrolyzer

import (
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/wyw14/cry-138/internal/model"
)

type State struct {
	mu    sync.RWMutex
	skids map[string]model.Equipment
}

func NewState(ids ...string) *State {
	skids := make(map[string]model.Equipment, len(ids))
	for _, id := range ids {
		skids[id] = model.Equipment{ID: id, Kind: "electrolyzer", Generation: 1, Epoch: 1, Mode: "idle", Healthy: true}
	}
	return &State{skids: skids}
}

func (s *State) Bind(id, campaignID string, epoch int64, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.skids[id]
	if !ok {
		return errors.New("electrolyzer skid not found")
	}
	if epoch <= value.Epoch {
		return errors.New("electrolyzer command epoch is stale")
	}
	value.CampaignID = campaignID
	value.Epoch = epoch
	value.Mode = "bound"
	value.UpdatedAt = now
	s.skids[id] = value
	return nil
}

func (s *State) SetCurrent(id, campaignID string, epoch int64, current float64, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.skids[id]
	if !ok || value.CampaignID != campaignID || value.Epoch != epoch {
		return errors.New("electrolyzer command identity is stale")
	}
	value.Value = current
	value.Mode = "loaded"
	value.UpdatedAt = now
	s.skids[id] = value
	return nil
}

func (s *State) Stop(id string, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.skids[id]
	if !ok {
		return errors.New("electrolyzer skid not found")
	}
	value.Value = 0
	value.Mode = "stopped"
	value.UpdatedAt = now
	s.skids[id] = value
	return nil
}

func (s *State) All() []model.Equipment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	values := make([]model.Equipment, 0, len(s.skids))
	for _, value := range s.skids {
		values = append(values, value)
	}
	sort.Slice(values, func(i, j int) bool { return values[i].ID < values[j].ID })
	return values
}
