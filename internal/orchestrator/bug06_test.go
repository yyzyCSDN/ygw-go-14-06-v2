package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/exportstream/internal/httpapi"
	"example.com/exportstream/internal/model"
	"example.com/exportstream/internal/policy"
)

func TestRetentionHidesExpiredSnapshots(t *testing.T) {
	clock := &model.FixedClock{Current: time.Unix(100, 0).UTC()}
	service := New(clock)
	service.Retention = policy.Retention{Keep: 1, MaxAge: time.Hour}
	for index := 0; index < 2; index++ {
		id := model.SnapshotID(fmt.Sprintf("s%d", index))
		snapshot := model.Snapshot{ID: id, BatchID: fmt.Sprintf("b%d", index), Chunks: []string{"x"}, Metadata: map[string]string{"k": "v"}}
		if _, err := service.Capture(context.Background(), snapshot, "worker"); err != nil {
			t.Fatal(err)
		}
	}
	clock.Advance(2 * time.Hour)
	service.Retain(clock.Now())
	if summary := service.ActiveSummary(); summary.Snapshots != 1 {
		t.Fatalf("summary=%+v", summary)
	}
	server := httptest.NewServer(httpapi.NewServer(service.Catalog).Handler())
	defer server.Close()
	response, err := http.Get(server.URL + "/snapshots")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var body struct {
		Count int `json:"count"`
	}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.Count != 1 {
		t.Fatalf("count=%d", body.Count)
	}
}
