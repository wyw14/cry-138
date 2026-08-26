package interlock

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/cry-138/internal/model"
)

type Integration struct {
	mu        sync.RWMutex
	control   *Coordinator
	shutdowns map[string]error
}

func NewIntegration(control *Coordinator) *Integration {
	return &Integration{control: control, shutdowns: make(map[string]error)}
}

func (i *Integration) PublishShutdown(campaignID string, safe bool, failure error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if !safe || failure != nil {
		i.shutdowns[campaignID] = failure
		return
	}
	delete(i.shutdowns, campaignID)
}

func (i *Integration) ShutdownFailure(campaignID string) error {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.shutdowns[campaignID]
}

func (i *Integration) AllowStorage(campaignID string, values []model.QualityEvidence, now time.Time) error {
	if err := i.control.EvaluateProduct(campaignID, values, now); err != nil {
		return err
	}
	if !i.control.Permit(campaignID) {
		return errors.New("interlock denied storage permit")
	}
	return nil
}

func (i *Integration) ProductPermit(campaignID string) bool {
	return i.control.Permit(campaignID)
}
