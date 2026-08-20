package model

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound       = errors.New("model object not found")
	ErrInvalidState   = errors.New("invalid model state")
	ErrLeaseConflict  = errors.New("lease ownership conflict")
	ErrLeaseExpired   = errors.New("lease expired")
	ErrSequenceGap    = errors.New("journal sequence gap")
	ErrAlreadyApplied = errors.New("operation already applied")
)

// snapshotTransitions is the authoritative set of state changes a snapshot may
// make. The lifecycle is strictly staged -> published -> verified; retention
// may retain or expire artifacts once they have reached a valid point, and
// expiry is terminal. Any change not listed here is illegal: a snapshot that is
// still staged must never be marked verified, and states may never move
// backwards.
var snapshotTransitions = map[SnapshotState]map[SnapshotState]bool{
	StateStaged: {
		StatePublished: true,
		StateExpired:   true,
	},
	StatePublished: {
		StateVerified: true,
		StateRetained: true,
		StateExpired:  true,
	},
	StateVerified: {
		StateRetained: true,
		StateExpired:  true,
	},
	StateRetained: {
		StateExpired: true,
	},
	StateExpired: {},
}

func CanTransition(from, to SnapshotState) bool {
	return snapshotTransitions[from][to]
}

// RequireTransition rejects any state change that is not in the transition
// table. It is the gate the catalog enforces before mutating snapshot state so
// that callers cannot bypass the lifecycle (for example verifying a snapshot
// that was never published).
func RequireTransition(from, to SnapshotState) error {
	if !CanTransition(from, to) {
		return fmt.Errorf("%w: illegal snapshot transition %s -> %s", ErrInvalidState, from, to)
	}
	return nil
}
