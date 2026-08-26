package compressor

import (
	"errors"
	"fmt"
	"sync"

	"github.com/wyw14/cry-138/internal/model"
)

type RouteRecorder interface {
	Persist(kind, campaignID string, generation, epoch int64, payload map[string]any) (model.Event, error)
}

type RoutePublisher interface {
	Publish(route model.Route) error
}

type RouteCoordinator struct {
	mu        sync.Mutex
	recorder  RouteRecorder
	publisher RoutePublisher
	current   model.Route
}

func NewRouteCoordinator(recorder RouteRecorder, publisher RoutePublisher) *RouteCoordinator {
	return &RouteCoordinator{recorder: recorder, publisher: publisher}
}

func (c *RouteCoordinator) Switch(route model.Route, generation, epoch int64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !route.Purged || !route.Isolated {
		return errors.New("route purge and isolation are incomplete")
	}
	_, err := c.recorder.Persist("route-proof", route.CampaignID, generation, epoch, map[string]any{
		"zone":     route.Zone,
		"purged":   route.Purged,
		"isolated": route.Isolated,
		"fencing":  route.Fencing,
	})
	if err != nil {
		return fmt.Errorf("persist route proof: %w", err)
	}
	if err := c.publisher.Publish(route); err != nil {
		return fmt.Errorf("publish route: %w", err)
	}
	c.current = route
	return nil
}

func (c *RouteCoordinator) Current() model.Route {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.current
}

func (c *RouteCoordinator) Clear(campaignID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.current.CampaignID == campaignID {
		c.current.ValveOpen = false
		c.current = model.Route{}
	}
}
