package compressor

import (
	"errors"
	"sync"

	"github.com/wyw14/cry-138/internal/model"
)

type Recovery struct {
	mu      sync.Mutex
	state   *State
	leases  *LeaseManager
	started map[string]bool
	early   map[string]bool
}

func NewRecovery(state *State, leases *LeaseManager) *Recovery {
	return &Recovery{state: state, leases: leases, started: make(map[string]bool), early: make(map[string]bool)}
}

func (r *Recovery) Resume(campaign model.Campaign, owner string, fencing int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if owner == "" || fencing < 1 {
		r.early[campaign.ID] = true
		return errors.New("storage ownership must be loaded before compressor recovery")
	}
	if campaign.Phase != model.PhaseCompressing && campaign.Phase != model.PhaseHolding {
		return errors.New("campaign is not eligible for compressor recovery")
	}
	r.state.Begin(campaign.ID, 60)
	r.started[campaign.ID] = true
	return nil
}

func (r *Recovery) StartedBeforeOwnership(campaignID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.early[campaignID]
}

func (r *Recovery) Started(campaignID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.started[campaignID]
}

func (r *Recovery) ActiveLeases() []model.Lease {
	return r.leases.Active()
}

func (r *Recovery) Stop(campaignID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.started, campaignID)
	r.state.Halt()
	r.leases.Release(campaignID)
}
