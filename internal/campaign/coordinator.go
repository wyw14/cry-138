package campaign

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-138/internal/compressor"
	"github.com/wyw14/cry-138/internal/model"
)

type Coordinator struct {
	mu          sync.Mutex
	state       *State
	compressor  *compressor.State
	cancel      map[string]context.CancelFunc
	rampStopped map[string]<-chan struct{}
}

func NewCoordinator(state *State, compressorState *compressor.State) *Coordinator {
	return &Coordinator{
		state:       state,
		compressor:  compressorState,
		cancel:      make(map[string]context.CancelFunc),
		rampStopped: make(map[string]<-chan struct{}),
	}
}

func (c *Coordinator) Start(value model.Campaign) error {
	if value.Phase != model.PhasePreparing {
		return errors.New("new campaign must be preparing")
	}
	return c.state.Create(value)
}

func (c *Coordinator) StartCompression(parent context.Context, campaignID string, target float64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	value, ok := c.state.Get(campaignID)
	if !ok {
		return errors.New("campaign not found")
	}
	if value.Phase != model.PhasePurifying && value.Phase != model.PhaseCompressing {
		return errors.New("campaign is not ready to compress")
	}
	ctx, cancel := context.WithCancel(parent)
	stopped := make(chan struct{})
	c.cancel[campaignID] = cancel
	c.rampStopped[campaignID] = stopped
	c.compressor.Begin(campaignID, target)
	go c.compressor.Ramp(ctx, 5*time.Millisecond, 1, stopped)
	return nil
}

func (c *Coordinator) SafetyStop(campaignID, reason string, now time.Time) error {
	c.mu.Lock()
	cancel := c.cancel[campaignID]
	stopped := c.rampStopped[campaignID]
	delete(c.cancel, campaignID)
	delete(c.rampStopped, campaignID)
	c.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if stopped != nil {
		select {
		case <-stopped:
		case <-time.After(250 * time.Millisecond):
			return errors.New("compressor ramp did not stop")
		}
	}
	_, err := c.state.Stop(campaignID, reason, now)
	return err
}

func (c *Coordinator) ActiveWorkers() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.cancel)
}
