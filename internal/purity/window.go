package purity

import (
	"sync"
	"time"

	"github.com/wyw14/cry-138/internal/model"
)

type Window struct {
	mu         sync.RWMutex
	campaignID string
	generation int64
	maxAge     time.Duration
	values     []model.QualityEvidence
}

func NewWindow(maxAge time.Duration) *Window {
	return &Window{maxAge: maxAge, values: make([]model.QualityEvidence, 0, 16)}
}

func (w *Window) Reset(campaignID string, generation int64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.campaignID = campaignID
	w.generation = generation
	w.values = w.values[:0]
}

func (w *Window) Add(value model.QualityEvidence) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if value.CampaignID != w.campaignID || value.StackGeneration != w.generation {
		return false
	}
	w.values = append(w.values, value)
	return true
}

func (w *Window) Independent(now time.Time) []model.QualityEvidence {
	w.mu.RLock()
	defer w.mu.RUnlock()
	copyValues := make([]model.QualityEvidence, len(w.values))
	copy(copyValues, w.values)
	return model.IndependentEvidence(copyValues, now, w.maxAge)
}

func (w *Window) Qualified(now time.Time, minimumSources int, minimumPurity float64, maximumDewPoint float64) bool {
	values := w.Independent(now)
	if len(values) < minimumSources {
		return false
	}
	purityOK := false
	dewPointOK := false
	for _, value := range values {
		switch value.Kind {
		case "purity":
			purityOK = purityOK || value.Value >= minimumPurity
		case "dew-point":
			dewPointOK = dewPointOK || value.Value <= maximumDewPoint
		}
	}
	return purityOK && dewPointOK
}

func (w *Window) Identity() (string, int64) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.campaignID, w.generation
}
