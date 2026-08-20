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
	if err := model.RequireTransition(snapshot.State, next); err != nil {
		return err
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

func (s *Store) IsExpired(id model.SnapshotID) bool {
	snapshot, err := s.Get(id)
	return err == nil && snapshot.State == model.StateExpired
}

// ActiveIDs returns snapshots that are still visible to callers. Expired
// snapshots must disappear from reports and HTTP listings instead of being
// counted as active artifacts.
func (s *Store) ActiveIDs() []model.SnapshotID {
	ids := s.IDs()
	active := make([]model.SnapshotID, 0, len(ids))
	for _, id := range ids {
		if !s.IsExpired(id) {
			active = append(active, id)
		}
	}
	return active
}
