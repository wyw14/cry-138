package model

import "time"

type CampaignPhase string

const (
	PhasePreparing   CampaignPhase = "preparing"
	PhaseRamping     CampaignPhase = "ramping"
	PhaseProducing   CampaignPhase = "producing"
	PhasePurifying   CampaignPhase = "purifying"
	PhaseCompressing CampaignPhase = "compressing"
	PhaseHolding     CampaignPhase = "holding"
	PhaseStopped     CampaignPhase = "stopped"
)

type Campaign struct {
	ID              string
	SkidID          string
	StackGeneration int64
	Phase           CampaignPhase
	CommandEpoch    int64
	StartedAt       time.Time
	UpdatedAt       time.Time
	StopReason      string
}

type Equipment struct {
	ID         string
	Kind       string
	CampaignID string
	Generation int64
	Epoch      int64
	Mode       string
	Value      float64
	Healthy    bool
	UpdatedAt  time.Time
}

type QualityEvidence struct {
	ID              string
	CampaignID      string
	StackGeneration int64
	SourceID        string
	DerivedFrom     string
	Kind            string
	Value           float64
	Fresh           bool
	RecordedAt      time.Time
}

type Route struct {
	Zone       string
	Owner      string
	Fencing    int64
	ValveOpen  bool
	Purged     bool
	Isolated   bool
	CampaignID string
}

type Incident struct {
	ID         string
	CampaignID string
	Severity   string
	Code       string
	Message    string
	Active     bool
	OpenedAt   time.Time
	ClosedAt   time.Time
}
