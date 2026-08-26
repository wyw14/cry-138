package storage

import (
	"errors"
	"sort"
	"sync"

	"github.com/wyw14/cry-138/internal/model"
)

type State struct {
	mu             sync.RWMutex
	routes         map[string]model.Route
	productAllowed map[string]bool
	owner          string
	fencing        int64
}

func NewState(zones ...string) *State {
	routes := make(map[string]model.Route, len(zones))
	for _, zone := range zones {
		routes[zone] = model.Route{Zone: zone, Isolated: true}
	}
	return &State{routes: routes, productAllowed: make(map[string]bool)}
}

func (s *State) SetProductAllowed(campaignID string, allowed bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.productAllowed[campaignID] {
		return
	}
	s.productAllowed[campaignID] = allowed
}

func (s *State) ProductAllowed(campaignID string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.productAllowed[campaignID]
}

func (s *State) AssignOwner(owner string, fencing int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if owner == "" {
		return errors.New("storage owner is required")
	}
	if fencing <= s.fencing {
		return errors.New("storage fencing did not advance")
	}
	s.owner = owner
	s.fencing = fencing
	return nil
}

func (s *State) Owner() (string, int64) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.owner, s.fencing
}

func (s *State) Routes() []model.Route {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.Route, 0, len(s.routes))
	for _, route := range s.routes {
		result = append(result, route)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Zone < result[j].Zone })
	return result
}
