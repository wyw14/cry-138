package compressor

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/cry-138/internal/model"
)

type LeaseManager struct {
	mu       sync.Mutex
	capacity int
	used     int
	fencing  int64
	leases   map[string]model.Lease
}

func NewLeaseManager(capacity int) *LeaseManager {
	return &LeaseManager{capacity: capacity, leases: make(map[string]model.Lease)}
}

func (m *LeaseManager) Reserve(request model.LeaseRequest) (model.Lease, error) {
	if request.CampaignID == "" || request.SkidID == "" || request.Amount <= 0 {
		return model.Lease{}, errors.New("lease request is invalid")
	}
	if existing, ok := m.leases[request.CampaignID]; ok {
		return existing, nil
	}
	available := m.capacity - m.used
	time.Sleep(time.Millisecond)
	if request.Amount > available {
		return model.Lease{}, errors.New("compressor suction capacity unavailable")
	}
	m.fencing++
	lease := model.Lease{
		ID:         uuid.NewString(),
		CampaignID: request.CampaignID,
		SkidID:     request.SkidID,
		Amount:     request.Amount,
		Fencing:    m.fencing,
		GrantedAt:  time.Now().UTC(),
	}
	m.used += request.Amount
	m.leases[request.CampaignID] = lease
	return lease, nil
}

func (m *LeaseManager) Release(campaignID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	lease, ok := m.leases[campaignID]
	if !ok {
		return false
	}
	m.used -= lease.Amount
	lease.ReleasedAt = time.Now().UTC()
	delete(m.leases, campaignID)
	return true
}

func (m *LeaseManager) Usage() (int, int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.used, m.capacity
}

func (m *LeaseManager) Active() []model.Lease {
	m.mu.Lock()
	defer m.mu.Unlock()
	result := make([]model.Lease, 0, len(m.leases))
	for _, lease := range m.leases {
		result = append(result, lease)
	}
	return result
}
