package campaign

import (
	"errors"
	"sync"
)

type Integration struct {
	mu          sync.RWMutex
	state       *State
	quality     map[string]int64
	interlocked map[string]bool
}

func NewIntegration(state *State) *Integration {
	return &Integration{
		state:       state,
		quality:     make(map[string]int64),
		interlocked: make(map[string]bool),
	}
}

func (i *Integration) RegisterQuality(campaignID string, generation int64) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.quality[campaignID] = generation
}

func (i *Integration) ReplaceGeneration(campaignID string, generation int64) {
	i.mu.Lock()
	defer i.mu.Unlock()
	delete(i.quality, campaignID)
	value, ok := i.state.Get(campaignID)
	if ok {
		value.StackGeneration = generation
		i.state.mu.Lock()
		i.state.campaigns[campaignID] = value
		i.state.mu.Unlock()
	}
}

func (i *Integration) SetInterlocked(campaignID string, active bool) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.interlocked[campaignID] = active
}

func (i *Integration) CanRelease(campaignID string) error {
	i.mu.RLock()
	defer i.mu.RUnlock()
	value, ok := i.state.Get(campaignID)
	if !ok {
		return errors.New("campaign not found")
	}
	if i.interlocked[campaignID] {
		return errors.New("campaign is interlocked")
	}
	if i.quality[campaignID] != value.StackGeneration {
		return errors.New("campaign quality generation is stale")
	}
	return nil
}

func (i *Integration) Snapshot() map[string]any {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return map[string]any{"quality": len(i.quality), "interlocked": len(i.interlocked)}
}
