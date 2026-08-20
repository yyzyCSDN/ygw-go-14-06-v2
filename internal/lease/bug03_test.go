package lease

import (
	"testing"
	"time"

	"example.com/exportstream/internal/model"
)

func TestReleaseRequiresCurrentEpoch(t *testing.T) {
	clock := &model.FixedClock{Current: time.Unix(100, 0).UTC()}
	store := NewStore(clock)
	leaseValue, err := store.Acquire("lease-1", "worker-a", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Release("lease-1", "worker-a", leaseValue.Epoch-1); err == nil {
		t.Fatal("expected stale epoch rejection")
	}
}
