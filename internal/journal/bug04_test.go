package journal

import (
	"errors"
	"testing"
	"time"

	"example.com/exportstream/internal/model"
)

func TestAppendRejectsDuplicateOperation(t *testing.T) {
	log := New()
	operation := model.Operation{ID: "op-1", Kind: "stage", SnapshotID: "snap-1", At: time.Unix(1, 0)}
	if _, err := log.Append(operation); err != nil {
		t.Fatal(err)
	}
	if _, err := log.Append(operation); !errors.Is(err, model.ErrAlreadyApplied) {
		t.Fatalf("duplicate err=%v", err)
	}
	if _, err := log.Replay(); err != nil {
		t.Fatal(err)
	}
}
