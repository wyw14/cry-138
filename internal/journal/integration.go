package journal

import (
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-138/internal/model"
)

type Recorder struct {
	mu       sync.Mutex
	store    *Store
	state    *State
	failures map[string]error
}

func NewRecorder(store *Store, state *State) *Recorder {
	return &Recorder{store: store, state: state, failures: make(map[string]error)}
}

func (r *Recorder) FailNext(kind string, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.failures[kind] = err
}

func (r *Recorder) Persist(kind, campaignID string, generation, epoch int64, payload map[string]any) (model.Event, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if failure := r.failures[kind]; failure != nil {
		delete(r.failures, kind)
		return model.Event{}, failure
	}
	event := model.Event{
		ID:         uuid.NewString(),
		Sequence:   r.state.NextSequence(),
		Kind:       kind,
		CampaignID: campaignID,
		Generation: generation,
		Epoch:      epoch,
		Payload:    payload,
		RecordedAt: time.Now().UTC(),
	}
	if err := r.store.Append(event); err != nil {
		return model.Event{}, fmt.Errorf("persist %s: %w", kind, err)
	}
	if err := r.state.Apply(event); err != nil {
		return model.Event{}, err
	}
	return event, nil
}

func (r *Recorder) Recent(limit int) []model.Event {
	return r.state.Recent(limit)
}

func (r *Recorder) Sequence() int64 {
	return r.state.Sequence()
}
