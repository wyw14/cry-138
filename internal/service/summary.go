package service

import (
	"sort"
	"time"

	"github.com/wyw14/cry-138/internal/model"
)

func (r *Runtime) Health(now time.Time) map[string]any {
	used, capacity := r.CompressorLeases.Usage()
	return map[string]any{
		"status":              "ok",
		"time":                now.UTC(),
		"started_at":          r.StartedAt(),
		"journal_sequence":    r.Recorder.Sequence(),
		"compressor_used":     used,
		"compressor_capacity": capacity,
		"journal_directory":   r.journalStore.Directory(),
		"active_workers":      r.Campaigns.ActiveWorkers(),
	}
}

func (r *Runtime) Operations() []model.Result {
	r.mu.RLock()
	defer r.mu.RUnlock()
	values := make([]model.Result, len(r.operations))
	copy(values, r.operations)
	return values
}

func (r *Runtime) Equipment() map[string]any {
	compressorCampaign, speed, target, running, updates := r.CompressorState.Snapshot()
	return map[string]any{
		"electrolyzers":        r.ElectrolyzerState.All(),
		"electrolyzer_healthy": r.Electrolyzers.HealthyCount(),
		"separator":            r.Separator.Status(),
		"separator_failure":    r.SeparatorDrain.LastFailure(),
		"dryer":                r.Dryer.Status(),
		"compressor":           map[string]any{"campaign": compressorCampaign, "speed": speed, "target": target, "running": running, "updates": updates},
		"storage_routes":       r.StorageState.Routes(),
		"vent_shutdowns":       r.VentIntegration.All(),
		"active_leases":        r.CompressorRecovery.ActiveLeases(),
	}
}

func (r *Runtime) InterlockStatus() map[string]any {
	values := r.PurityState.Values()
	release := make(map[string]any)
	for _, value := range r.CampaignState.All() {
		release[value.ID] = map[string]any{
			"quality_released":         r.Purity.Released(value.ID, value.StackGeneration),
			"campaign_release_error":   errorString(r.CampaignIntegration.CanRelease(value.ID)),
			"compressor_started":       r.CompressorRecovery.Started(value.ID),
			"compressor_started_early": r.CompressorRecovery.StartedBeforeOwnership(value.ID),
			"storage_block":            r.StorageIntegration.BlockReason(value.ID),
			"shutdown_failure":         errorString(r.InterlockIntegration.ShutdownFailure(value.ID)),
		}
	}
	return map[string]any{
		"active_leak_sensors":         r.Sensors.ActiveSensors(),
		"campaign_integration":        r.CampaignIntegration.Snapshot(),
		"quality_independent_sources": r.InterlockArbiter.IndependentCount(values, time.Now().UTC()),
		"sensor_maximum_gap":          r.SensorDetector.MaximumGap().String(),
		"recovery_ready":              r.InterlockRecovery.Ready(r.Sensors.ActiveSensors(), time.Now().UTC()),
		"recoverable_campaigns":       r.CampaignRecovery.Recoverable(),
		"campaign_release":            release,
	}
}

func errorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func (r *Runtime) Incidents() []model.Incident {
	r.mu.RLock()
	defer r.mu.RUnlock()
	values := make([]model.Incident, 0, len(r.incidents))
	for _, value := range r.incidents {
		values = append(values, value)
	}
	sort.Slice(values, func(i, j int) bool { return values[i].OpenedAt.Before(values[j].OpenedAt) })
	return values
}

func (r *Runtime) RecentEvents(limit int) []model.Event {
	return r.Recorder.Recent(limit)
}
