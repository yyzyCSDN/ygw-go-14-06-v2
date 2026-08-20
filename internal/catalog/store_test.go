package catalog

import (
	"errors"
	"testing"

	"example.com/exportstream/internal/model"
)

func newStagedStore(t *testing.T) *Store {
	t.Helper()
	store := NewStore()
	snapshot := model.Snapshot{ID: "snap-1", BatchID: "batch-1", Chunks: []string{"a", "b"}, State: model.StateStaged}
	if err := store.Stage(snapshot); err != nil {
		t.Fatalf("stage: %v", err)
	}
	return store
}

func TestTransitionRejectsIllegalMoves(t *testing.T) {
	cases := []struct {
		name  string
		setup func(*Store)
		next  model.SnapshotState
	}{
		{"staged straight to verified skips publish", func(*Store) {}, model.StateVerified},
		{"staged to retained skips publish", func(*Store) {}, model.StateRetained},
		{"published backwards to staged", func(s *Store) {
			if err := s.Transition("snap-1", model.StatePublished); err != nil {
				t.Fatalf("publish: %v", err)
			}
		}, model.StateStaged},
		{"verified backwards to published", func(s *Store) {
			if err := s.Transition("snap-1", model.StatePublished); err != nil {
				t.Fatalf("publish: %v", err)
			}
			if err := s.Transition("snap-1", model.StateVerified); err != nil {
				t.Fatalf("verify: %v", err)
			}
		}, model.StatePublished},
		{"expired is terminal", func(s *Store) {
			if err := s.Transition("snap-1", model.StatePublished); err != nil {
				t.Fatalf("publish: %v", err)
			}
			if err := s.Transition("snap-1", model.StateExpired); err != nil {
				t.Fatalf("expire: %v", err)
			}
		}, model.StatePublished},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			store := newStagedStore(t)
			tc.setup(store)
			err := store.Transition("snap-1", tc.next)
			if err == nil {
				t.Fatalf("Transition to %s succeeded but should be rejected", tc.next)
			}
			if !errors.Is(err, model.ErrInvalidState) {
				t.Fatalf("Transition to %s err=%v want ErrInvalidState", tc.next, err)
			}
			got, err := store.Get("snap-1")
			if err != nil {
				t.Fatalf("get: %v", err)
			}
			if got.State == tc.next {
				t.Fatalf("illegal transition left snapshot in %s", tc.next)
			}
		})
	}
}

func TestTransitionIncrementsVersion(t *testing.T) {
	store := newStagedStore(t)

	if err := store.Transition("snap-1", model.StatePublished); err != nil {
		t.Fatalf("publish: %v", err)
	}
	published, _ := store.Get("snap-1")
	if published.Version != 1 {
		t.Fatalf("version after publish=%d want 1", published.Version)
	}

	if err := store.Transition("snap-1", model.StateVerified); err != nil {
		t.Fatalf("verify: %v", err)
	}
	verified, _ := store.Get("snap-1")
	if verified.Version != 2 {
		t.Fatalf("version after verify=%d want 2", verified.Version)
	}
}
