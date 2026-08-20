package worker

import (
	"context"
	"time"

	"example.com/exportstream/internal/retry"
	"example.com/exportstream/internal/status"
)

type Handler func(context.Context, retry.Item) error
type Runner struct {
	Queue   *retry.Queue
	Tracker *status.Tracker
	Clock   func() time.Time
	Handler Handler
}

func (r *Runner) Run(ctx context.Context) int {
	if r.Clock == nil {
		r.Clock = time.Now
	}
	if r.Tracker == nil {
		r.Tracker = status.New()
	}
	count := 0
	for _, item := range r.Queue.Due(r.Clock()) {
		if err := ctx.Err(); err != nil {
			break
		}
		r.Tracker.Record(item.Key, "running", "attempt", r.Clock())
		if r.Handler != nil && r.Handler(ctx, item) != nil {
			r.Tracker.Record(item.Key, "failed", "handler", r.Clock())
			continue
		}
		r.Queue.Cancel(item.Key)
		r.Tracker.Record(item.Key, "succeeded", "ack", r.Clock())
		count++
	}
	return count
}
