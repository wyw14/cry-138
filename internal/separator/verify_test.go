package separator_test

import (
	"errors"
	"testing"
	"time"

	"github.com/wyw14/cry-138/internal/separator"
	"github.com/wyw14/cry-138/internal/vent"
)

func TestShutdownPreservesSeparatorDrainFailure(t *testing.T) {
	state := separator.NewState()
	actuatorFailure := errors.New("drain valve timeout")
	drain := separator.NewController(state, func() error { return actuatorFailure }, func() error { return nil })
	publisher := vent.NewIntegration()
	control := separator.NewCoordinator(drain, func() error { return nil }, publisher)
	if err := control.Shutdown("campaign-1", time.Now().UTC()); err == nil {
		t.Fatal("shutdown hid the separator drain failure")
	}
	status := publisher.Status("campaign-1")
	if status.Safe || status.Failure == "" {
		t.Fatalf("shutdown status lost the drain failure: %#v", status)
	}
}
