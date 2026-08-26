package vent

import (
	"sync"
)

type Integration struct {
	mu        sync.RWMutex
	shutdowns map[string]ShutdownStatus
}

type ShutdownStatus struct {
	Safe    bool
	Failure string
}

func NewIntegration() *Integration {
	return &Integration{shutdowns: make(map[string]ShutdownStatus)}
}

func (i *Integration) PublishShutdown(campaignID string, safe bool, failure error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	status := ShutdownStatus{Safe: safe}
	if safe {
		delete(i.shutdowns, campaignID)
		return
	}
	if failure != nil {
		status.Failure = failure.Error()
	}
	i.shutdowns[campaignID] = status
}

func (i *Integration) Status(campaignID string) ShutdownStatus {
	i.mu.RLock()
	defer i.mu.RUnlock()
	return i.shutdowns[campaignID]
}

func (i *Integration) All() map[string]ShutdownStatus {
	i.mu.RLock()
	defer i.mu.RUnlock()
	result := make(map[string]ShutdownStatus, len(i.shutdowns))
	for key, value := range i.shutdowns {
		result[key] = value
	}
	return result
}
