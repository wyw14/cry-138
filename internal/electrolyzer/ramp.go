package electrolyzer

import (
	"context"
	"errors"
	"time"
)

type RampPlan struct {
	Start    float64
	Target   float64
	Step     float64
	Interval time.Duration
}

func (p RampPlan) Validate() error {
	if p.Start < 0 || p.Target <= p.Start {
		return errors.New("ramp target must exceed start")
	}
	if p.Step <= 0 || p.Interval <= 0 {
		return errors.New("ramp step and interval must be positive")
	}
	return nil
}

func Ramp(ctx context.Context, state *State, skidID, campaignID string, epoch int64, plan RampPlan) error {
	if err := plan.Validate(); err != nil {
		return err
	}
	current := plan.Start
	if err := state.SetCurrent(skidID, campaignID, epoch, current, time.Now().UTC()); err != nil {
		return err
	}
	ticker := time.NewTicker(plan.Interval)
	defer ticker.Stop()
	for current < plan.Target {
		select {
		case <-ctx.Done():
			state.Stop(skidID, time.Now().UTC())
			return ctx.Err()
		case now := <-ticker.C:
			current += plan.Step
			if current > plan.Target {
				current = plan.Target
			}
			if err := state.SetCurrent(skidID, campaignID, epoch, current, now.UTC()); err != nil {
				return err
			}
		}
	}
	return nil
}
