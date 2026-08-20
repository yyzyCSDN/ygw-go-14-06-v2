package orchestrator

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/exportstream/internal/httpapi"
	"example.com/exportstream/internal/model"
)

// captureAt stages and publishes a snapshot with the given id, batch, and
// creation time so retention can order it relative to its siblings.
func captureAt(t *testing.T, service *Service, id, batch string, createdAt time.Time) {
	t.Helper()
	snapshot := model.Snapshot{
		ID:        model.SnapshotID(id),
		BatchID:   batch,
		Chunks:    []string{"a"},
		Metadata:  map[string]string{"owner": "test"},
		CreatedAt: createdAt,
	}
	if _, err := service.Capture(context.Background(), snapshot, "worker-1"); err != nil {
		t.Fatalf("capture %s: %v", id, err)
	}
}

// TestRetainExpiresOldSnapshotsAndHidesThem guards against expired snapshots
// leaking back into the active summary and the HTTP catalog list. Retention
// must remove them from both customer-facing surfaces.
func TestRetainExpiresOldSnapshotsAndHidesThem(t *testing.T) {
	clock := &model.FixedClock{Current: time.Unix(1000, 0).UTC()}
	service := New(clock)
	service.Retention.Keep = 1

	captureAt(t, service, "snap-old", "batch-old", time.Unix(100, 0).UTC())
	captureAt(t, service, "snap-mid", "batch-mid", time.Unix(200, 0).UTC())
	captureAt(t, service, "snap-new", "batch-new", time.Unix(300, 0).UTC())

	expired := service.Retain(time.Unix(1000, 0).UTC())
	if len(expired) != 2 {
		t.Fatalf("expected 2 expired snapshots, got %d: %v", len(expired), expired)
	}

	// Active summary must exclude the two expired snapshots.
	summary := service.ActiveSummary()
	if summary.Snapshots != 1 {
		t.Fatalf("expected 1 active snapshot in summary, got %d (ids=%v)", summary.Snapshots, summary.IDs)
	}
	if len(summary.IDs) != 1 || summary.IDs[0] != "snap-new" {
		t.Fatalf("expected only snap-new to remain active, got %v", summary.IDs)
	}

	// HTTP catalog list must exclude the two expired snapshots.
	server := httptest.NewServer(httpapi.NewServer(service.Catalog).Handler())
	defer server.Close()
	resp, err := http.Get(server.URL + "/snapshots")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var listed struct {
		Count int                `json:"count"`
		IDs   []model.SnapshotID `json:"ids"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&listed); err != nil {
		t.Fatal(err)
	}
	if listed.Count != 1 || len(listed.IDs) != 1 || listed.IDs[0] != "snap-new" {
		t.Fatalf("expected http list to show only snap-new, got count=%d ids=%v", listed.Count, listed.IDs)
	}
}
