package orchestrator

import (
	"context"
	"fmt"
	"time"

	"example.com/exportstream/internal/audit"
	"example.com/exportstream/internal/catalog"
	"example.com/exportstream/internal/journal"
	"example.com/exportstream/internal/lease"
	"example.com/exportstream/internal/manifest"
	"example.com/exportstream/internal/model"
	"example.com/exportstream/internal/policy"
	"example.com/exportstream/internal/reporter"
	"example.com/exportstream/internal/retry"
	"example.com/exportstream/internal/verify"
)

type Service struct {
	Clock     model.Clock
	Catalog   *catalog.Store
	Leases    *lease.Store
	Journal   *journal.Log
	Verify    *verify.Service
	Manifests *manifest.Store
	Audit     *audit.Ledger
	Retries   *retry.Queue
	Retention policy.Retention
}

func New(clock model.Clock) *Service {
	if clock == nil {
		clock = model.RealClock{}
	}
	return &Service{Clock: clock, Catalog: catalog.NewStore(), Leases: lease.NewStore(clock), Journal: journal.New(), Verify: verify.New(), Manifests: manifest.NewStore(), Audit: audit.New(), Retries: retry.New(), Retention: policy.Retention{Keep: 2, MaxAge: 24 * time.Hour}}
}

func (s *Service) Capture(ctx context.Context, snapshot model.Snapshot, owner string) (manifest.Document, error) {
	if err := ctx.Err(); err != nil {
		return manifest.Document{}, err
	}
	if snapshot.CreatedAt.IsZero() {
		snapshot.CreatedAt = s.Clock.Now()
	}
	snapshot.State = model.StateStaged
	leaseValue, err := s.acquire(ctx, model.LeaseID("snapshot-"+string(snapshot.ID)), owner, 5*time.Minute)
	if err != nil {
		return manifest.Document{}, err
	}
	defer s.Leases.Release(leaseValue.ID, owner, leaseValue.Epoch)
	if err := s.Catalog.Stage(snapshot); err != nil {
		return manifest.Document{}, err
	}
	if _, err := s.Journal.Append(model.Operation{ID: model.OperationID("stage-" + string(snapshot.ID)), Kind: "stage", SnapshotID: snapshot.ID, At: s.Clock.Now()}); err != nil {
		return manifest.Document{}, err
	}
	if err := s.Catalog.Transition(snapshot.ID, model.StatePublished); err != nil {
		return manifest.Document{}, err
	}
	doc := s.Manifests.Publish(mustSnapshot(s.Catalog.Get(snapshot.ID)))
	s.Audit.Append("published", snapshot.ID)
	return doc, nil
}

// acquire obtains a lease and verifies that the returned owner and epoch are
// actually fenced before any mutation starts. Without the epoch check a stale
// worker can mistake a lease it no longer holds for its own.
func (s *Service) acquire(ctx context.Context, id model.LeaseID, owner string, ttl time.Duration) (model.Lease, error) {
	if err := ctx.Err(); err != nil {
		return model.Lease{}, err
	}
	leaseValue, err := s.Leases.Acquire(id, owner, ttl)
	if err != nil {
		return model.Lease{}, err
	}
	if err := lease.Require(owner, leaseValue, leaseValue.Epoch); err != nil {
		return model.Lease{}, err
	}
	return leaseValue, nil
}

func mustSnapshot(snapshot model.Snapshot, err error) model.Snapshot {
	if err != nil {
		return model.Snapshot{}
	}
	return snapshot
}
func (s *Service) VerifySnapshot(ctx context.Context, id model.SnapshotID) (model.VerificationReceipt, error) {
	if err := ctx.Err(); err != nil {
		return model.VerificationReceipt{}, err
	}
	snapshot, err := s.Catalog.Get(id)
	if err != nil {
		return model.VerificationReceipt{}, err
	}
	receipt, err := s.Verify.Check(snapshot, s.Clock.Now())
	if err != nil {
		return model.VerificationReceipt{}, err
	}
	if err := s.Catalog.Transition(id, model.StateVerified); err != nil {
		return model.VerificationReceipt{}, err
	}
	s.Verify.Record(receipt)
	s.Audit.Append("verified", id)
	return receipt, nil
}
func (s *Service) MaterializedDiff(id model.SnapshotID, snapshot model.Snapshot) (string, error) {
	current, ok := s.Manifests.Latest(id)
	if !ok {
		return "", fmt.Errorf("manifest missing")
	}
	return manifest.Diff(current, manifest.FromSnapshot(snapshot)), nil
}

// ActiveSummary reports only snapshots that have not been expired by
// retention. Expired artifacts must not inflate customer-facing counts.
func (s *Service) ActiveSummary() reporter.Summary {
	ids := s.Catalog.ActiveIDs()
	verified := 0
	for _, id := range ids {
		if _, err := s.Verify.Receipt(id); err == nil {
			verified++
		}
	}
	return reporter.Build(ids, verified, s.Audit.Events())
}
