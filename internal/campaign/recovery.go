package campaign

import (
	"errors"
	"time"

	"github.com/wyw14/cry-138/internal/model"
)

type Recovery struct {
	state *State
}

func NewRecovery(state *State) *Recovery {
	return &Recovery{state: state}
}

func (r *Recovery) Restore(snapshot model.Snapshot) error {
	if snapshot.Revision == "" {
		return errors.New("snapshot revision is required")
	}
	for _, value := range snapshot.Campaigns {
		if err := model.ValidateCampaign(value); err != nil {
			return err
		}
		r.state.mu.Lock()
		r.state.campaigns[value.ID] = value
		r.state.mu.Unlock()
	}
	return nil
}

func (r *Recovery) Snapshot(revision string, base model.Snapshot) model.Snapshot {
	copyValue := base.Copy()
	copyValue.Revision = revision
	copyValue.RecordedAt = time.Now().UTC()
	for _, value := range r.state.All() {
		copyValue.Campaigns[value.ID] = value
	}
	return copyValue
}

func (r *Recovery) Recoverable() []model.Campaign {
	values := make([]model.Campaign, 0)
	for _, value := range r.state.All() {
		if value.Phase != model.PhaseStopped {
			values = append(values, value)
		}
	}
	return values
}
