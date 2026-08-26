package interlock

import "time"

func (c *Coordinator) SetLeak(sensorID string, active bool, observedAt time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.leaks[sensorID] = active
	c.updatedAt[sensorID] = observedAt
	if active {
		for campaignID := range c.permits {
			c.permits[campaignID] = false
		}
	}
}

func (c *Coordinator) SetRecoveryEligible(sensorID string, eligible bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.recoverable[sensorID] = eligible
}

func (c *Coordinator) Permit(campaignID string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.permits[campaignID] && !c.anyLeak()
}

func (c *Coordinator) RecoveryEligible(sensorID string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.recoverable[sensorID]
}

func (c *Coordinator) anyLeak() bool {
	for _, active := range c.leaks {
		if active {
			return true
		}
	}
	return false
}
