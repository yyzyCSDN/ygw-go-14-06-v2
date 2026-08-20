package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"

	"example.com/exportstream/internal/model"
)

type Event struct {
	Sequence   uint64           `json:"sequence"`
	Kind       string           `json:"kind"`
	SnapshotID model.SnapshotID `json:"snapshot_id"`
	Previous   string           `json:"previous"`
	Hash       string           `json:"hash"`
}
type Ledger struct {
	mu     sync.Mutex
	events []Event
}

func New() *Ledger { return &Ledger{} }
func (l *Ledger) Append(kind string, id model.SnapshotID) Event {
	l.mu.Lock()
	defer l.mu.Unlock()
	previous := ""
	if len(l.events) > 0 {
		previous = l.events[len(l.events)-1].Hash
	}
	sequence := uint64(len(l.events) + 1)
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d|%s|%s|%s", sequence, kind, id, previous)))
	event := Event{Sequence: sequence, Kind: kind, SnapshotID: id, Previous: previous, Hash: hex.EncodeToString(sum[:])}
	l.events = append(l.events, event)
	return event
}
func (l *Ledger) Verify() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	previous := ""
	for index, event := range l.events {
		if event.Sequence != uint64(index+1) || event.Previous != previous {
			return model.ErrSequenceGap
		}
		sum := sha256.Sum256([]byte(fmt.Sprintf("%d|%s|%s|%s", event.Sequence, event.Kind, event.SnapshotID, event.Previous)))
		if hex.EncodeToString(sum[:]) != event.Hash {
			return fmt.Errorf("audit hash mismatch")
		}
		previous = event.Hash
	}
	return nil
}
func (l *Ledger) Events() []Event {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]Event(nil), l.events...)
}
