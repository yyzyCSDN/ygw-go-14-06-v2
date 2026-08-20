package orchestrator

import (
	"context"
	"testing"
	"time"

	"example.com/exportstream/internal/model"
)

func TestVerifyRequiresPublishedState(t *testing.T) {
	clock := &model.FixedClock{Current: time.Unix(100, 0).UTC()}
	service := New(clock)
	snapshot := model.Snapshot{ID: "snap-1", BatchID: "batch-1", Chunks: []string{"a"}, State: model.StateStaged}
	if err := service.Catalog.Stage(snapshot); err != nil {
		t.Fatal(err)
	}
	if _, err := service.VerifySnapshot(context.Background(), snapshot.ID); err == nil {
		t.Fatal("expected published-state gate")
	}
}
