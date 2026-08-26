package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-138/internal/compressor"
	"github.com/wyw14/cry-138/internal/model"
	"github.com/wyw14/cry-138/internal/sensor"
)

func (r *Runtime) RunOperation(ctx context.Context, operation model.Operation) model.Result {
	if operation.ID == "" {
		operation.ID = uuid.NewString()
	}
	if operation.Requested.IsZero() {
		operation.Requested = time.Now().UTC()
	}
	result := model.Result{OperationID: operation.ID, Details: make(map[string]any)}
	switch operation.Kind {
	case "start":
		value, err := r.StartCampaign(operation.SkidID, operation.Requested)
		result.Accepted = err == nil
		result.Err = err
		result.State = string(value.Phase)
		result.Details["campaign_id"] = value.ID
	case "safety-stop":
		err := r.Campaigns.SafetyStop(operation.CampaignID, "operator safety stop", operation.Requested)
		r.Purity.Revoke(operation.CampaignID)
		r.CampaignIntegration.SetInterlocked(operation.CampaignID, true)
		result.Accepted = err == nil
		result.Err = err
		result.State = "stopped"
	case "compress":
		value, ok := r.CampaignState.Get(operation.CampaignID)
		var err error
		if !ok {
			err = errors.New("campaign not found")
		} else if quality, found := r.PurityState.Latest(operation.SkidID); !found {
			err = errors.New("quality source not found")
		} else if err = compressor.QualityEligible(quality, value.ID, value.StackGeneration, operation.Requested); err == nil {
			err = r.Campaigns.StartCompression(ctx, operation.CampaignID, float64(operation.Amount))
		}
		result.Accepted = err == nil
		result.Err = err
		result.State = "compressing"
	case "leak-sample":
		err := r.Sensors.Ingest(sensor.Sample{SensorID: operation.SkidID, PPM: float64(operation.Amount), Online: true, At: operation.Requested})
		result.Accepted = err == nil
		result.Err = err
		result.State = "observed"
	case "dryer-switch":
		if wet, ok := r.DryerState.Get(operation.SkidID); ok {
			r.DryerSequence.MarkWet(wet.ID, wet.DewPoint, wet.Pressure, operation.Requested)
		}
		err := r.Dryer.Switch(operation.SkidID, operation.Zone, operation.Requested)
		result.Accepted = err == nil
		result.Err = err
		result.State = "switched"
	case "advance":
		value, err := r.CampaignState.Transition(operation.CampaignID, model.CampaignPhase(operation.Zone), operation.Requested)
		result.Accepted = err == nil
		result.Err = err
		result.State = string(value.Phase)
	case "stack-replace":
		generation, err := r.Electrolyzers.ReplaceStack(operation.SkidID, operation.CampaignID, operation.Requested)
		result.Accepted = err == nil
		result.Err = err
		result.State = "stack-replaced"
		result.Details["generation"] = generation
	case "quality-read":
		value, ok := r.CampaignState.Get(operation.CampaignID)
		if !ok {
			result.Err = errors.New("campaign not found")
		} else {
			reading := r.PurityReader.Current(operation.SkidID, value.ID, value.StackGeneration, operation.Requested)
			if reading.Fresh {
				r.CampaignIntegration.RegisterQuality(value.ID, value.StackGeneration)
			}
			result.Err = r.InterlockIntegration.AllowStorage(value.ID, []model.QualityEvidence{reading}, operation.Requested)
			result.Details["reading"] = reading
		}
		result.Accepted = result.Err == nil
		result.State = "quality-evaluated"
	case "product-release":
		value, ok := r.CampaignState.Get(operation.CampaignID)
		if !ok {
			result.Err = errors.New("campaign not found")
		} else {
			result.Err = r.Purity.Release(value.ID, value.StackGeneration, value.CommandEpoch, operation.Requested)
		}
		result.Accepted = result.Err == nil
		result.State = "product-release-evaluated"
	case "reserve-compressor":
		owner, fencing := r.StorageState.Owner()
		if owner == "" {
			owner = "runtime"
			fencing = 1
			result.Err = r.StorageState.AssignOwner(owner, fencing)
		}
		if result.Err == nil {
			route, err := r.StorageRoutes.Prepare(operation.Zone, operation.CampaignID, owner, fencing, true, true)
			if err == nil {
				err = r.StorageRoutes.Publish(route)
			}
			if err == nil {
				_, err = r.CompressorIntegration.AcquireAndOpen(model.LeaseRequest{CampaignID: operation.CampaignID, SkidID: operation.SkidID, Amount: operation.Amount, Epoch: fencing}, operation.Zone)
			}
			result.Err = err
		}
		result.Accepted = result.Err == nil
		result.State = "capacity-evaluated"
	case "release-compressor":
		result.Err = r.CompressorIntegration.CloseAndRelease(operation.Zone, operation.CampaignID)
		result.Accepted = result.Err == nil
		result.State = "capacity-released"
	case "route-switch":
		owner, fencing := r.StorageState.Owner()
		route, err := r.StorageRoutes.Prepare(operation.Zone, operation.CampaignID, owner, fencing, true, true)
		if err == nil {
			err = r.CompressorRoutes.Switch(route, 1, fencing)
		}
		result.Accepted = err == nil
		result.Err = err
		result.State = "route-switch-evaluated"
	case "separator-shutdown":
		result.Err = r.Separator.Shutdown(operation.CampaignID, operation.Requested)
		result.Accepted = result.Err == nil
		result.State = "separator-shutdown-evaluated"
	case "vent-close":
		command := r.Vent.BeginClose(operation.CampaignID, operation.SkidID, int64(operation.Amount), operation.Requested)
		result.Accepted = true
		result.State = "vent-closing"
		result.Details["command"] = command
	case "vent-proof":
		command, _ := r.Vent.Current(operation.SkidID)
		proof := model.Proof{ID: uuid.NewString(), CommandID: command.ID, CampaignID: operation.CampaignID, Kind: "closed", Accepted: true, RecordedAt: operation.Requested}
		result.Err = r.Vent.AcceptClosed(operation.SkidID, proof)
		if result.Err == nil {
			result.Err = r.CampaignState.ResumeWithVentProof(operation.CampaignID, command, proof)
		}
		if result.Err == nil {
			result.Err = r.VentRecovery.ResumeAllowed(operation.SkidID, operation.CampaignID)
		}
		result.Accepted = result.Err == nil
		result.State = "vent-proof-evaluated"
	case "sensor-recover":
		result.Err = r.Sensors.Recoverable(operation.SkidID, operation.Requested)
		result.Accepted = result.Err == nil
		result.State = "sensor-recovery-evaluated"
	case "incident-open":
		incident, err := r.RecordIncident(operation.CampaignID, operation.Zone, operation.SkidID, "operator incident", operation.Requested)
		result.Accepted = err == nil
		result.Err = err
		result.State = "incident-opened"
		result.Details["incident"] = incident
	case "incident-close":
		result.Err = r.CloseIncident(operation.CampaignID, operation.Requested)
		result.Accepted = result.Err == nil
		result.State = "incident-closed"
	case "replay":
		events, err := r.Recovery.Replay()
		result.Accepted = err == nil
		result.Err = err
		result.State = "journal-replayed"
		result.Details["events"] = len(events)
	case "recover":
		snapshot, err := r.JournalRecovery.Rebuild(uuid.NewString())
		if err == nil {
			err = r.Recovery.Recover(snapshot, operation.CampaignID)
		}
		result.Accepted = err == nil
		result.Err = err
		result.State = "runtime-recovered"
	default:
		result.Err = errors.New("operation kind is not supported")
		result.State = "rejected"
	}
	if result.Err != nil {
		result.Details["error"] = result.Err.Error()
	}
	r.mu.Lock()
	r.operations = append(r.operations, result)
	r.mu.Unlock()
	return result
}

func (r *Runtime) RecordIncident(campaignID, severity, code, message string, now time.Time) (model.Incident, error) {
	if campaignID == "" || code == "" || message == "" {
		return model.Incident{}, errors.New("incident campaign, code and message are required")
	}
	incident := model.Incident{
		ID: uuid.NewString(), CampaignID: campaignID, Severity: severity,
		Code: code, Message: message, Active: true, OpenedAt: now,
	}
	_, err := r.Recorder.Persist("incident-opened", campaignID, 0, 0, map[string]any{
		"severity": severity, "code": code, "message": message,
	})
	if err != nil {
		return model.Incident{}, fmt.Errorf("persist incident: %w", err)
	}
	r.mu.Lock()
	r.incidents[incident.ID] = incident
	r.mu.Unlock()
	return incident, nil
}

func (r *Runtime) CloseIncident(id string, now time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	incident, ok := r.incidents[id]
	if !ok {
		return errors.New("incident not found")
	}
	incident.Active = false
	incident.ClosedAt = now
	r.incidents[id] = incident
	return nil
}
