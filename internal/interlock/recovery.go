package interlock

import (
	"errors"
	"time"

	"github.com/wyw14/cry-138/internal/model"
)

type Recovery struct {
	control *Coordinator
}

func NewRecovery(control *Coordinator) *Recovery {
	return &Recovery{control: control}
}

func (r *Recovery) Apply(events []model.Event) error {
	for _, event := range events {
		switch event.Kind {
		case "leak-detected":
			sensorID, _ := event.Payload["sensor"].(string)
			if sensorID == "" {
				return errors.New("leak event has no sensor")
			}
			r.control.SetLeak(sensorID, true, event.RecordedAt)
		case "leak-cleared":
			sensorID, _ := event.Payload["sensor"].(string)
			r.control.SetLeak(sensorID, false, event.RecordedAt)
			r.control.SetRecoveryEligible(sensorID, false)
		}
	}
	return nil
}

func (r *Recovery) Ready(sensorIDs []string, now time.Time) bool {
	if now.IsZero() {
		return false
	}
	for _, sensorID := range sensorIDs {
		if !r.control.RecoveryEligible(sensorID) {
			return false
		}
	}
	return true
}
