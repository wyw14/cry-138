package purity

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/cry-138/internal/model"
)

type EvidenceRecorder interface {
	Persist(kind, campaignID string, generation, epoch int64, payload map[string]any) (model.Event, error)
}

type ProductGate interface {
	SetProductAllowed(campaignID string, allowed bool)
}

type Coordinator struct {
	mu       sync.Mutex
	state    *State
	window   *Window
	recorder EvidenceRecorder
	gate     ProductGate
	released map[string]int64
}

func NewCoordinator(state *State, window *Window, recorder EvidenceRecorder, gate ProductGate) *Coordinator {
	return &Coordinator{
		state:    state,
		window:   window,
		recorder: recorder,
		gate:     gate,
		released: make(map[string]int64),
	}
}

func (c *Coordinator) Observe(value model.QualityEvidence) error {
	if err := c.state.Record(value); err != nil {
		return err
	}
	if !c.window.Add(value) {
		return errors.New("quality evidence does not belong to the active window")
	}
	return nil
}

func (c *Coordinator) Release(campaignID string, generation, epoch int64, now time.Time) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	windowCampaign, windowGeneration := c.window.Identity()
	if windowCampaign != campaignID || windowGeneration != generation {
		return errors.New("quality window identity is stale")
	}
	if !c.window.Qualified(now, 2, 99.99, -40) {
		return errors.New("quality evidence is not sufficient")
	}
	// Persist the purity trace before opening the product gate. The analysis
	// evidence must be durably recorded before any release or recovery, so a
	// chromatogram validation failure can never leave the valve open or mark a
	// campaign released without a corresponding journal entry to replay later.
	_, err := c.recorder.Persist("purity-trace", campaignID, generation, epoch, map[string]any{
		"sources":   len(c.window.Independent(now)),
		"qualified": true,
	})
	if err != nil {
		return fmt.Errorf("persist purity trace: %w", err)
	}
	c.released[campaignID] = generation
	c.gate.SetProductAllowed(campaignID, true)
	return nil
}

func (c *Coordinator) Revoke(campaignID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.released, campaignID)
	c.gate.SetProductAllowed(campaignID, false)
}

func (c *Coordinator) Released(campaignID string, generation int64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.released[campaignID] == generation
}
