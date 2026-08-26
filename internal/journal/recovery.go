package journal

import (
	"fmt"
	"sort"
	"time"

	"github.com/wyw14/cry-138/internal/model"
)

type Recovery struct {
	store *Store
	state *State
}

func NewRecovery(store *Store, state *State) *Recovery {
	return &Recovery{store: store, state: state}
}

func (r *Recovery) Load() ([]model.Event, error) {
	events, err := r.store.Events()
	if err != nil {
		return nil, err
	}
	sort.SliceStable(events, func(i, j int) bool {
		return events[i].Sequence < events[j].Sequence
	})
	for index, event := range events {
		if event.Sequence != int64(index+1) {
			return nil, fmt.Errorf("journal sequence gap at %d", index+1)
		}
	}
	r.state.Restore(events)
	return events, nil
}

func (r *Recovery) Rebuild(revision string) (model.Snapshot, error) {
	events, err := r.Load()
	if err != nil {
		return model.Snapshot{}, err
	}
	snapshot := model.EmptySnapshot(revision, latestTime(events))
	for _, event := range events {
		snapshot.Sequence = event.Sequence
		if event.Kind == "incident-opened" {
			snapshot.Incidents[event.ID] = model.Incident{
				ID:         event.ID,
				CampaignID: event.CampaignID,
				Severity:   stringValue(event.Payload, "severity"),
				Code:       stringValue(event.Payload, "code"),
				Message:    stringValue(event.Payload, "message"),
				Active:     true,
				OpenedAt:   event.RecordedAt,
			}
		}
	}
	return snapshot, nil
}

func latestTime(events []model.Event) time.Time {
	if len(events) == 0 {
		return time.Now().UTC()
	}
	return events[len(events)-1].RecordedAt
}

func stringValue(payload map[string]any, key string) string {
	value, _ := payload[key].(string)
	return value
}
