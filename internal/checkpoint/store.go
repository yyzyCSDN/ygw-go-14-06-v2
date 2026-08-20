package checkpoint

import (
	"sync"
	"time"

	"example.com/exportstream/internal/model"
)

type Record struct {
	SnapshotID model.SnapshotID
	Stage      string
	Version    int
	Cursor     int
	UpdatedAt  time.Time
}
type Store struct {
	mu      sync.RWMutex
	records map[model.SnapshotID]Record
}

func New() *Store { return &Store{records: map[model.SnapshotID]Record{}} }
func (s *Store) Save(record Record) error {
	if record.SnapshotID == "" || record.Stage == "" || record.Version < 0 || record.Cursor < 0 {
		return model.ErrInvalidState
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.records[record.SnapshotID]
	if ok && record.Version < current.Version {
		return model.ErrSequenceGap
	}
	s.records[record.SnapshotID] = record
	return nil
}
func (s *Store) Load(id model.SnapshotID) (Record, error) {
	s.mu.RLock()
	record, ok := s.records[id]
	s.mu.RUnlock()
	if !ok {
		return Record{}, model.ErrNotFound
	}
	return record, nil
}
func (s *Store) Advance(id model.SnapshotID, stage string, cursor int, now time.Time) (Record, error) {
	current, err := s.Load(id)
	if err != nil {
		current = Record{SnapshotID: id}
	}
	next := Record{SnapshotID: id, Stage: stage, Version: current.Version + 1, Cursor: cursor, UpdatedAt: now}
	return next, s.Save(next)
}
func (s *Store) IDs() []model.SnapshotID {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := make([]model.SnapshotID, 0, len(s.records))
	for id := range s.records {
		ids = append(ids, id)
	}
	return ids
}
