package service

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-138/internal/campaign"
	"github.com/wyw14/cry-138/internal/compressor"
	"github.com/wyw14/cry-138/internal/dryer"
	"github.com/wyw14/cry-138/internal/electrolyzer"
	"github.com/wyw14/cry-138/internal/interlock"
	"github.com/wyw14/cry-138/internal/journal"
	"github.com/wyw14/cry-138/internal/model"
	"github.com/wyw14/cry-138/internal/purity"
	"github.com/wyw14/cry-138/internal/sensor"
	"github.com/wyw14/cry-138/internal/separator"
	"github.com/wyw14/cry-138/internal/storage"
	"github.com/wyw14/cry-138/internal/vent"
)

type Runtime struct {
	mu                    sync.RWMutex
	startedAt             time.Time
	journalStore          *journal.Store
	journalState          *journal.State
	Recorder              *journal.Recorder
	JournalRecovery       *journal.Recovery
	CampaignState         *campaign.State
	Campaigns             *campaign.Coordinator
	CampaignIntegration   *campaign.Integration
	CampaignRecovery      *campaign.Recovery
	ElectrolyzerState     *electrolyzer.State
	Electrolyzers         *electrolyzer.Coordinator
	SeparatorState        *separator.State
	SeparatorDrain        *separator.Controller
	Separator             *separator.Coordinator
	PurityState           *purity.State
	PurityWindow          *purity.Window
	Purity                *purity.Coordinator
	DryerState            *dryer.State
	DryerSequence         *dryer.Sequence
	Dryer                 *dryer.Coordinator
	CompressorState       *compressor.State
	CompressorLeases      *compressor.LeaseManager
	CompressorIntegration *compressor.Integration
	CompressorRoutes      *compressor.RouteCoordinator
	CompressorRecovery    *compressor.Recovery
	StorageState          *storage.State
	StorageRoutes         *storage.Controller
	StorageIntegration    *storage.Integration
	StorageRecovery       *storage.Recovery
	Vent                  *vent.Coordinator
	VentIntegration       *vent.Integration
	VentRecovery          *vent.Recovery
	SensorState           *sensor.State
	SensorDetector        *sensor.Detector
	Sensors               *sensor.Coordinator
	InterlockArbiter      *interlock.Arbiter
	Interlocks            *interlock.Coordinator
	InterlockIntegration  *interlock.Integration
	InterlockRecovery     *interlock.Recovery
	PurityReader          *purity.Reader
	Recovery              *RecoveryCoordinator
	operations            []model.Result
	incidents             map[string]model.Incident
}

type stateAnalyzer struct {
	state *purity.State
}

func (a stateAnalyzer) Read(campaignID string, generation int64) (model.QualityEvidence, error) {
	for _, value := range a.state.Values() {
		if value.CampaignID == campaignID && value.StackGeneration == generation {
			return value, nil
		}
	}
	return model.QualityEvidence{}, errors.New("quality analyzer has no current sample")
}

