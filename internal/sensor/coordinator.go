package sensor

import (
	"errors"
	"sync"
	"time"
)

type SafetyGate interface {
	SetLeak(sensorID string, active bool, observedAt time.Time)
	SetRecoveryEligible(sensorID string, eligible bool)
}

type Coordinator struct {
	mu       sync.Mutex
	detector *Detector
	gate     SafetyGate
	dwell    time.Duration
}

func NewCoordinator(detector *Detector, gate SafetyGate, dwell time.Duration) *Coordinator {
	return &Coordinator{detector: detector, gate: gate, dwell: dwell}
}

func (c *Coordinator) Ingest(sample Sample) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.detector.Observe(sample); err != nil {
		return err
	}
	active := c.detector.LeakActive(sample.SensorID)
	c.gate.SetLeak(sample.SensorID, active, sample.At)
	eligible := !active && c.detector.ContinuousSafe(sample.SensorID, c.dwell, sample.At)
	c.gate.SetRecoveryEligible(sample.SensorID, eligible)
	return nil
}

func (c *Coordinator) Recoverable(sensorID string, now time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.detector.LeakActive(sensorID) {
		return errors.New("leak is still active")
	}
	if !c.detector.ContinuousSafe(sensorID, c.dwell, now) {
		return errors.New("continuous safe dwell is incomplete")
	}
	return nil
}

func (c *Coordinator) ActiveSensors() []string {
	return c.detector.state.Active()
}
