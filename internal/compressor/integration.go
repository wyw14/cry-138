package compressor

import (
	"errors"
	"time"

	"github.com/wyw14/cry-138/internal/model"
	"github.com/wyw14/cry-138/internal/purity"
)

type LeaseSink interface {
	CommitLease(lease model.Lease) error
	RevokeLease(campaignID, reason string)
	CanReceive(campaignID string, fencing int64) bool
}

type RouteOpener interface {
	Open(zone, campaignID string, fencing int64) error
	Close(zone string) error
}

type Integration struct {
	leases *LeaseManager
	sink   LeaseSink
	routes RouteOpener
}

func NewIntegration(leases *LeaseManager, sink LeaseSink, routes RouteOpener) *Integration {
	return &Integration{leases: leases, sink: sink, routes: routes}
}

func (i *Integration) AcquireAndOpen(request model.LeaseRequest, zone string) (model.Lease, error) {
	lease, err := i.leases.Reserve(request)
	if err != nil {
		return model.Lease{}, err
	}
	if err := i.sink.CommitLease(lease); err != nil {
		i.leases.Release(request.CampaignID)
		return model.Lease{}, err
	}
	if !i.sink.CanReceive(request.CampaignID, lease.Fencing) {
		i.sink.RevokeLease(request.CampaignID, "storage route is not permitted")
		i.leases.Release(request.CampaignID)
		return model.Lease{}, errors.New("storage route is not permitted")
	}
	if err := i.routes.Open(zone, request.CampaignID, lease.Fencing); err != nil {
		i.sink.RevokeLease(request.CampaignID, err.Error())
		i.leases.Release(request.CampaignID)
		return model.Lease{}, err
	}
	return lease, nil
}

func (i *Integration) CloseAndRelease(zone, campaignID string) error {
	if err := i.routes.Close(zone); err != nil {
		return err
	}
	i.sink.RevokeLease(campaignID, "released")
	i.leases.Release(campaignID)
	return nil
}

func QualityEligible(value model.QualityEvidence, campaignID string, generation int64, now time.Time) error {
	return purity.AcceptForCompression(value, value.CampaignID, value.StackGeneration, value.RecordedAt, 30*time.Second)
}
