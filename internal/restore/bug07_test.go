package restore

import (
	"testing"

	"example.com/exportstream/internal/model"
)

func TestRestoreRejectsOutOfOrderChunk(t *testing.T) {
	snapshot := model.Snapshot{ID: "snap", Chunks: []string{"a", "b"}}
	plan, err := Build(snapshot, "target")
	if err != nil {
		t.Fatal(err)
	}
	cursor := &Cursor{}
	if err := cursor.Advance(plan, "b"); err == nil {
		t.Fatal("expected out-of-order rejection")
	}
}

func TestRestoreTracksCompletion(t *testing.T) {
	snapshot := model.Snapshot{ID: "snap", Chunks: []string{"a", "b"}}
	plan, err := Build(snapshot, "target")
	if err != nil {
		t.Fatal(err)
	}
	cursor := &Cursor{}
	if err := cursor.Advance(plan, "a"); err != nil {
		t.Fatal(err)
	}
	if err := cursor.Advance(plan, "b"); err != nil {
		t.Fatal(err)
	}
	if !cursor.Completed || len(cursor.Remaining(plan)) != 0 {
		t.Fatalf("cursor=%+v remaining=%v", cursor, cursor.Remaining(plan))
	}
}
