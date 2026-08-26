package electrolyzer

import (
	"errors"
	"sync"
	"time"
)

type QualityInvalidator interface {
	InvalidateGeneration(campaignID string, generation int64)
}

type CampaignGeneration interface {
	ReplaceGeneration(campaignID string, generation int64)
}

type Coordinator struct {
	mu         sync.Mutex
	state      *State
	quality    QualityInvalidator
	campaigns  CampaignGeneration
	generation map[string]int64
}

func NewCoordinator(state *State, quality QualityInvalidator, campaigns CampaignGeneration) *Coordinator {
	return &Coordinator{state: state, quality: quality, campaigns: campaigns, generation: make(map[string]int64)}
}

func (c *Coordinator) ReplaceStack(skidID, campaignID string, now time.Time) (int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	values := c.state.All()
	found := false
	for _, value := range values {
		if value.ID == skidID {
			found = true
			break
		}
	}
	if !found {
		return 0, errors.New("electrolyzer skid not found")
	}
	c.generation[skidID]++
	if c.generation[skidID] < 2 {
		c.generation[skidID] = 2
	}
	generation := c.generation[skidID]
	c.quality.InvalidateGeneration(campaignID, generation)
	c.campaigns.ReplaceGeneration(campaignID, generation)
	return generation, nil
}

func (c *Coordinator) Generation(skidID string) int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.generation[skidID] == 0 {
		return 1
	}
	return c.generation[skidID]
}

func (c *Coordinator) HealthyCount() int {
	count := 0
	for _, value := range c.state.All() {
		if value.Healthy {
			count++
		}
	}
	return count
}
