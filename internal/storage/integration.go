package storage

import (
	"errors"
	"sync"

	"github.com/wyw14/cry-138/internal/model"
)

type Integration struct {
	mu      sync.RWMutex
	state   *State
	leases  map[string]model.Lease
	blocked map[string]string
}

func NewIntegration(state *State) *Integration {
	return &Integration{
		state:   state,
		leases:  make(map[string]model.Lease),
		blocked: make(map[string]string),
	}
}

func (i *Integration) CommitLease(lease model.Lease) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	if lease.ID == "" || lease.CampaignID == "" || lease.Amount <= 0 {
		return errors.New("invalid compressor lease")
	}
	i.leases[lease.CampaignID] = lease
	delete(i.blocked, lease.CampaignID)
	return nil
}

func (i *Integration) RevokeLease(campaignID, reason string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	delete(i.leases, campaignID)
	i.blocked[campaignID] = reason
}

func (i *Integration) CanReceive(campaignID string, fencing int64) bool {
	i.mu.RLock()
	defer i.mu.RUnlock()
	lease, ok := i.leases[campaignID]
	if !ok || lease.Fencing != fencing {
		return false
	}
	return i.state.ProductAllowed(campaignID)
}

func (i *Integration) Lease(campaignID string) (model.Lease, bool) {
	i.mu.RLock()
	defer i.mu.RUnlock()
	lease, ok := i.leases[campaignID]
	return lease, ok
}

func (i *Integration) BlockReason(campaignID string) string {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.blocked[campaignID]
}
