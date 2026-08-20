package lease

import (
	"testing"
	"time"

	"example.com/exportstream/internal/model"
)

// TestCheckReleaseHappyPath confirms the current holder can check and release
// its own lease with the matching epoch.
func TestCheckReleaseHappyPath(t *testing.T) {
	clock := &model.FixedClock{Current: time.Unix(1000, 0).UTC()}
	store := NewStore(clock)

	held, err := store.Acquire("snap-1", "worker-1", 5*time.Minute)
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	if err := store.Check("snap-1", "worker-1", held.Epoch); err != nil {
		t.Fatalf("check current epoch: %v", err)
	}
	if err := store.Release("snap-1", "worker-1", held.Epoch); err != nil {
		t.Fatalf("release current epoch: %v", err)
	}
}

// TestStaleEpochRejectedOnCheck reproduces the fencing failure: after the lease
// expires and a newer worker reuses the same owner name (bumping the epoch),
// the stale worker must not be able to inspect the current lease.
func TestStaleEpochRejectedOnCheck(t *testing.T) {
	clock := &model.FixedClock{Current: time.Unix(1000, 0).UTC()}
	store := NewStore(clock)

	stale, err := store.Acquire("snap-1", "worker-1", 5*time.Minute)
	if err != nil {
		t.Fatalf("acquire stale: %v", err)
	}
	clock.Advance(6 * time.Minute) // stale lease expires
	fresh, err := store.Acquire("snap-1", "worker-1", 5*time.Minute)
	if err != nil {
		t.Fatalf("acquire fresh: %v", err)
	}
	if fresh.Epoch <= stale.Epoch {
		t.Fatalf("epoch not bumped: stale=%d fresh=%d", stale.Epoch, fresh.Epoch)
	}
	// Stale worker reusing the owner name but holding an old epoch.
	if err := store.Check("snap-1", "worker-1", stale.Epoch); err != model.ErrLeaseConflict {
		t.Fatalf("stale check accepted, want ErrLeaseConflict, got %v", err)
	}
	// Current holder still operates normally.
	if err := store.Check("snap-1", "worker-1", fresh.Epoch); err != nil {
		t.Fatalf("fresh check rejected: %v", err)
	}
}

// TestStaleEpochRejectedOnRelease reproduces the fencing failure for release:
// a stale worker must not be able to drop a lease it no longer owns, even
// when the owner name has been reused by the current holder.
func TestStaleEpochRejectedOnRelease(t *testing.T) {
	clock := &model.FixedClock{Current: time.Unix(1000, 0).UTC()}
	store := NewStore(clock)

	stale, err := store.Acquire("snap-1", "worker-1", 5*time.Minute)
	if err != nil {
		t.Fatalf("acquire stale: %v", err)
	}
	clock.Advance(6 * time.Minute) // stale lease expires
	fresh, err := store.Acquire("snap-1", "worker-1", 5*time.Minute)
	if err != nil {
		t.Fatalf("acquire fresh: %v", err)
	}
	// Stale worker tries to release the fresh lease.
	if err := store.Release("snap-1", "worker-1", stale.Epoch); err != model.ErrLeaseConflict {
		t.Fatalf("stale release accepted, want ErrLeaseConflict, got %v", err)
	}
	// Fresh lease must still be active — the stale release was rejected.
	if err := store.Check("snap-1", "worker-1", fresh.Epoch); err != nil {
		t.Fatalf("fresh lease dropped by stale worker: %v", err)
	}
	// Current holder releases its own lease.
	if err := store.Release("snap-1", "worker-1", fresh.Epoch); err != nil {
		t.Fatalf("fresh release rejected: %v", err)
	}
}

// TestWrongOwnerRejected ensures the pre-existing owner check still holds.
func TestWrongOwnerRejected(t *testing.T) {
	clock := &model.FixedClock{Current: time.Unix(1000, 0).UTC()}
	store := NewStore(clock)

	held, err := store.Acquire("snap-1", "worker-1", 5*time.Minute)
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	if err := store.Check("snap-1", "worker-2", held.Epoch); err != model.ErrLeaseConflict {
		t.Fatalf("wrong owner check accepted, want ErrLeaseConflict, got %v", err)
	}
	if err := store.Release("snap-1", "worker-2", held.Epoch); err != model.ErrLeaseConflict {
		t.Fatalf("wrong owner release accepted, want ErrLeaseConflict, got %v", err)
	}
}
