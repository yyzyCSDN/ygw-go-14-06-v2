package retry

import (
	"testing"
	"time"
)

func TestCancelledRetryIsNotResurrected(t *testing.T) {
	now := time.Unix(100, 0).UTC()
	queue := New()
	queue.Enqueue("job", now)
	if !queue.Cancel("job") {
		t.Fatal("expected cancel to succeed")
	}
	if _, ok := queue.Reschedule("job", now.Add(time.Second)); ok {
		t.Fatal("cancelled item resurrected")
	}
}
