package exportstream

import (
	"context"
	"fmt"
	"sync"
)

type MemoryCheckpoint struct {
	mu        sync.RWMutex
	progress  map[string]Progress
	committed map[string]bool
}

func NewMemoryCheckpoint() *MemoryCheckpoint {
	return &MemoryCheckpoint{progress: make(map[string]Progress), committed: make(map[string]bool)}
}
func (checkpoint *MemoryCheckpoint) Load(batchID string) Progress {
	checkpoint.mu.RLock()
	defer checkpoint.mu.RUnlock()
	return checkpoint.progress[batchID]
}

func (checkpoint *MemoryCheckpoint) SaveProgress(batchID string, progress Progress) error {
	if batchID == "" {
		return fmt.Errorf("%w: invalid checkpoint", ErrInvalidPlan)
	}
	if progress.Offset < 0 {
		progress.Offset = 0
	}
	if progress.Sequence < 0 {
		progress.Sequence = 0
	}
	checkpoint.mu.Lock()
	checkpoint.progress[batchID] = progress
	checkpoint.mu.Unlock()
	return nil
}

func (checkpoint *MemoryCheckpoint) Commit(ctx context.Context, batchID string) error {
	_ = ctx
	if batchID == "" {
		return fmt.Errorf("%w: missing batch id", ErrInvalidPlan)
	}
	checkpoint.mu.Lock()
	checkpoint.committed[batchID] = true
	checkpoint.mu.Unlock()
	return nil
}
func (checkpoint *MemoryCheckpoint) Committed(batchID string) bool {
	checkpoint.mu.RLock()
	defer checkpoint.mu.RUnlock()
	return checkpoint.committed[batchID]
}
