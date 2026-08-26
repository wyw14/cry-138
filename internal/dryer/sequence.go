package dryer

import (
	"errors"
	"math"
	"time"
)

type Sequence struct {
	state             *State
	pressureTolerance float64
}

func NewSequence(state *State, pressureTolerance float64) *Sequence {
	return &Sequence{state: state, pressureTolerance: pressureTolerance}
}

func (s *Sequence) Isolate(id string, now time.Time) error {
	bed, ok := s.state.Get(id)
	if !ok {
		return errors.New("dryer bed not found")
	}
	bed.Connected = false
	bed.OutletIsolated = true
	bed.Mode = "isolated"
	bed.UpdatedAt = now
	return s.state.Update(bed)
}

func (s *Sequence) Stable(fromID, toID string) bool {
	from, fromOK := s.state.Get(fromID)
	to, toOK := s.state.Get(toID)
	if !fromOK || !toOK || !from.OutletIsolated {
		return false
	}
	return math.Abs(from.Pressure-to.Pressure) <= s.pressureTolerance
}

func (s *Sequence) Connect(id string, now time.Time) error {
	bed, ok := s.state.Get(id)
	if !ok {
		return errors.New("dryer bed not found")
	}
	if bed.DewPoint > -40 {
		return errors.New("standby dryer bed is not regenerated")
	}
	for _, current := range s.state.All() {
		if current.ID != id && current.Connected {
			return errors.New("another dryer bed remains connected")
		}
	}
	bed.Connected = true
	bed.OutletIsolated = false
	bed.Mode = "drying"
	bed.UpdatedAt = now
	return s.state.Update(bed)
}

func (s *Sequence) MarkWet(id string, dewPoint, pressure float64, now time.Time) error {
	bed, ok := s.state.Get(id)
	if !ok {
		return errors.New("dryer bed not found")
	}
	bed.DewPoint = dewPoint
	bed.Pressure = pressure
	bed.Mode = "wet"
	bed.UpdatedAt = now
	return s.state.Update(bed)
}
