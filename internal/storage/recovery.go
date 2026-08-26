package storage

import (
	"errors"
	"fmt"

	"github.com/wyw14/cry-138/internal/model"
)

type Recovery struct {
	state      *State
	controller *Controller
}

func NewRecovery(state *State, controller *Controller) *Recovery {
	return &Recovery{state: state, controller: controller}
}

func (r *Recovery) Restore(snapshot model.Snapshot) error {
	if snapshot.Revision == "" {
		return errors.New("snapshot revision is required")
	}
	maxFencing := int64(0)
	owner := ""
	for _, route := range snapshot.Routes {
		if route.Fencing > maxFencing {
			maxFencing = route.Fencing
			owner = route.Owner
		}
	}
	if owner != "" {
		if err := r.state.AssignOwner(owner, maxFencing); err != nil {
			return fmt.Errorf("restore storage owner: %w", err)
		}
	}
	for _, route := range snapshot.Routes {
		if route.Owner == "" {
			continue
		}
		if err := r.controller.Publish(route); err != nil {
			return fmt.Errorf("restore route %s: %w", route.Zone, err)
		}
	}
	return nil
}

func (r *Recovery) Snapshot(revision string, base model.Snapshot) model.Snapshot {
	copyValue := base.Copy()
	copyValue.Revision = revision
	for _, route := range r.state.Routes() {
		copyValue.Routes[route.Zone] = route
	}
	return copyValue
}
