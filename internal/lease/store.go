package lease

import (
	"sync"
	"time"

	"example.com/exportstream/internal/model"
)

type Store struct {
	mu     sync.Mutex
	clock  model.Clock
	leases map[model.LeaseID]model.Lease
	epochs map[string]uint64
}

func NewStore(clock model.Clock) *Store {
	if clock == nil {
		clock = model.RealClock{}
	}
	return &Store{clock: clock, leases: map[model.LeaseID]model.Lease{}, epochs: map[string]uint64{}}
}

func (s *Store) Acquire(id model.LeaseID, owner string, ttl time.Duration) (model.Lease, error) {
	if id == "" || owner == "" || ttl <= 0 {
		return model.Lease{}, model.ErrLeaseConflict
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if current, ok := s.leases[id]; ok && !current.Released && current.ExpiresAt.After(s.clock.Now()) {
		return model.Lease{}, model.ErrLeaseConflict
	}
	s.epochs[string(id)]++
	lease := model.Lease{ID: id, Owner: owner, Epoch: s.epochs[string(id)], ExpiresAt: s.clock.Now().Add(ttl)}
	s.leases[id] = lease
	return lease, nil
}

func (s *Store) Check(id model.LeaseID, owner string, epoch uint64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.leases[id]
	if !ok || current.Released {
		return model.ErrNotFound
	}
	if current.ExpiresAt.Before(s.clock.Now()) {
		return model.ErrLeaseExpired
	}
	// The epoch is the fencing token: reject callers holding a stale
	// generation so an expired worker cannot inspect a lease it no longer
	// owns, even when the owner name has been reused by a newer worker.
	if current.Owner != owner || current.Epoch != epoch {
		return model.ErrLeaseConflict
	}
	return nil
}

func (s *Store) Release(id model.LeaseID, owner string, epoch uint64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.leases[id]
	if !ok {
		return model.ErrNotFound
	}
	// The epoch is the fencing token: only the holder of the current
	// generation may release the lease, so a stale worker cannot drop one
	// it no longer owns even when the owner name is reused.
	if current.Owner != owner || current.Epoch != epoch {
		return model.ErrLeaseConflict
	}
	current.Released = true
	s.leases[id] = current
	return nil
}

func (s *Store) Active(now time.Time) []model.Lease {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]model.Lease, 0)
	for _, current := range s.leases {
		if !current.Released && current.ExpiresAt.After(now) {
			result = append(result, current)
		}
	}
	return result
}
