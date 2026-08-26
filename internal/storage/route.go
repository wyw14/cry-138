package storage

import (
	"errors"
	"fmt"

	"github.com/wyw14/cry-138/internal/model"
)

type Controller struct {
	state *State
}

func NewController(state *State) *Controller {
	return &Controller{state: state}
}

func (c *Controller) Prepare(zone, campaignID, owner string, fencing int64, purged, isolated bool) (model.Route, error) {
	if zone == "" || campaignID == "" {
		return model.Route{}, errors.New("route identity is required")
	}
	currentOwner, currentFencing := c.state.Owner()
	if owner != currentOwner || fencing != currentFencing {
		return model.Route{}, errors.New("route owner is not current")
	}
	if !purged || !isolated {
		return model.Route{}, errors.New("purge and isolation proofs are required")
	}
	return model.Route{
		Zone:       zone,
		Owner:      owner,
		Fencing:    fencing,
		Purged:     purged,
		Isolated:   isolated,
		CampaignID: campaignID,
	}, nil
}

func (c *Controller) Publish(route model.Route) error {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	if route.Owner != c.state.owner || route.Fencing != c.state.fencing {
		return errors.New("route fencing is stale")
	}
	if !route.Purged || !route.Isolated {
		return errors.New("route proof is incomplete")
	}
	current, ok := c.state.routes[route.Zone]
	if !ok {
		return fmt.Errorf("unknown storage zone %s", route.Zone)
	}
	for zone, value := range c.state.routes {
		value.ValveOpen = false
		c.state.routes[zone] = value
	}
	current.Owner = route.Owner
	current.Fencing = route.Fencing
	current.Purged = route.Purged
	current.Isolated = route.Isolated
	current.CampaignID = route.CampaignID
	c.state.routes[route.Zone] = current
	return nil
}

func (c *Controller) Open(zone, campaignID string, fencing int64) error {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	route, ok := c.state.routes[zone]
	if !ok {
		return fmt.Errorf("unknown storage zone %s", zone)
	}
	if !c.state.productAllowed[campaignID] {
		return errors.New("product permit is not active")
	}
	if route.CampaignID != campaignID || route.Fencing != fencing || fencing != c.state.fencing {
		return errors.New("route campaign or fencing is stale")
	}
	route.ValveOpen = true
	c.state.routes[zone] = route
	return nil
}

func (c *Controller) Close(zone string) error {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()
	route, ok := c.state.routes[zone]
	if !ok {
		return fmt.Errorf("unknown storage zone %s", zone)
	}
	route.ValveOpen = false
	c.state.routes[zone] = route
	return nil
}
