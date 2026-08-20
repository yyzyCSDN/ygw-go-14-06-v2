package verify

import (
	"errors"
	"testing"
	"time"

	"example.com/exportstream/internal/model"
)

func TestCheckRejectsNonPublished(t *testing.T) {
	now := time.Unix(100, 0).UTC()
	svc := New()
	chunks := []string{"a", "b"}

	cases := []struct {
		name     string
		state    model.SnapshotState
		wantPass bool
	}{
		{"staged snapshot cannot be verified directly", model.StateStaged, false},
		{"already verified snapshot cannot be re-verified", model.StateVerified, false},
		{"retained snapshot cannot be verified", model.StateRetained, false},
		{"expired snapshot cannot be verified", model.StateExpired, false},
		{"published snapshot may be verified", model.StatePublished, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			snapshot := model.Snapshot{ID: "snap-1", Chunks: chunks, State: tc.state, Version: 3}
			receipt, err := svc.Check(snapshot, now)
			if tc.wantPass {
				if err != nil {
					t.Fatalf("Check err=%v", err)
				}
				if receipt.Version != 3 {
					t.Fatalf("receipt version=%d want 3", receipt.Version)
				}
				return
			}
			if err == nil {
				t.Fatalf("Check on %s state succeeded but should be rejected", tc.state)
			}
			if !errors.Is(err, model.ErrInvalidState) {
				t.Fatalf("Check on %s err=%v want ErrInvalidState", tc.state, err)
			}
		})
	}
}

func TestCheckDoesNotStoreReceipt(t *testing.T) {
	svc := New()
	staged := model.Snapshot{ID: "snap-1", Chunks: []string{"a", "b"}, State: model.StateStaged}
	if _, err := svc.Check(staged, time.Unix(1, 0)); err == nil {
		t.Fatal("staged snapshot must not be checkable")
	}
	if _, err := svc.Receipt("snap-1"); err == nil {
		t.Fatal("a rejected check must not leave a receipt behind")
	}
}
