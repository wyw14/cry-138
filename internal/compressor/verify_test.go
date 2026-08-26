package compressor_test

import (
	"sync"
	"testing"

	"github.com/wyw14/cry-138/internal/compressor"
	"github.com/wyw14/cry-138/internal/model"
	"github.com/wyw14/cry-138/internal/storage"
)

func TestConcurrentSkidsRespectCompressorSuctionCapacity(t *testing.T) {
	state := storage.NewState("zone-a", "zone-b")
	if err := state.AssignOwner("plant", 1); err != nil {
		t.Fatal(err)
	}
	state.SetProductAllowed("campaign-1", true)
	state.SetProductAllowed("campaign-2", true)
	routes := storage.NewController(state)
	first, err := routes.Prepare("zone-a", "campaign-1", "plant", 1, true, true)
	if err != nil {
		t.Fatal(err)
	}
	second, err := routes.Prepare("zone-b", "campaign-2", "plant", 1, true, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := routes.Publish(first); err != nil {
		t.Fatal(err)
	}
	if err := routes.Publish(second); err != nil {
		t.Fatal(err)
	}
	manager := compressor.NewLeaseManager(100)
	sink := storage.NewIntegration(state)
	integration := compressor.NewIntegration(manager, sink, routes)
	requests := []model.LeaseRequest{
		{CampaignID: "campaign-1", SkidID: "skid-1", Amount: 60, Epoch: 1},
		{CampaignID: "campaign-2", SkidID: "skid-2", Amount: 60, Epoch: 1},
	}
	start := make(chan struct{})
	results := make(chan error, len(requests))
	var wait sync.WaitGroup
	for index, request := range requests {
		wait.Add(1)
		go func(index int, request model.LeaseRequest) {
			defer wait.Done()
			<-start
			_, err := integration.AcquireAndOpen(request, []string{"zone-a", "zone-b"}[index])
			results <- err
		}(index, request)
	}
	close(start)
	wait.Wait()
	close(results)
	succeeded := 0
	for err := range results {
		if err == nil {
			succeeded++
		}
	}
	used, capacity := manager.Usage()
	if succeeded != 1 || used > capacity {
		t.Fatalf("capacity overbooked: successes=%d used=%d capacity=%d", succeeded, used, capacity)
	}
	open := 0
	for _, route := range state.Routes() {
		if route.ValveOpen {
			open++
		}
	}
	if open != 1 {
		t.Fatalf("expected one open storage route, got %d", open)
	}
}
