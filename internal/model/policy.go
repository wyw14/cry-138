package model

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

func ValidTransition(from, to CampaignPhase) bool {
	allowed := map[CampaignPhase][]CampaignPhase{
		PhasePreparing:   {PhaseRamping, PhaseStopped},
		PhaseRamping:     {PhaseProducing, PhaseStopped},
		PhaseProducing:   {PhasePurifying, PhaseStopped},
		PhasePurifying:   {PhaseCompressing, PhaseStopped},
		PhaseCompressing: {PhaseHolding, PhaseStopped},
		PhaseHolding:     {PhaseProducing, PhaseStopped},
		PhaseStopped:     {PhasePreparing},
	}
	for _, candidate := range allowed[from] {
		if candidate == to {
			return true
		}
	}
	return false
}

func ValidateCampaign(c Campaign) error {
	if c.ID == "" || c.SkidID == "" {
		return errors.New("campaign identity is required")
	}
	if c.StackGeneration < 1 || c.CommandEpoch < 1 {
		return errors.New("campaign generation and epoch must be positive")
	}
	if c.StartedAt.IsZero() || c.UpdatedAt.Before(c.StartedAt) {
		return errors.New("campaign timestamps are invalid")
	}
	return nil
}

func IndependentEvidence(values []QualityEvidence, now time.Time, maxAge time.Duration) []QualityEvidence {
	bySource := make(map[string]QualityEvidence)
	for _, value := range values {
		if !value.Fresh || now.Sub(value.RecordedAt) > maxAge {
			continue
		}
		source := value.SourceID
		if value.DerivedFrom != "" {
			source = value.DerivedFrom
		}
		current, ok := bySource[source]
		if !ok || value.RecordedAt.After(current.RecordedAt) {
			bySource[source] = value
		}
	}
	result := make([]QualityEvidence, 0, len(bySource))
	for _, value := range bySource {
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].SourceID < result[j].SourceID
	})
	return result
}

func MergeFailures(operation string, failures ...error) error {
	active := make([]error, 0, len(failures))
	for _, failure := range failures {
		if failure != nil {
			active = append(active, fmt.Errorf("%s: %w", operation, failure))
		}
	}
	return errors.Join(active...)
}
