package separator

import (
	"errors"
	"fmt"
	"time"

	"github.com/wyw14/cry-138/internal/model"
)

type StopAction func() error

type SafePublisher interface {
	PublishShutdown(campaignID string, safe bool, failure error)
}

type Coordinator struct {
	drain     *Controller
	stop      StopAction
	publisher SafePublisher
}

func NewCoordinator(drain *Controller, stop StopAction, publisher SafePublisher) *Coordinator {
	return &Coordinator{drain: drain, stop: stop, publisher: publisher}
}

func (c *Coordinator) Shutdown(campaignID string, now time.Time) error {
	if campaignID == "" {
		return errors.New("campaign identity is required")
	}
	drainErr := c.drain.Drain(now)
	stopErr := c.stop()
	failure := model.MergeFailures("shutdown", drainErr, stopErr)
	c.publisher.PublishShutdown(campaignID, failure == nil && c.drain.IsSafe(), failure)
	if failure != nil {
		return fmt.Errorf("separator shutdown failed: %w", failure)
	}
	return nil
}

func (c *Coordinator) Status() map[string]any {
	level, open, safe, message, updated := c.drain.state.Snapshot()
	return map[string]any{
		"level":      level,
		"drain_open": open,
		"safe":       safe,
		"failure":    message,
		"updated_at": updated,
	}
}
