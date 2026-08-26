package interlock

import (
	"sync"
	"time"

	"github.com/wyw14/cry-138/internal/model"
)

type Coordinator struct {
	mu          sync.RWMutex
	arbiter     *Arbiter
	permits     map[string]bool
	leaks       map[string]bool
	recoverable map[string]bool
	updatedAt   map[string]time.Time
}

func NewCoordinator(arbiter *Arbiter) *Coordinator {
	return &Coordinator{
		arbiter:     arbiter,
		permits:     make(map[string]bool),
		leaks:       make(map[string]bool),
		recoverable: make(map[string]bool),
		updatedAt:   make(map[string]time.Time),
	}
}

func (c *Coordinator) EvaluateProduct(campaignID string, values []model.QualityEvidence, now time.Time) error {
	err := c.arbiter.ProductPermit(values, now)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.permits[campaignID] = err == nil && !c.anyLeak()
	c.updatedAt[campaignID] = now
	return err
}
