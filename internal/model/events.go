package model

import "time"

type Event struct {
	ID         string
	Sequence   int64
	Kind       string
	CampaignID string
	Generation int64
	Epoch      int64
	Payload    map[string]any
	RecordedAt time.Time
}

type Snapshot struct {
	Revision   string
	Sequence   int64
	Campaigns  map[string]Campaign
	Equipment  map[string]Equipment
	Routes     map[string]Route
	Incidents  map[string]Incident
	RecordedAt time.Time
}

func EmptySnapshot(revision string, now time.Time) Snapshot {
	return Snapshot{
		Revision:   revision,
		Campaigns:  make(map[string]Campaign),
		Equipment:  make(map[string]Equipment),
		Routes:     make(map[string]Route),
		Incidents:  make(map[string]Incident),
		RecordedAt: now,
	}
}

func (s Snapshot) Copy() Snapshot {
	copyValue := EmptySnapshot(s.Revision, s.RecordedAt)
	copyValue.Sequence = s.Sequence
	for key, value := range s.Campaigns {
		copyValue.Campaigns[key] = value
	}
	for key, value := range s.Equipment {
		copyValue.Equipment[key] = value
	}
	for key, value := range s.Routes {
		copyValue.Routes[key] = value
	}
	for key, value := range s.Incidents {
		copyValue.Incidents[key] = value
	}
	return copyValue
}
