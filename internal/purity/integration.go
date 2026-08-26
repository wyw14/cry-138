package purity

import (
	"errors"
	"time"

	"github.com/wyw14/cry-138/internal/model"
)

type Analyzer interface {
	Read(campaignID string, generation int64) (model.QualityEvidence, error)
}

type Reader struct {
	state    *State
	analyzer Analyzer
}

func NewReader(state *State, analyzer Analyzer) *Reader {
	return &Reader{state: state, analyzer: analyzer}
}

func (r *Reader) Current(sourceID, campaignID string, generation int64, now time.Time) model.QualityEvidence {
	value, err := r.analyzer.Read(campaignID, generation)
	if err != nil {
		return r.state.Timeout(sourceID, campaignID, generation, now)
	}
	value.Fresh = true
	value.RecordedAt = now
	if value.SourceID == "" {
		value.SourceID = sourceID
	}
	if recordErr := r.state.Record(value); recordErr != nil {
		value.Fresh = false
	}
	return value
}

func AcceptForCompression(value model.QualityEvidence, campaignID string, generation int64, now time.Time, maxAge time.Duration) error {
	if !value.Fresh {
		return errors.New("quality evidence is stale")
	}
	if value.CampaignID != campaignID || value.StackGeneration != generation {
		return errors.New("quality evidence identity does not match compression request")
	}
	if now.Sub(value.RecordedAt) > maxAge {
		return errors.New("quality evidence expired")
	}
	if value.Kind == "purity" && value.Value < 99.99 {
		return errors.New("hydrogen purity is below product threshold")
	}
	return nil
}
