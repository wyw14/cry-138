package purity_test

import (
	"errors"
	"testing"
	"time"

	"github.com/wyw14/cry-138/internal/model"
	"github.com/wyw14/cry-138/internal/purity"
)

type timeoutAnalyzer struct{}

func (timeoutAnalyzer) Read(campaignID string, generation int64) (model.QualityEvidence, error) {
	return model.QualityEvidence{}, errors.New("analyzer timeout")
}

func TestPurityTimeoutCannotReuseStaleGoodEvidence(t *testing.T) {
	state := purity.NewState()
	now := time.Now().UTC()
	last := model.QualityEvidence{ID: "old", CampaignID: "campaign-old", StackGeneration: 1, SourceID: "chromatograph-1", Kind: "purity", Value: 99.999, Fresh: true, RecordedAt: now.Add(-time.Minute)}
	if err := state.Record(last); err != nil {
		t.Fatal(err)
	}
	reader := purity.NewReader(state, timeoutAnalyzer{})
	current := reader.Current("chromatograph-1", "campaign-new", 2, now)
	if current.Fresh {
		t.Fatalf("timeout result remained fresh: %#v", current)
	}
	if err := purity.AcceptForCompression(current, "campaign-new", 2, now, 30*time.Second); err == nil {
		t.Fatal("stale last-good evidence was accepted for compression")
	}
}
