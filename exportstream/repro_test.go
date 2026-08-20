package exportstream

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"
)

// TestChunkRecordsRejectsOversizedByteRecord guards the chunk-budget bug: a
// record with multi-byte (Chinese) content whose ENCODED BYTE length exceeds
// the budget, but whose RUNE count stays under it, used to slip through the
// rune-based check and produce an oversized chunk. It must now be rejected.
func TestChunkRecordsRejectsOversizedByteRecord(t *testing.T) {
	// 6 Chinese chars -> 18 UTF-8 bytes but only 6 runes. With the ASCII JSON
	// envelope this yields ~83 bytes / ~71 runes, so a 75-byte budget is
	// exceeded in bytes but not in runes.
	payload := strings.Repeat("中", 6)
	record := Record{ID: "rec-zh", Payload: payload, CreatedAt: time.Unix(1, 0)}

	encoded, err := EncodeRecord(record)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if runeCount := len([]rune(string(encoded))); runeCount > 75 {
		t.Fatalf("setup invariant failed: rune count %d not under budget", runeCount)
	}
	if len(encoded) <= 75 {
		t.Fatalf("setup invariant failed: encoded %d bytes not over budget", len(encoded))
	}

	chunks, err := ChunkRecords([]Record{record}, 75)
	if !errors.Is(err, ErrRecordTooLarge) {
		t.Fatalf("expected ErrRecordTooLarge for %d-byte record under 75-byte budget, got chunks=%v err=%v", len(encoded), chunks, err)
	}
	if len(chunks) != 0 {
		t.Fatalf("expected no chunks for oversized record, got %d", len(chunks))
	}
}

// TestChunkRecordsSplitsByEncodedBytes ensures accumulation and splitting are
// driven by encoded byte length: every emitted chunk stays within the budget
// and no record is lost or reordered.
func TestChunkRecordsSplitsByEncodedBytes(t *testing.T) {
	records := []Record{
		{ID: "a", Payload: "x", CreatedAt: time.Unix(1, 0)},
		{ID: "b", Payload: "y", CreatedAt: time.Unix(2, 0)},
	}
	var want bytes.Buffer
	for _, r := range records {
		enc, err := EncodeRecord(r)
		if err != nil {
			t.Fatal(err)
		}
		want.Write(enc)
	}
	// Budget that fits each record alone but not both together.
	one, _ := EncodeRecord(records[0])
	budget := len(one) + 1

	chunks, err := ChunkRecords(records, budget)
	if err != nil {
		t.Fatalf("ChunkRecords: %v", err)
	}
	var got bytes.Buffer
	for i, c := range chunks {
		if len(c.Data) > budget {
			t.Errorf("chunk %d is %d bytes > budget %d", i, len(c.Data), budget)
		}
		got.Write(c.Data)
	}
	if !bytes.Equal(got.Bytes(), want.Bytes()) {
		t.Errorf("data mismatch: got %q want %q", got.Bytes(), want.Bytes())
	}
	if len(chunks) != 2 {
		t.Errorf("expected 2 chunks, got %d", len(chunks))
	}
}

// TestChunkRecordsAllowsRecordExactlyAtBudget checks the boundary: a record
// whose encoded byte length equals the budget is permitted (check is strict >).
func TestChunkRecordsAllowsRecordExactlyAtBudget(t *testing.T) {
	record := Record{ID: "a", Payload: "x", CreatedAt: time.Unix(1, 0)}
	encoded, _ := EncodeRecord(record)
	budget := len(encoded) // exactly at budget

	chunks, err := ChunkRecords([]Record{record}, budget)
	if err != nil {
		t.Fatalf("expected record at exact budget to be allowed, got err=%v", err)
	}
	if len(chunks) != 1 || len(chunks[0].Data) != budget {
		t.Errorf("expected one %d-byte chunk, got %+v", budget, chunks)
	}
}

// TestValidatePlanBudgetUsesEncodedBytes ensures the pre-flight budget check
// also measures encoded bytes, not runes.
func TestValidatePlanBudgetUsesEncodedBytes(t *testing.T) {
	payload := strings.Repeat("中", 6) // bytes > 75, runes < 75
	record := Record{ID: "rec-zh", Payload: payload, CreatedAt: time.Unix(1, 0)}
	plan := ExportPlan{BatchID: "b", Records: []Record{record}, MaxChunkBytes: 75}

	if err := NewService(nil).ValidatePlanBudget(plan); !errors.Is(err, ErrRecordTooLarge) {
		t.Errorf("expected ErrRecordTooLarge, got %v", err)
	}
}
