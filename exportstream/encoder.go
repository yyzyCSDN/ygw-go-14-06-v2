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

// WireBytes reports the exact number of bytes a wire representation occupies.
// Every layer that enforces chunk budgets must measure encoded bytes, not
// Unicode code points, so records containing multi-byte runes cannot slip
// past the configured limit.
func WireBytes(data []byte) int { return len(data) }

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
	return WireBytes(encoded), nil
}
