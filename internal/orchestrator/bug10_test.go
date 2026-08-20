package orchestrator

import (
	"context"
	"testing"
	"time"

	"example.com/exportstream/internal/model"
)

func TestVerificationReceiptPersistsWithVersion(t *testing.T) {
	clock := &model.FixedClock{Current: time.Unix(100, 0).UTC()}
	service := New(clock)
	snapshot := model.Snapshot{ID: "snap-1", BatchID: "batch-1", Chunks: []string{"a"}, Metadata: map[string]string{"k": "v"}}
	document, err := service.Capture(context.Background(), snapshot, "worker")
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := service.VerifySnapshot(context.Background(), snapshot.ID)
	if err != nil {
		t.Fatal(err)
	}
	if receipt.Version != document.Version || receipt.Digest == "" || receipt.Checks != len(snapshot.Chunks) {
		t.Fatalf("receipt=%+v document=%+v", receipt, document)
	}
	if summary := service.ActiveSummary(); summary.Verified != 1 {
		t.Fatalf("summary=%+v", summary)
	}
}
