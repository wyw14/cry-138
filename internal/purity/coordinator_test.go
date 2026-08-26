package purity

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/wyw14/cry-138/internal/model"
)

// fakeRecorder lets a test inject a persistence failure for "purity-trace".
type fakeRecorder struct {
	mu         sync.Mutex
	failTrace  bool
	persisted  int
	lastPayload map[string]any
}

func (f *fakeRecorder) Persist(kind, campaignID string, generation, epoch int64, payload map[string]any) (model.Event, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.persisted++
	f.lastPayload = payload
	if kind == "purity-trace" && f.failTrace {
		return model.Event{}, errors.New("chromatogram validation failed")
	}
	return model.Event{Kind: kind, CampaignID: campaignID, Generation: generation, Epoch: epoch}, nil
}

// fakeGate records every SetProductAllowed call so a test can assert the valve
// never opened while persistence was failing.
type fakeGate struct {
	mu      sync.Mutex
	allowed map[string]bool
}

func newFakeGate() *fakeGate {
	return &fakeGate{allowed: make(map[string]bool)}
}

func (g *fakeGate) SetProductAllowed(campaignID string, allowed bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.allowed[campaignID] = allowed
}

func (g *fakeGate) isOpen(campaignID string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.allowed[campaignID]
}

// sample fills a window with two independent, qualified sources so Release
// passes the threshold checks and reaches the persistence call.
func sample(now time.Time, sourceID, kind string, value float64) model.QualityEvidence {
	return model.QualityEvidence{
		CampaignID: "campaign-1", StackGeneration: 1, SourceID: sourceID,
		Kind: kind, Value: value, Fresh: true, RecordedAt: now,
	}
}

func buildCoordinator(now time.Time, failTrace bool) (*Coordinator, *fakeRecorder, *fakeGate) {
	state := NewState()
	window := NewWindow(30 * time.Second)
	window.Reset("campaign-1", 1)
	recorder := &fakeRecorder{failTrace: failTrace}
	gate := newFakeGate()
	coordinator := NewCoordinator(state, window, recorder, gate)
	_ = coordinator.Observe(sample(now, "purity-sensor-1", "purity", 99.99))
	_ = coordinator.Observe(sample(now, "purity-sensor-2", "dew-point", -45))
	return coordinator, recorder, gate
}

// Release must durably persist the purity trace before opening the product gate.
// When persistence succeeds the campaign is released and the valve opens.
func TestReleasePersistsTraceBeforeOpeningGate(t *testing.T) {
	now := time.Now().UTC()
	coordinator, recorder, gate := buildCoordinator(now, false)

	if err := coordinator.Release("campaign-1", 1, 1, now); err != nil {
		t.Fatalf("release failed: %v", err)
	}
	if recorder.persisted != 1 {
		t.Fatalf("expected one persistence call, got %d", recorder.persisted)
	}
	if !coordinator.Released("campaign-1", 1) {
		t.Fatal("campaign should be marked released after persistence succeeds")
	}
	if !gate.isOpen("campaign-1") {
		t.Fatal("product gate should be open after persistence succeeds")
	}
}

// Release must NOT open the product gate or mark the campaign released when the
// chromatogram trace fails to persist. This is the regression guard for the
// "product released, valve keeps venting, but evidence was never durable" bug.
func TestReleaseDoesNotOpenGateWhenPersistenceFails(t *testing.T) {
	now := time.Now().UTC()
	coordinator, recorder, gate := buildCoordinator(now, true)

	err := coordinator.Release("campaign-1", 1, 1, now)
	if err == nil {
		t.Fatal("release should fail when persistence fails")
	}
	if recorder.persisted != 1 {
		t.Fatalf("expected one persistence attempt, got %d", recorder.persisted)
	}
	if coordinator.Released("campaign-1", 1) {
		t.Fatal("campaign must not be marked released when persistence failed")
	}
	if gate.isOpen("campaign-1") {
		t.Fatal("product gate must remain closed when persistence failed")
	}
}
