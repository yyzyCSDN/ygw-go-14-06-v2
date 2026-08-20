package journal

import (
	"sort"
	"sync"

	"example.com/exportstream/internal/model"
)

type Log struct {
	mu      sync.RWMutex
	next    uint64
	entries []model.Operation
	applied map[model.OperationID]uint64
}

func New() *Log { return &Log{applied: map[model.OperationID]uint64{}} }

func (l *Log) Append(operation model.Operation) (model.Operation, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if operation.ID == "" {
		return model.Operation{}, model.ErrInvalidState
	}
	if sequence, ok := l.applied[operation.ID]; ok {
		operation.Sequence = sequence
		return operation.Clone(), model.ErrAlreadyApplied
	}
	l.next++
	operation.Sequence = l.next
	if operation.Payload == nil {
		operation.Payload = map[string]string{}
	}
	l.entries = append(l.entries, operation.Clone())
	l.applied[operation.ID] = operation.Sequence
	return operation.Clone(), nil
}

func (l *Log) Entries() []model.Operation {
	l.mu.RLock()
	defer l.mu.RUnlock()
	result := make([]model.Operation, len(l.entries))
	for i, e := range l.entries {
		result[i] = e.Clone()
	}
	return result
}

func (l *Log) Replay() ([]model.Operation, error) {
	entries := l.Entries()
	sort.Slice(entries, func(i, j int) bool { return entries[i].Sequence < entries[j].Sequence })
	for i, e := range entries {
		if e.Sequence != uint64(i+1) {
			return nil, model.ErrSequenceGap
		}
	}
	return entries, nil
}
