package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/wyw14/cry-138/internal/model"
)

type RecoveryCoordinator struct {
	runtime *Runtime
}

func NewRecoveryCoordinator(runtime *Runtime) *RecoveryCoordinator {
	return &RecoveryCoordinator{runtime: runtime}
}

func (c *RecoveryCoordinator) Recover(snapshot model.Snapshot, campaignID string) error {
	if snapshot.Revision == "" {
		return errors.New("snapshot revision is required")
	}
	if err := c.runtime.CampaignRecovery.Restore(snapshot); err != nil {
		return fmt.Errorf("restore campaigns: %w", err)
	}
	if err := c.runtime.StorageRecovery.Restore(snapshot); err != nil {
		return fmt.Errorf("restore storage: %w", err)
	}
	owner, fencing := c.runtime.StorageState.Owner()
	value, ok := c.runtime.CampaignState.Get(campaignID)
	if !ok {
		return errors.New("recovery campaign not found")
	}
	if err := c.runtime.CompressorRecovery.Resume(value, owner, fencing); err != nil {
		return fmt.Errorf("resume compressor: %w", err)
	}
	return nil
}

func (c *RecoveryCoordinator) Replay() ([]model.Event, error) {
	events, err := c.runtime.JournalRecovery.Load()
	if err != nil {
		return nil, err
	}
	if err := c.runtime.InterlockRecovery.Apply(events); err != nil {
		return nil, err
	}
	return events, nil
}

func (c *RecoveryCoordinator) Snapshot(revision string) model.Snapshot {
	base := model.EmptySnapshot(revision, time.Now().UTC())
	withCampaigns := c.runtime.CampaignRecovery.Snapshot(revision, base)
	return c.runtime.StorageRecovery.Snapshot(revision, withCampaigns)
}
