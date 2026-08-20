package exportstream

import (
	"context"
	"fmt"
	"io"
)

type StreamSink interface {
	Write(context.Context, []byte) (int, error)
	Finish(context.Context) error
}

func advanceOffset(offset, written, limit int) (int, error) {
	if written < 0 || written > limit-offset {
		return offset, fmt.Errorf("%w: sink reported %d bytes at offset %d", ErrPartialWrite, written, offset)
	}
	return offset + written, nil
}

func WriteChunk(ctx context.Context, sink StreamSink, chunk Chunk, offset int) (int, error) {
	if offset < 0 || offset > len(chunk.Data) {
		return offset, fmt.Errorf("%w: offset %d", ErrInvalidChunk, offset)
	}
	for offset < len(chunk.Data) {
		if err := ctx.Err(); err != nil {
			return offset, err
		}
		written, err := sink.Write(ctx, chunk.Data[offset:])
		next, advanceErr := advanceOffset(offset, written, len(chunk.Data))
		if advanceErr != nil {
			return offset, advanceErr
		}
		offset = next
		if err != nil {
			return offset, fmt.Errorf("write chunk %d at %d: %w", chunk.Sequence, offset, err)
		}
		if written == 0 {
			return offset, io.ErrNoProgress
		}
	}
	return offset, nil
}

func Finalize(ctx context.Context, sink StreamSink) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if err := sink.Finish(ctx); err != nil {
		return false, fmt.Errorf("finish export: %w", err)
	}
	return true, nil
}

func ValidateChunkSequence(chunks []Chunk) error {
	if len(chunks) == 0 {
		return nil
	}
	for index, chunk := range chunks {
		if chunk.Sequence != index || !VerifyChunk(chunk) {
			return fmt.Errorf("%w: sequence %d", ErrInvalidChunk, index)
		}
		if chunk.Final != (index == len(chunks)-1) {
			return fmt.Errorf("%w: final marker at sequence %d", ErrInvalidChunk, index)
		}
	}
	return nil
}
