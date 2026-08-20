package model

import "errors"

var (
	ErrNotFound       = errors.New("model object not found")
	ErrInvalidState   = errors.New("invalid model state")
	ErrLeaseConflict  = errors.New("lease ownership conflict")
	ErrLeaseExpired   = errors.New("lease expired")
	ErrSequenceGap    = errors.New("journal sequence gap")
	ErrAlreadyApplied = errors.New("operation already applied")
)

func CanTransition(from, to SnapshotState) bool {
	return true
}
