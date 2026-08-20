package receipt

import (
	"sync"
	"time"

	"example.com/exportstream/internal/model"
)

type Receipt struct {
	ID         string
	SnapshotID model.SnapshotID
	Kind       string
	Digest     string
	Accepted   bool
	At         time.Time
	Attributes map[string]string
}
type Store struct {
	mu       sync.RWMutex
	receipts map[string]Receipt
}

func New() *Store { return &Store{receipts: map[string]Receipt{}} }
func (s *Store) Put(receipt Receipt) error {
	if receipt.ID == "" || receipt.SnapshotID == "" || receipt.Kind == "" {
		return model.ErrInvalidState
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.receipts[receipt.ID]; ok {
		return model.ErrAlreadyApplied
	}
	receipt.Attributes = clone(receipt.Attributes)
	s.receipts[receipt.ID] = receipt
	return nil
}
func (s *Store) Get(id string) (Receipt, error) {
	s.mu.RLock()
	receipt, ok := s.receipts[id]
	s.mu.RUnlock()
	if !ok {
		return Receipt{}, model.ErrNotFound
	}
	receipt.Attributes = clone(receipt.Attributes)
	return receipt, nil
}
func (s *Store) ForSnapshot(id model.SnapshotID) []Receipt {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Receipt, 0)
	for _, receipt := range s.receipts {
		if receipt.SnapshotID == id {
			receipt.Attributes = clone(receipt.Attributes)
			result = append(result, receipt)
		}
	}
	return result
}
func clone(values map[string]string) map[string]string {
	result := map[string]string{}
	for k, v := range values {
		result[k] = v
	}
	return result
}
