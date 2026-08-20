package retry

import "time"

type Worker struct {
	queue *Queue
	now   func() time.Time
}

func NewWorker(queue *Queue, now func() time.Time) *Worker {
	if now == nil {
		now = time.Now
	}
	return &Worker{queue: queue, now: now}
}
func (w *Worker) Poll() []Item        { return w.queue.Due(w.now()) }
func (w *Worker) Ack(key string) bool { return w.queue.Cancel(key) }
func (w *Worker) Fail(key string, delay time.Duration) (Item, bool) {
	return w.queue.Reschedule(key, w.now().Add(delay))
}
