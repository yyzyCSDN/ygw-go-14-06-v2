package exportstream

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type prefixErrorSink struct{ wrote []string }

func (s *prefixErrorSink) Write(_ context.Context, data []byte) (int, error) {
	s.wrote = append(s.wrote, string(data))
	return 3, errors.New("sink stopped")
}
func (*prefixErrorSink) Finish(context.Context) error { return nil }

type resumingSink struct{ wrote []string }

func (s *resumingSink) Write(_ context.Context, data []byte) (int, error) {
	s.wrote = append(s.wrote, string(data))
	return len(data), nil
}
func (*resumingSink) Finish(context.Context) error { return nil }

func TestPartialWritePersistsAcknowledgedPrefix(t *testing.T) {
	checkpoints := NewMemoryCheckpoint()
	plan, err := BuildPlan("partial", []Record{{ID: "one", Payload: strings.Repeat("x", 40)}}, 128)
	if err != nil {
		t.Fatal(err)
	}
	failing := &prefixErrorSink{}
	if _, err = NewService(checkpoints).Export(context.Background(), plan, failing); err == nil {
		t.Fatal("expected sink error")
	}
	progress := checkpoints.Load("partial")
	if progress.Offset != 3 {
		t.Fatalf("progress=%+v", progress)
	}
	resuming := &resumingSink{}
	if _, err = NewService(checkpoints).Export(context.Background(), plan, resuming); err != nil {
		t.Fatal(err)
	}
	if len(resuming.wrote) != 1 || strings.HasPrefix(resuming.wrote[0], "xxx") {
		t.Fatalf("resume wrote=%v", resuming.wrote)
	}
}
