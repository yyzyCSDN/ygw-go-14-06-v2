package orchestrator

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/exportstream/internal/httpapi"
	"example.com/exportstream/internal/model"
)

func TestCaptureVerifyRestoreAndHTTP(t *testing.T) {
	clock := &model.FixedClock{Current: time.Unix(100, 0).UTC()}
	service := New(clock)
	snapshot := model.Snapshot{ID: "snap-1", BatchID: "batch-1", Chunks: []string{"a", "b"}, Metadata: map[string]string{"owner": "test"}}
	document, err := service.Capture(context.Background(), snapshot, "worker-1")
	if err != nil || document.SnapshotID != snapshot.ID || document.State != model.StatePublished {
		t.Fatalf("capture document=%+v err=%v", document, err)
	}
	if _, err := service.VerifySnapshot(context.Background(), snapshot.ID); err != nil {
		t.Fatal(err)
	}
	plan, err := service.BeginRestore(context.Background(), snapshot.ID, "restore-1")
	if err != nil {
		t.Fatal(err)
	}
	result, err := service.Restore(context.Background(), plan)
	if err != nil || !result.Completed {
		t.Fatalf("restore result=%+v err=%v", result, err)
	}
	if err := service.Audit.Verify(); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(httpapi.NewServer(service.Catalog).Handler())
	defer server.Close()
	response, err := http.Get(server.URL + "/snapshots/snap-1")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("http status=%d", response.StatusCode)
	}
}
