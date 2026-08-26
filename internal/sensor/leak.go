package sensor

import (
	"errors"
	"time"
)

type Detector struct {
	state     *State
	threshold float64
	maxGap    time.Duration
}

func NewDetector(state *State, threshold float64, maxGap time.Duration) *Detector {
	return &Detector{state: state, threshold: threshold, maxGap: maxGap}
}

func (d *Detector) Observe(sample Sample) error {
	if sample.SensorID == "" || sample.At.IsZero() {
		return errors.New("leak sample identity and time are required")
	}
	if sample.PPM < 0 {
		return errors.New("leak sample cannot be negative")
	}
	d.state.Add(sample)
	return nil
}

func (d *Detector) LeakActive(sensorID string) bool {
	latest, ok := d.state.Latest(sensorID)
	return ok && latest.Online && latest.PPM >= d.threshold
}

func (d *Detector) ContinuousSafe(sensorID string, duration time.Duration, now time.Time) bool {
	values := d.state.Samples(sensorID)
	if len(values) < 2 {
		return false
	}
	start := values[len(values)-1].At
	previous := start
	for index := len(values) - 1; index >= 0; index-- {
		value := values[index]
		if !value.Online || value.PPM >= d.threshold || previous.Sub(value.At) > d.maxGap {
			break
		}
		start = value.At
		previous = value.At
	}
	return now.Sub(start) >= duration && now.Sub(values[len(values)-1].At) <= d.maxGap
}

func (d *Detector) MaximumGap() time.Duration {
	return d.maxGap
}
