package exportstream

import (
	"fmt"
	"time"
)

func BuildReceipt(plan ExportPlan, chunks []Chunk) (Receipt, error) {
	if len(chunks) > 0 && !ReceiptComplete(chunks) {
		return Receipt{}, fmt.Errorf("%w: incomplete chunk sequence", ErrInvalidChunk)
	}
	receipt := Receipt{BatchID: plan.BatchID, RecordCount: len(plan.Records), ChunkCount: len(chunks), Digest: BatchDigest(chunks), Committed: true}
	for _, chunk := range chunks {
		receipt.Bytes += len(chunk.Data)
	}
	if plan.BatchID == "" {
		return Receipt{}, fmt.Errorf("%w: missing batch id", ErrInvalidPlan)
	}
	return receipt, nil
}

func ReceiptComplete(chunks []Chunk) bool {
	return len(chunks) > 0 && chunks[len(chunks)-1].Final && ValidateChunkSequence(chunks) == nil
}

func RetryAfterMillis(config RetryConfig, attempt int) int {
	if attempt < 1 {
		attempt = 1
	}
	return int((config.BaseDelay() * time.Duration(attempt)) / time.Millisecond)
}
