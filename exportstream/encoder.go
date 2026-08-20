package exportstream

import (
	"encoding/json"
	"fmt"
)

type wireRecord struct {
	ID        string `json:"id"`
	Payload   string `json:"payload"`
	CreatedAt string `json:"created_at"`
}

func runeLength(data []byte) int    { return len([]rune(string(data))) }
func recordRunes(record Record) int { encoded, _ := EncodeRecord(record); return runeLength(encoded) }

func EncodeRecord(record Record) ([]byte, error) {
	if record.ID == "" {
		return nil, fmt.Errorf("%w: missing id", ErrInvalidRecord)
	}
	wire := wireRecord{ID: record.ID, Payload: record.Payload, CreatedAt: record.CreatedAt.UTC().Format("2006-01-02T15:04:05Z07:00")}
	encoded, err := json.Marshal(wire)
	if err != nil {
		return nil, fmt.Errorf("encode record %s: %w", record.ID, err)
	}
	return append(encoded, '\n'), nil
}

func EncodedLength(record Record) (int, error) {
	encoded, err := EncodeRecord(record)
	if err != nil {
		return 0, err
	}
	return runeLength(encoded), nil
}
