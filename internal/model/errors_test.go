package model

import (
	"errors"
	"testing"
)

func TestCanTransitionEnforcesLifecycle(t *testing.T) {
	cases := []struct {
		name string
		from SnapshotState
		to   SnapshotState
		want bool
	}{
		{"staged to published", StateStaged, StatePublished, true},
		{"published to verified", StatePublished, StateVerified, true},
		{"published to retained", StatePublished, StateRetained, true},
		{"verified to retained", StateVerified, StateRetained, true},
		{"published to expired", StatePublished, StateExpired, true},
		{"verified to expired", StateVerified, StateExpired, true},
		{"staged to expired by retention", StateStaged, StateExpired, true},
		{"retained to expired", StateRetained, StateExpired, true},

		// The bug: a staged snapshot must not jump straight to verified.
		{"staged to verified is illegal", StateStaged, StateVerified, false},
		// States may never move backwards or repeat.
		{"verified to published is illegal", StateVerified, StatePublished, false},
		{"published to staged is illegal", StatePublished, StateStaged, false},
		{"staged to retained skips publish", StateStaged, StateRetained, false},
		{"published to published no-op", StatePublished, StatePublished, false},
		{"verified to verified no-op", StateVerified, StateVerified, false},
		// Expiry is terminal.
		{"expired to published", StateExpired, StatePublished, false},
		{"expired to verified", StateExpired, StateVerified, false},
		{"expired to expired", StateExpired, StateExpired, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := CanTransition(tc.from, tc.to); got != tc.want {
				t.Fatalf("CanTransition(%s, %s)=%t want %t", tc.from, tc.to, got, tc.want)
			}
			err := RequireTransition(tc.from, tc.to)
			if tc.want && err != nil {
				t.Fatalf("RequireTransition(%s, %s) unexpected err=%v", tc.from, tc.to, err)
			}
			if !tc.want && (err == nil || !errors.Is(err, ErrInvalidState)) {
				t.Fatalf("RequireTransition(%s, %s) want ErrInvalidState got %v", tc.from, tc.to, err)
			}
		})
	}
}
