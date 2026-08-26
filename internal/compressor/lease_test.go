package compressor

import (
	"strconv"
	"sync"
	"testing"

	"github.com/wyw14/cry-138/internal/model"
)

// TestLeaseManagerReserveEnforcesCapacityUnderConcurrency reproduces the
// suction-capacity race: when two skids enter compressing at the same instant
// and each requests half of the total capacity, the manager must grant at most
// one lease per unit of capacity. The combined reservation must never exceed
// the configured cap, and any request that cannot be satisfied must be denied
// rather than silently oversold — otherwise both inlet valves open and the
// intake pressure runs over limit.
func TestLeaseManagerReserveEnforcesCapacityUnderConcurrency(t *testing.T) {
	const capacity = 100
	const requestors = 8
	const amount = 60 // any two together exceed the cap of 100

	manager := NewLeaseManager(capacity)

	// A start gate so every requestor reaches Reserve at the same instant.
	gate := make(chan struct{})
	var wg sync.WaitGroup
	type outcome struct {
		campaignID string
		lease      model.Lease
		err        error
	}
	results := make([]outcome, requestors)

	for i := 0; i < requestors; i++ {
		wg.Add(1)
		idx := i
		go func() {
			defer wg.Done()
			campaignID := CampaignIDFor(idx)
			<-gate
			lease, err := manager.Reserve(model.LeaseRequest{
				CampaignID: campaignID,
				SkidID:     "skid",
				Amount:     amount,
			})
			results[idx] = outcome{campaignID: campaignID, lease: lease, err: err}
		}()
	}
	close(gate)
	wg.Wait()

	granted := 0
	for _, r := range results {
		if r.err != nil {
			continue
		}
		if r.lease.ID == "" || r.lease.Amount != amount {
			t.Fatalf("granted lease for %s was incomplete: %#v", r.campaignID, r.lease)
		}
		granted++
	}

	// With a cap of 100 and 60-unit requests, at most one request can be granted.
	if granted > 1 {
		t.Fatalf("capacity oversold: %d leases granted, only 1 fits in %d", granted, capacity)
	}

	used, cap := manager.Usage()
	if used > cap {
		t.Fatalf("reserved capacity %d exceeds cap %d", used, cap)
	}
	if used != granted*amount {
		t.Fatalf("usage %d does not match %d granted leases of %d each", used, granted, amount)
	}
}

// CampaignIDFor returns a stable, distinct campaign identifier for a skid index.
func CampaignIDFor(i int) string {
	return "campaign-" + strconv.Itoa(i)
}
