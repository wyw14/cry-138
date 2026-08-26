package interlock

import (
	"errors"
	"time"

	"github.com/wyw14/cry-138/internal/model"
)

type Arbiter struct {
	minimumSources int
	maxAge         time.Duration
}

func NewArbiter(minimumSources int, maxAge time.Duration) *Arbiter {
	return &Arbiter{minimumSources: minimumSources, maxAge: maxAge}
}

func (a *Arbiter) ProductPermit(values []model.QualityEvidence, now time.Time) error {
	independent := model.IndependentEvidence(values, now, a.maxAge)
	if len(independent) < a.minimumSources {
		return errors.New("independent quality sources are insufficient")
	}
	purityOK := false
	dewPointOK := false
	for _, value := range independent {
		if value.Kind == "purity" && value.Value >= 99.99 {
			purityOK = true
		}
		if value.Kind == "dew-point" && value.Value <= -40 {
			dewPointOK = true
		}
	}
	if !purityOK || !dewPointOK {
		return errors.New("quality thresholds are not satisfied")
	}
	return nil
}

func (a *Arbiter) IndependentCount(values []model.QualityEvidence, now time.Time) int {
	return len(model.IndependentEvidence(values, now, a.maxAge))
}
