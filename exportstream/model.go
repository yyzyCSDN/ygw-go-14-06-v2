package exportstream

import (
	"errors"
	"time"
)

var (
	ErrInvalidRecord  = errors.New("invalid export record")
	ErrInvalidPlan    = errors.New("invalid export plan")
	ErrRecordTooLarge = errors.New("record exceeds chunk budget")
	ErrInvalidChunk   = errors.New("invalid export chunk")
	ErrPartialWrite   = errors.New("partial export write")
)

type Record struct {
	ID, Payload string
	CreatedAt   time.Time
}
type ExportPlan struct {
	BatchID       string
	Records       []Record
	MaxChunkBytes int
}
type Chunk struct {
	Sequence int
	Data     []byte
	Final    bool
	Digest   string
}
type Receipt struct {
	BatchID                        string
	RecordCount, ChunkCount, Bytes int
	Digest                         string
	Committed                      bool
}
type Progress struct{ Sequence, Offset int }
type RetryConfig struct{ MaxAttempts, BackoffMillis int }

func (config RetryConfig) BaseDelay() time.Duration {
	if config.BackoffMillis <= 0 {
		return 0
	}
	return time.Duration(config.BackoffMillis) * time.Millisecond
}
