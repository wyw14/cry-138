package dryer

import (
	"errors"
	"sync"
	"time"
)

type Coordinator struct {
	mu       sync.Mutex
	sequence *Sequence
	switches int64
}

func NewCoordinator(sequence *Sequence) *Coordinator {
	return &Coordinator{sequence: sequence}
}

func (c *Coordinator) Switch(wetID, standbyID string, now time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if wetID == standbyID {
		return errors.New("dryer switch requires distinct beds")
	}
	if err := c.sequence.Isolate(wetID, now); err != nil {
		return err
	}
	if !c.sequence.Stable(wetID, standbyID) {
		return errors.New("dryer pressure is not stable after wet bed isolation")
	}
	if err := c.sequence.Connect(standbyID, now); err != nil {
		return err
	}
	c.switches++
	return nil
}

func (c *Coordinator) SwitchCount() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.switches
}

func (c *Coordinator) Status() map[string]any {
	return map[string]any{
		"active":   c.sequence.state.Active(),
		"beds":     c.sequence.state.All(),
		"switches": c.SwitchCount(),
	}
}
