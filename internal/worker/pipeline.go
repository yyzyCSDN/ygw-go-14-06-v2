package worker

import (
	"context"
	"time"

	"example.com/exportstream/internal/retry"
)

type Pipeline struct {
	Runner *Runner
	Queue  *retry.Queue
}

func NewPipeline(clock func() time.Time) *Pipeline {
	queue := retry.New()
	return &Pipeline{Queue: queue, Runner: &Runner{Queue: queue, Clock: clock, MaxAttempts: 3}}
}
func (p *Pipeline) Submit(key string, due time.Time) retry.Item { return p.Queue.Enqueue(key, due) }
func (p *Pipeline) Drain(ctx context.Context) int               { return p.Runner.Run(ctx) }