func NewRuntime(dataDir string) (*Runtime, error) {
	store, err := journal.NewStore(dataDir)
	if err != nil {
		return nil, err
	}
	journalState := journal.NewState()
	recorder := journal.NewRecorder(store, journalState)
	recorder.FailNext("startup-self-check", errors.New("startup persistence self-check"))
	if _, checkErr := recorder.Persist("startup-self-check", "", 0, 0, nil); checkErr == nil {
		return nil, errors.New("journal failure policy did not reject the startup self-check")
	}
	campaignState := campaign.NewState()
	compressorState := compressor.NewState()
	campaigns := campaign.NewCoordinator(campaignState, compressorState)
	campaignIntegration := campaign.NewIntegration(campaignState)
	storageState := storage.NewState("zone-a", "zone-b", "zone-c")
	storageRoutes := storage.NewController(storageState)
	storageIntegration := storage.NewIntegration(storageState)
	purityState := purity.NewState()
	purityWindow := purity.NewWindow(30 * time.Second)
	purityControl := purity.NewCoordinator(purityState, purityWindow, recorder, storageState)
	electrolyzerState := electrolyzer.NewState("skid-1", "skid-2")
	electrolyzers := electrolyzer.NewCoordinator(electrolyzerState, purityState, campaignIntegration)
	leaseManager := compressor.NewLeaseManager(100)
	compressorIntegration := compressor.NewIntegration(leaseManager, storageIntegration, storageRoutes)
	compressorRoutes := compressor.NewRouteCoordinator(recorder, storageRoutes)
	compressorRecovery := compressor.NewRecovery(compressorState, leaseManager)
	dryerState := dryer.NewState("bed-a", "bed-b")
	dryerSequence := dryer.NewSequence(dryerState, 0.5)
	dryerControl := dryer.NewCoordinator(dryerSequence)
	ventControl := vent.NewCoordinator()
	ventIntegration := vent.NewIntegration()
	separatorState := separator.NewState()
	drain := separator.NewController(separatorState, func() error { return nil }, func() error { return nil })
	separatorControl := separator.NewCoordinator(drain, func() error { return nil }, ventIntegration)
	arbiter := interlock.NewArbiter(2, 30*time.Second)
	interlocks := interlock.NewCoordinator(arbiter)
	interlockIntegration := interlock.NewIntegration(interlocks)
	sensorState := sensor.NewState()
	detector := sensor.NewDetector(sensorState, 100, 10*time.Second)
	sensors := sensor.NewCoordinator(detector, interlocks, 60*time.Second)
	runtime := &Runtime{
		startedAt: time.Now().UTC(), journalStore: store, journalState: journalState,
		Recorder: recorder, JournalRecovery: journal.NewRecovery(store, journalState),
		CampaignState: campaignState, Campaigns: campaigns, CampaignIntegration: campaignIntegration,
		CampaignRecovery: campaign.NewRecovery(campaignState), ElectrolyzerState: electrolyzerState,
		Electrolyzers: electrolyzers, SeparatorState: separatorState, SeparatorDrain: drain, Separator: separatorControl,
		PurityState: purityState, PurityWindow: purityWindow, Purity: purityControl,
		DryerState: dryerState, DryerSequence: dryerSequence, Dryer: dryerControl, CompressorState: compressorState,
		CompressorLeases: leaseManager, CompressorIntegration: compressorIntegration,
		CompressorRoutes: compressorRoutes, CompressorRecovery: compressorRecovery,
		StorageState: storageState, StorageRoutes: storageRoutes, StorageIntegration: storageIntegration,
		StorageRecovery: storage.NewRecovery(storageState, storageRoutes), Vent: ventControl,
		VentIntegration: ventIntegration, VentRecovery: vent.NewRecovery(ventControl),
		SensorState: sensorState, SensorDetector: detector, Sensors: sensors, InterlockArbiter: arbiter, Interlocks: interlocks,
		InterlockIntegration: interlockIntegration, InterlockRecovery: interlock.NewRecovery(interlocks),
		operations: make([]model.Result, 0, 64), incidents: make(map[string]model.Incident),
	}
	runtime.PurityReader = purity.NewReader(purityState, stateAnalyzer{state: purityState})
	runtime.Recovery = NewRecoveryCoordinator(runtime)
	snapshot, err := store.LoadSnapshot()
	if err != nil {
		return nil, err
	}
	if _, replayErr := runtime.Recovery.Replay(); replayErr != nil {
		return nil, replayErr
	}
	if snapshot.Revision != "" {
		if restoreErr := runtime.CampaignRecovery.Restore(snapshot); restoreErr != nil {
			return nil, restoreErr
		}
		if restoreErr := runtime.StorageRecovery.Restore(snapshot); restoreErr != nil {
			return nil, restoreErr
		}
		owner, fencing := runtime.StorageState.Owner()
		for _, value := range runtime.CampaignRecovery.Recoverable() {
			if value.Phase == model.PhaseCompressing || value.Phase == model.PhaseHolding {
				if resumeErr := runtime.CompressorRecovery.Resume(value, owner, fencing); resumeErr != nil {
					return nil, resumeErr
				}
			}
		}
	}
	return runtime, nil
}

func (r *Runtime) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, value := range r.CampaignState.All() {
		if value.Phase != model.PhaseStopped {
			r.Campaigns.SafetyStop(value.ID, "service shutdown", time.Now().UTC())
		}
	}
	snapshot := r.Recovery.Snapshot(uuid.NewString())
	return r.journalStore.SaveSnapshot(snapshot)
}

func (r *Runtime) StartCampaign(skidID string, now time.Time) (model.Campaign, error) {
	if skidID == "" {
		return model.Campaign{}, errors.New("skid is required")
	}
	value := model.Campaign{
		ID: uuid.NewString(), SkidID: skidID, StackGeneration: r.Electrolyzers.Generation(skidID),
		Phase: model.PhasePreparing, CommandEpoch: 1, StartedAt: now, UpdatedAt: now,
	}
	if err := r.Campaigns.Start(value); err != nil {
		return model.Campaign{}, err
	}
	r.PurityWindow.Reset(value.ID, value.StackGeneration)
	if err := r.ElectrolyzerState.Bind(skidID, value.ID, 2, now); err != nil {
		return model.Campaign{}, err
	}
	_, err := r.Recorder.Persist("campaign-started", value.ID, value.StackGeneration, value.CommandEpoch, map[string]any{"skid": skidID})
	if err != nil {
		return model.Campaign{}, fmt.Errorf("persist campaign start: %w", err)
	}
	return value, nil
}

func (r *Runtime) StartedAt() time.Time {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.startedAt
}
