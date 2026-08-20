package exportstream

import (
	"context"
	"testing"
	"time"
)

func TestDomainRecordLabel(t *testing.T) {
	if (ExportRecord{ID: "sample"}).Label() != "sample" {
		t.Fatal("label")
	}
}

type testSink struct{ data []byte }

func (sink *testSink) Write(_ context.Context, data []byte) (int, error) {
	sink.data = append(sink.data, data...)
	return len(data), nil
}

func (sink *testSink) Finish(context.Context) error { return nil }

func TestPlanExportAndRetrySchedule(t *testing.T) {
	records := []Record{{ID: "second", Payload: "b", CreatedAt: time.Unix(2, 0)}, {ID: "first", Payload: "a", CreatedAt: time.Unix(1, 0)}}
	encoded, err := EncodeRecord(records[0])
	if err != nil {
		t.Fatal(err)
	}
	plan, err := BuildPlan("batch-public", records, len(encoded)+8)
	if err != nil || plan.Records[0].ID != "first" {
		t.Fatalf("plan=%+v err=%v", plan, err)
	}
	sink := &testSink{}
	receipt, err := NewService(nil).Export(context.Background(), plan, sink)
	if err != nil || !receipt.Committed || receipt.RecordCount != 2 || len(sink.data) == 0 {
		t.Fatalf("receipt=%+v bytes=%d err=%v", receipt, len(sink.data), err)
	}
	schedule := BuildRetrySchedule(time.Unix(10, 0), RetryConfig{MaxAttempts: 2, BackoffMillis: 100})
	if len(schedule) != 2 {
		t.Fatalf("schedule=%v", schedule)
	}
}
