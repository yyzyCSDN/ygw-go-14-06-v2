package exportstream

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"
)

// partialSink models a sink that accepts a fixed prefix of the first Write and
// then errors, exactly reproducing the "wrote 3 bytes then failed" report.
// Subsequent Writes succeed so a retry can resume past the confirmed prefix.
type partialSink struct {
	data      []byte
	failAfter int
	failed    bool
}

func (s *partialSink) Write(_ context.Context, data []byte) (int, error) {
	if !s.failed && s.failAfter > 0 {
		s.failed = true
		n := s.failAfter
		if n > len(data) {
			n = len(data)
		}
		s.data = append(s.data, data[:n]...)
		return n, errors.New("sink partial write failure")
	}
	s.data = append(s.data, data...)
	return len(data), nil
}

func (s *partialSink) Finish(context.Context) error { return nil }

// TestWriteChunkPreservesPartialOffset locks in fix #1: when a sink accepts a
// prefix and then errors, WriteChunk must return the offset it actually reached
// so the confirmed prefix is not rewritten on resume.
func TestWriteChunkPreservesPartialOffset(t *testing.T) {
	payload := []byte("hello-world-payload")
	chunk := Chunk{Sequence: 0, Data: payload, Final: true, Digest: Digest(payload)}

	sink := &partialSink{failAfter: 3}
	offset, err := WriteChunk(context.Background(), sink, chunk, 0)
	if err == nil {
		t.Fatal("expected partial write to error")
	}
	if offset != 3 {
		t.Fatalf("offset after partial write=%d want 3", offset)
	}
	if got := len(sink.data); got != 3 {
		t.Fatalf("sink captured %d bytes want 3", got)
	}

	// Resume from the recorded offset: the confirmed prefix must not be resent.
	offset, err = WriteChunk(context.Background(), sink, chunk, offset)
	if err != nil {
		t.Fatalf("resume err=%v", err)
	}
	if offset != len(payload) {
		t.Fatalf("offset after resume=%d want %d", offset, len(payload))
	}
	if !bytes.Equal(sink.data, payload) {
		t.Fatalf("sink data=%q want %q (prefix rewritten)", sink.data, payload)
	}
}

// TestExportResumesFromPartialWriteOffset locks in the end-to-end fix: after a
// failed attempt the checkpoint records the byte offset reached, and the retry
// continues from there instead of rewriting the whole chunk from the start.
func TestExportResumesFromPartialWriteOffset(t *testing.T) {
	records := []Record{{ID: "first", Payload: "a", CreatedAt: time.Unix(1, 0)}}
	encoded, err := EncodeRecord(records[0])
	if err != nil {
		t.Fatal(err)
	}
	plan, err := BuildPlan("batch-partial", records, len(encoded)+8)
	if err != nil {
		t.Fatalf("plan err=%v", err)
	}
	chunks, err := ChunkRecords(plan.Records, plan.MaxChunkBytes)
	if err != nil {
		t.Fatalf("chunks err=%v", err)
	}
	want := append([]byte(nil), chunks[0].Data...)

	checkpoints := NewMemoryCheckpoint()
	service := NewService(checkpoints)
	sink := &partialSink{failAfter: 3}

	// First attempt: 3 bytes written, then failure.
	if _, err := service.Export(context.Background(), plan, sink); err == nil {
		t.Fatal("expected first export attempt to fail")
	}
	progress := checkpoints.Load(plan.BatchID)
	if progress.Sequence != 0 || progress.Offset != 3 {
		t.Fatalf("checkpoint=%+v want {Sequence:0 Offset:3}", progress)
	}
	if got := len(sink.data); got != 3 {
		t.Fatalf("after failed attempt sink has %d bytes want 3", got)
	}

	// Retry: the confirmed prefix must not be rewritten, so the sink ends up
	// holding exactly one copy of the chunk data.
	receipt, err := service.Export(context.Background(), plan, sink)
	if err != nil {
		t.Fatalf("retry export err=%v", err)
	}
	if !receipt.Committed {
		t.Fatal("expected committed receipt on retry")
	}
	if !bytes.Equal(sink.data, want) {
		t.Fatalf("sink data=%q want %q (confirmed prefix rewritten)", sink.data, want)
	}
}
