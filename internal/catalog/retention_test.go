package catalog

import (
	"testing"
	"time"

	"example.com/exportstream/internal/model"
)

func mustStage(t *testing.T, store *Store, id, batch string, createdAt time.Time) {
	t.Helper()
	if err := store.Stage(model.Snapshot{
		ID:        model.SnapshotID(id),
		BatchID:   batch,
		Chunks:    []string{"a"},
		CreatedAt: createdAt,
		State:     model.StateStaged,
	}); err != nil {
		t.Fatalf("stage %s: %v", id, err)
	}
}

// TestRetentionCandidatesRespectsProtection guards against the protection flag
// being dropped: a snapshot marked protected must survive the retention pass
// even when it falls outside the keep window, while an unprotected peer of the
// same age is expired.
func TestRetentionCandidatesRespectsProtection(t *testing.T) {
	store := NewStore()
	mustStage(t, store, "snap-old", "batch-old", time.Unix(100, 0).UTC())
	mustStage(t, store, "snap-mid", "batch-mid", time.Unix(200, 0).UTC())
	mustStage(t, store, "snap-new", "batch-new", time.Unix(300, 0).UTC())

	now := time.Unix(1000, 0).UTC()
	protected := map[model.SnapshotID]bool{"snap-old": true}
	candidates := store.RetentionCandidates(now, 1, protected)

	stateByID := map[model.SnapshotID]model.SnapshotState{}
	protectedByID := map[model.SnapshotID]bool{}
	for _, c := range candidates {
		stateByID[c.ID] = c.State
		protectedByID[c.ID] = c.Protected
	}
	if !protectedByID["snap-old"] {
		t.Fatalf("snap-old must carry the protected flag from the map")
	}
	if stateByID["snap-old"] == model.StateExpired {
		t.Fatalf("protected snap-old must not be marked expired, got %s", stateByID["snap-old"])
	}
	if stateByID["snap-mid"] != model.StateExpired {
		t.Fatalf("unprotected snap-mid beyond keep must be marked expired, got %s", stateByID["snap-mid"])
	}
	if stateByID["snap-new"] == model.StateExpired {
		t.Fatalf("snap-new within keep must not be marked expired, got %s", stateByID["snap-new"])
	}
}
