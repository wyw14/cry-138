package service_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-138/internal/model"
	"github.com/wyw14/cry-138/internal/service"
)

func TestRecoveryLoadsStorageFencingBeforeCompression(t *testing.T) {
	runtime, err := service.NewRuntime(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	campaign := model.Campaign{ID: "campaign-1", SkidID: "skid-1", StackGeneration: 1, Phase: model.PhaseCompressing, CommandEpoch: 2, StartedAt: now.Add(-time.Minute), UpdatedAt: now}
	snapshot := model.EmptySnapshot("revision-1", now)
	snapshot.Campaigns[campaign.ID] = campaign
	snapshot.Routes["zone-a"] = model.Route{Zone: "zone-a", Owner: "new-owner", Fencing: 9, Purged: true, Isolated: true, CampaignID: campaign.ID}
	recovery := service.NewRecoveryCoordinator(runtime)
	if err := recovery.Recover(snapshot, campaign.ID); err != nil {
		t.Fatal(err)
	}
	if runtime.CompressorRecovery.StartedBeforeOwnership(campaign.ID) {
		t.Fatal("compressor started before storage ownership was restored")
	}
	if !runtime.CompressorRecovery.Started(campaign.ID) {
		t.Fatal("compressor did not resume after storage fencing was restored")
	}
	owner, fencing := runtime.StorageState.Owner()
	if owner != "new-owner" || fencing != 9 {
		t.Fatalf("unexpected restored storage owner: %s/%d", owner, fencing)
	}
}
