package orchestrator

import (
	"context"
	"errors"
	"testing"
	"time"

	"example.com/exportstream/internal/model"
)

// stagedOrchestrator builds a service whose catalog holds exactly one staged
// snapshot, simulating the bug report: a snapshot that captured staging but the
// publish step never ran (or was bypassed). Calling verify directly must fail.
func stagedOrchestrator(t *testing.T) *Service {
	t.Helper()
	clock := &model.FixedClock{Current: time.Unix(100, 0).UTC()}
	service := New(clock)
	snapshot := model.Snapshot{ID: "snap-stuck", BatchID: "batch-1", Chunks: []string{"a", "b"}, State: model.StateStaged}
	if err := service.Catalog.Stage(snapshot); err != nil {
		t.Fatalf("stage: %v", err)
	}
	return service
}

func TestVerifyRejectsStagedSnapshot(t *testing.T) {
	service := stagedOrchestrator(t)

	if _, err := service.VerifySnapshot(context.Background(), "snap-stuck"); err == nil {
		t.Fatal("verifying a staged snapshot must fail, it never went through publish")
	}
	got, err := service.Catalog.Get("snap-stuck")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.State != model.StateStaged {
		t.Fatalf("staged snapshot was mutated to %s; verify must not change state when it rejects", got.State)
	}
	if _, err := service.Verify.Receipt("snap-stuck"); err == nil {
		t.Fatal("a rejected verify must not produce a receipt")
	}
}

func TestVerifyRequiresPublishedBeforeVerified(t *testing.T) {
	clock := &model.FixedClock{Current: time.Unix(100, 0).UTC()}
	service := New(clock)
	snapshot := model.Snapshot{ID: "snap-2", BatchID: "batch-2", Chunks: []string{"a", "b"}, State: model.StateStaged}
	if err := service.Catalog.Stage(snapshot); err != nil {
		t.Fatalf("stage: %v", err)
	}

	// Re-verifying without publishing first must fail.
	if _, err := service.VerifySnapshot(context.Background(), "snap-2"); !errors.Is(err, model.ErrInvalidState) {
		t.Fatalf("pre-publish verify err=%v want ErrInvalidState", err)
	}

	// Publish then verify succeeds and advances the version.
	if err := service.Catalog.Transition("snap-2", model.StatePublished); err != nil {
		t.Fatalf("publish: %v", err)
	}
	if err := service.Catalog.Transition("snap-2", model.StatePublished); err == nil {
		t.Fatal("published -> published must be rejected")
	}
	published, _ := service.Catalog.Get("snap-2")
	if published.Version != 1 {
		t.Fatalf("version after publish=%d want 1", published.Version)
	}
	receipt, err := service.VerifySnapshot(context.Background(), "snap-2")
	if err != nil {
		t.Fatalf("verify after publish err=%v", err)
	}
	if receipt.Version != 1 {
		t.Fatalf("receipt version=%d want 1 (the published version)", receipt.Version)
	}
	verified, _ := service.Catalog.Get("snap-2")
	if verified.State != model.StateVerified || verified.Version != 2 {
		t.Fatalf("after verify state=%s version=%d want verified/2", verified.State, verified.Version)
	}

	// Verifying again must be rejected: the snapshot is already verified.
	if _, err := service.VerifySnapshot(context.Background(), "snap-2"); err == nil {
		t.Fatal("re-verifying an already verified snapshot must fail")
	}
}

func TestIllegalTransitionErrors(t *testing.T) {
	service := New(&model.FixedClock{Current: time.Unix(100, 0).UTC()})
	snapshot := model.Snapshot{ID: "snap-3", BatchID: "batch-3", Chunks: []string{"a"}, State: model.StateStaged}
	if err := service.Catalog.Stage(snapshot); err != nil {
		t.Fatalf("stage: %v", err)
	}
	if err := service.Catalog.Transition("snap-3", model.StateVerified); !errors.Is(err, model.ErrInvalidState) {
		t.Fatalf("staged -> verified err=%v want ErrInvalidState", err)
	}
}

func TestVersionAdvancesAcrossFullCapture(t *testing.T) {
	clock := &model.FixedClock{Current: time.Unix(100, 0).UTC()}
	service := New(clock)
	snapshot := model.Snapshot{ID: "snap-4", BatchID: "batch-4", Chunks: []string{"a", "b"}, Metadata: map[string]string{"owner": "test"}}
	doc, err := service.Capture(context.Background(), snapshot, "worker-1")
	if err != nil {
		t.Fatalf("capture: %v", err)
	}
	if doc.Version != 1 {
		t.Fatalf("manifest version after capture=%d want 1", doc.Version)
	}
	if _, err := service.VerifySnapshot(context.Background(), "snap-4"); err != nil {
		t.Fatalf("verify: %v", err)
	}
	verified, _ := service.Catalog.Get("snap-4")
	if verified.Version != 2 {
		t.Fatalf("snapshot version after verify=%d want 2", verified.Version)
	}
}

func TestStaleReceiptNotCounted(t *testing.T) {
	service := stagedOrchestrator(t)

	// A rejected verify must not leave a receipt, so the staged snapshot stays
	// active but is never counted as verified.
	if _, err := service.VerifySnapshot(context.Background(), "snap-stuck"); err == nil {
		t.Fatal("verifying a staged snapshot must fail")
	}
	summary := service.ActiveSummary()
	if summary.Verified != 0 {
		t.Fatalf("rejected snapshot counted as verified: %d want 0 (%s)", summary.Verified, summary)
	}
}
