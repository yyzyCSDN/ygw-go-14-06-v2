package main

import (
	"context"
	"fmt"
	"time"

	"example.com/exportstream/exportstream"
)

type memorySink struct{ data []byte }

func (sink *memorySink) Write(_ context.Context, data []byte) (int, error) {
	sink.data = append(sink.data, data...)
	return len(data), nil
}
func (sink *memorySink) Finish(context.Context) error { return nil }

func main() {
	records := []exportstream.Record{{ID: "event-1", Payload: "ready", CreatedAt: time.Unix(1, 0)}}
	encoded, _ := exportstream.EncodeRecord(records[0])
	plan, _ := exportstream.BuildPlan("demo", records, len(encoded)+8)
	sink := &memorySink{}
	receipt, err := exportstream.NewService(nil).Export(context.Background(), plan, sink)
	fmt.Printf("batch=%s records=%d chunks=%d bytes=%d committed=%v err=%v\n", receipt.BatchID, receipt.RecordCount, receipt.ChunkCount, len(sink.data), receipt.Committed, err)
}
