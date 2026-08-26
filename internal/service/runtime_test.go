package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-138/internal/model"
	"github.com/wyw14/cry-138/internal/service"
)

func TestRuntimeStartsCampaignAndPersistsEvent(t *testing.T) {
	runtime, err := service.NewRuntime(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	value, err := runtime.StartCampaign("skid-1", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if value.ID == "" || value.Phase != model.PhasePreparing {
		t.Fatalf("unexpected campaign: %#v", value)
	}
	if events := runtime.RecentEvents(10); len(events) != 1 || events[0].CampaignID != value.ID {
		t.Fatalf("unexpected events: %#v", events)
	}
}

func TestRuntimeRejectsUnknownOperation(t *testing.T) {
	runtime, err := service.NewRuntime(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	result := runtime.RunOperation(context.Background(), model.Operation{Kind: "unknown"})
	if result.Accepted || result.Err == nil {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestRuntimeReplaysJournalAndSnapshotOnRestart(t *testing.T) {
	directory := t.TempDir()
	first, err := service.NewRuntime(directory)
	if err != nil {
		t.Fatal(err)
	}
	created, err := first.StartCampaign("skid-1", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := service.NewRuntime(directory)
	if err != nil {
		t.Fatal(err)
	}
	restored, ok := second.CampaignState.Get(created.ID)
	if !ok || restored.Phase != model.PhaseStopped {
		t.Fatalf("campaign was not restored: %#v", restored)
	}
	if _, err := second.StartCampaign("skid-2", time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if second.Recorder.Sequence() != 2 {
		t.Fatalf("journal sequence did not continue after restart: %d", second.Recorder.Sequence())
	}
}
