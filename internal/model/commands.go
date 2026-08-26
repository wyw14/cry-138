package model

import (
	"errors"
	"time"
)

type Command struct {
	ID         string
	CampaignID string
	Equipment  string
	Epoch      int64
	Action     string
	IssuedAt   time.Time
}

type Proof struct {
	ID         string
	CommandID  string
	CampaignID string
	Kind       string
	Accepted   bool
	RecordedAt time.Time
}

type LeaseRequest struct {
	CampaignID string
	SkidID     string
	Amount     int
	Epoch      int64
}

type Lease struct {
	ID         string
	CampaignID string
	SkidID     string
	Amount     int
	Fencing    int64
	GrantedAt  time.Time
	ReleasedAt time.Time
}

type Operation struct {
	ID         string
	Kind       string
	CampaignID string
	SkidID     string
	Zone       string
	Amount     int
	Requested  time.Time
}

type Result struct {
	OperationID string
	Accepted    bool
	State       string
	Details     map[string]any
	Err         error
}

func (r Result) Error() error {
	if r.Err != nil {
		return r.Err
	}
	if !r.Accepted {
		return errors.New(r.State)
	}
	return nil
}
