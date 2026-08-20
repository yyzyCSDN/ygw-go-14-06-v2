package exportstream

import (
	"strings"
	"testing"
	"time"
)

func TestUTF8WireBudgetUsesEncodedBytes(t *testing.T) {
	record := Record{ID: "unicode", Payload: strings.Repeat("界", 6), CreatedAt: time.Unix(1, 0)}
	encoded, err := EncodeRecord(record)
	if err != nil {
		t.Fatal(err)
	}
	if len(encoded) <= 75 || len([]rune(string(encoded))) > 75 {
		t.Fatalf("fixture bytes=%d runes=%d", len(encoded), len([]rune(string(encoded))))
	}
	if _, err := ChunkRecords([]Record{record}, 75); err == nil {
		t.Fatal("expected byte-budget rejection")
	}
}
