package interlock_test

import (
	"testing"
	"time"

	"github.com/wyw14/cry-138/internal/interlock"
	"github.com/wyw14/cry-138/internal/model"
)

func TestProductPermitRequiresIndependentQualitySources(t *testing.T) {
	now := time.Now().UTC()
	values := []model.QualityEvidence{
		{ID: "raw", CampaignID: "campaign-1", StackGeneration: 1, SourceID: "chromatograph-1", Kind: "purity", Value: 99.999, Fresh: true, RecordedAt: now},
		{ID: "derived", CampaignID: "campaign-1", StackGeneration: 1, SourceID: "calculated-purity", DerivedFrom: "chromatograph-1", Kind: "dew-point", Value: -60, Fresh: true, RecordedAt: now},
	}
	control := interlock.NewCoordinator(interlock.NewArbiter(2, time.Minute))
	if err := control.EvaluateProduct("campaign-1", values, now); err == nil {
		t.Fatal("one physical analyzer was counted as two independent votes")
	}
	if control.Permit("campaign-1") {
		t.Fatal("storage product permit opened without independent evidence")
	}
}
