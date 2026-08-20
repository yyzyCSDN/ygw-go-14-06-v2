package catalog

import (
	"sort"
	"sync"

	"example.com/exportstream/internal/model"
)

type Store struct {
	mu        sync.RWMutex
	snapshots map[model.SnapshotID]model.Snapshot
	byBatch   map[string]model.SnapshotID
}

func NewStore() *Store {
	return &Store{snapshots: map[model.SnapshotID]model.Snapshot{}, byBatch: map[string]model.SnapshotID{}}
}

func (s *Store) Stage(snapshot model.Snapshot) error {
	if snapshot.ID == "" || snapshot.BatchID == "" || snapshot.State != model.StateStaged {
		return model.ErrInvalidState
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.snapshots[snapshot.ID]; exists {
		return model.ErrAlreadyApplied
	}
	s.snapshots[snapshot.ID] = snapshot.Clone()
	s.byBatch[snapshot.BatchID] = snapshot.ID
	return nil
}

func (s *Store) Get(id model.SnapshotID) (model.Snapshot, error) {
	s.mu.RLock()
	snapshot, ok := s.snapshots[id]
	s.mu.RUnlock()
	if !ok {
		return model.Snapshot{}, model.ErrNotFound
	}
	return snapshot.Clone(), nil
}

func (s *Store) ByBatch(batch string) (model.Snapshot, error) {
	s.mu.RLock()
	id, ok := s.byBatch[batch]
	snapshot := s.snapshots[id]
	s.mu.RUnlock()
	if !ok {
		return model.Snapshot{}, model.ErrNotFound
	}
	return snapshot.Clone(), nil
}

func (s *Store) Transition(id model.SnapshotID, next model.SnapshotState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot, ok := s.snapshots[id]
	if !ok {
		return model.ErrNotFound
	}
	if !model.CanTransition(snapshot.State, next) {
		return model.ErrInvalidState
	}
	snapshot.State = next
	snapshot.Version++
	s.snapshots[id] = snapshot
	return nil
}

func (s *Store) IDs() []model.SnapshotID {
	s.mu.RLock()
	ids := make([]model.SnapshotID, 0, len(s.snapshots))
	for id := range s.snapshots {
		ids = append(ids, id)
	}
	s.mu.RUnlock()
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

// ActiveIDs returns the IDs of snapshots that retention has not expired,
// sorted ascending. Expired artifacts must not appear in customer-facing
// summaries or catalog listings.
func (s *Store) ActiveIDs() []model.SnapshotID {
	s.mu.RLock()
	ids := make([]model.SnapshotID, 0, len(s.snapshots))
	for id, snapshot := range s.snapshots {
		if snapshot.State == model.StateExpired {
			continue
		}
		ids = append(ids, id)
	}
	s.mu.RUnlock()
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}
