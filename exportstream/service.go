package exportstream

import (
	"context"
	"fmt"
)

type Service struct{ checkpoints *MemoryCheckpoint }

func NewService(checkpoints *MemoryCheckpoint) *Service {
	if checkpoints == nil {
		checkpoints = NewMemoryCheckpoint()
	}
	return &Service{checkpoints: checkpoints}
}

func (service *Service) ValidatePlanBudget(plan ExportPlan) error {
	for _, record := range plan.Records {
		size, err := EncodedLength(record)
		if err != nil {
			return err
		}
		if size > plan.MaxChunkBytes {
			return fmt.Errorf("%w: %s requires %d bytes", ErrRecordTooLarge, record.ID, size)
		}
	}
	return nil
}

func (service *Service) startOffset(chunks []Chunk, index int, progress Progress) int {
	if index == progress.Sequence {
		return progress.Offset
	}
	return 0
}

func (service *Service) Export(ctx context.Context, plan ExportPlan, sink StreamSink) (Receipt, error) {
	if err := service.ValidatePlanBudget(plan); err != nil {
		return Receipt{}, err
	}
	chunks, err := ChunkRecords(plan.Records, plan.MaxChunkBytes)
	if err != nil {
		return Receipt{}, err
	}
	if err := ValidateChunkSequence(chunks); err != nil {
		return Receipt{}, err
	}
	progress := service.checkpoints.Load(plan.BatchID)
	for index := progress.Sequence; index < len(chunks); index++ {
		offset := service.startOffset(chunks, index, progress)
		nextOffset, writeErr := WriteChunk(ctx, sink, chunks[index], offset)
		if writeErr != nil {
			_ = service.checkpoints.SaveProgress(plan.BatchID, Progress{Sequence: index, Offset: nextOffset})
			return Receipt{}, writeErr
		}
		if err := service.checkpoints.SaveProgress(plan.BatchID, Progress{Sequence: index + 1}); err != nil {
			return Receipt{}, err
		}
	}
	committed, err := Finalize(ctx, sink)
	if err != nil {
		return Receipt{}, err
	}
	if !committed {
		return Receipt{}, fmt.Errorf("export was not committed")
	}
	if err := service.checkpoints.Commit(ctx, plan.BatchID); err != nil {
		return Receipt{}, err
	}
	return BuildReceipt(plan, chunks)
}
