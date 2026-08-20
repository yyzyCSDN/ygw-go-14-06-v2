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
	// MaxAttempts bounds how many attempts a retry item may consume. Items
	// that exceed the bound are cancelled instead of running again.
	MaxAttempts int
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
		if r.MaxAttempts > 0 && item.Attempt > r.MaxAttempts {
			r.Queue.Cancel(item.Key)
			r.Tracker.Record(item.Key, "failed", "max attempts", r.Clock())
			continue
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
