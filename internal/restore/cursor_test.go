package restore

import (
	"errors"
	"testing"

	"example.com/exportstream/internal/model"
)

func planAB() Plan {
	return Plan{
		SnapshotID: model.SnapshotID("snap-1"),
		Steps: []Step{
			{Sequence: 0, Chunk: "a", Required: true},
			{Sequence: 1, Chunk: "b", Required: true},
		},
	}
}

func TestAdvanceInOrderCompletesAndEmptiesRemaining(t *testing.T) {
	plan := planAB()
	cursor := Cursor{}

	if err := cursor.Advance(plan, "a"); err != nil {
		t.Fatalf("advance a: %v", err)
	}
	if cursor.Completed {
		t.Fatal("completed before every step was applied")
	}
	if remaining := cursor.Remaining(plan); len(remaining) != 1 || remaining[0].Chunk != "b" {
		t.Fatalf("remaining after a=%+v", remaining)
	}

	if err := cursor.Advance(plan, "b"); err != nil {
		t.Fatalf("advance b: %v", err)
	}
	if !cursor.Completed {
		t.Fatal("not completed after every step was applied")
	}
	// Once finished, no outstanding work may be reported.
	if remaining := cursor.Remaining(plan); len(remaining) != 0 {
		t.Fatalf("remaining after completion=%+v", remaining)
	}
}

func TestAdvanceRejectsOutOfOrderChunk(t *testing.T) {
	plan := planAB()
	cursor := Cursor{}

	// "b" arriving before "a" must be rejected outright and must not move the
	// cursor, so the planned sequence is preserved.
	if err := cursor.Advance(plan, "b"); !errors.Is(err, model.ErrSequenceGap) {
		t.Fatalf("expected ErrSequenceGap for out-of-order chunk, got %v", err)
	}
	if cursor.Next != 0 || cursor.Completed {
		t.Fatalf("cursor advanced on rejected chunk=%+v", cursor)
	}

	// After rejection the planned order still holds: "a" is accepted next.
	if err := cursor.Advance(plan, "a"); err != nil {
		t.Fatalf("advance a after rejected b: %v", err)
	}
}

func TestAdvanceRejectsAfterCompletion(t *testing.T) {
	plan := planAB()
	cursor := Cursor{}
	if err := cursor.Advance(plan, "a"); err != nil {
		t.Fatal(err)
	}
	if err := cursor.Advance(plan, "b"); err != nil {
		t.Fatal(err)
	}
	if err := cursor.Advance(plan, "a"); !errors.Is(err, model.ErrAlreadyApplied) {
		t.Fatalf("expected ErrAlreadyApplied past completion, got %v", err)
	}
}

func TestAdvanceRejectsMismatchedSnapshot(t *testing.T) {
	plan := planAB()
	cursor := Cursor{SnapshotID: model.SnapshotID("other")}
	if err := cursor.Advance(plan, "a"); !errors.Is(err, model.ErrInvalidState) {
		t.Fatalf("expected ErrInvalidState for mismatched snapshot, got %v", err)
	}
}
