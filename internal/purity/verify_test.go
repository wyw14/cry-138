package purity_test

import (
	"errors"
	"testing"
	"time"

	"github.com/wyw14/cry-138/internal/journal"
	"github.com/wyw14/cry-138/internal/model"
	"github.com/wyw14/cry-138/internal/purity"
	"github.com/wyw14/cry-138/internal/storage"
)

func TestProductReleaseWaitsForDurablePurityTrace(t *testing.T) {
	store, err := journal.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	recorder := journal.NewRecorder(store, journal.NewState())
	state := purity.NewState()
	window := purity.NewWindow(time.Minute)
	window.Reset("campaign-1", 1)
	storageState := storage.NewState("zone-a")
	control := purity.NewCoordinator(state, window, recorder, storageState)
	now := time.Now().UTC()
	values := []model.QualityEvidence{
		{ID: "quality-1", CampaignID: "campaign-1", StackGeneration: 1, SourceID: "chromatograph-1", Kind: "purity", Value: 99.999, Fresh: true, RecordedAt: now},
		{ID: "quality-2", CampaignID: "campaign-1", StackGeneration: 1, SourceID: "dewpoint-1", Kind: "dew-point", Value: -60, Fresh: true, RecordedAt: now},
	}
	for _, value := range values {
		if err := control.Observe(value); err != nil {
			t.Fatal(err)
		}
	}
	recorder.FailNext("purity-trace", errors.New("chromatogram short write"))
	if err := control.Release("campaign-1", 1, 1, now); err == nil {
		t.Fatal("release succeeded despite persistence failure")
	}
	if storageState.ProductAllowed("campaign-1") {
		t.Fatal("storage permit was published before durable purity evidence")
	}
}
