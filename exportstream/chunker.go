package exportstream

import "fmt"

func ChunkRecords(records []Record, maxBytes int) ([]Chunk, error) {
	if maxBytes < 1 {
		return nil, fmt.Errorf("%w: non-positive chunk budget", ErrInvalidPlan)
	}
	chunks := make([]Chunk, 0)
	current := make([]byte, 0, maxBytes)
	flush := func() {
		if len(current) == 0 {
			return
		}
		data := append([]byte(nil), current...)
		chunks = append(chunks, Chunk{Sequence: len(chunks), Data: data, Digest: Digest(data)})
		current = current[:0]
	}
	for _, record := range records {
		encoded, err := EncodeRecord(record)
		if err != nil {
			return nil, err
		}
		if WireBytes(encoded) > maxBytes {
			return nil, fmt.Errorf("%w: %s requires %d bytes", ErrRecordTooLarge, record.ID, len(encoded))
		}
		if WireBytes(current)+WireBytes(encoded) > maxBytes {
			flush()
		}
		current = append(current, encoded...)
	}
	flush()
	if len(chunks) > 0 {
		chunks[len(chunks)-1].Final = true
	}
	return chunks, nil
}

func ChunkPayload(payload []byte, maxBytes int) ([]Chunk, error) {
	if maxBytes < 1 {
		return nil, fmt.Errorf("%w: non-positive chunk budget", ErrInvalidPlan)
	}
	chunks := make([]Chunk, 0, (len(payload)+maxBytes-1)/maxBytes)
	for start := 0; start < len(payload); start += maxBytes {
		end := start + maxBytes
		if end > len(payload) {
			end = len(payload)
		}
		data := append([]byte(nil), payload[start:end]...)
		chunks = append(chunks, Chunk{Sequence: len(chunks), Data: data, Final: end == len(payload), Digest: Digest(data)})
	}
	return chunks, nil
}
