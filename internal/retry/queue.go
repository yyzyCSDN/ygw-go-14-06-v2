package retry

import (
	"sort"
	"sync"
	"time"
)

type Item struct {
	Key        string
	Attempt    int
	Due        time.Time
	Cancelled  bool
	Generation uint64
}
type Queue struct {
	mu          sync.Mutex
	items       map[string]Item
	generations map[string]uint64
}

func New() *Queue { return &Queue{items: map[string]Item{}, generations: map[string]uint64{}} }

func (q *Queue) Enqueue(key string, due time.Time) Item {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.generations[key]++
	item := Item{Key: key, Attempt: 1, Due: due, Generation: q.generations[key]}
	q.items[key] = item
	return item
}
func (q *Queue) Reschedule(key string, due time.Time) (Item, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	current, ok := q.items[key]
	if !ok || current.Cancelled {
		return Item{}, false
	}
	current.Attempt++
	current.Due = due
	q.items[key] = current
	return current, true
}
func (q *Queue) Cancel(key string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	current, ok := q.items[key]
	if !ok {
		return false
	}
	current.Cancelled = true
	q.items[key] = current
	return true
}
func (q *Queue) Due(now time.Time) []Item {
	q.mu.Lock()
	defer q.mu.Unlock()
	result := make([]Item, 0)
	for _, item := range q.items {
		if !item.Cancelled && !item.Due.After(now) {
			result = append(result, item)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Due.Before(result[j].Due) })
	return result
}
func (q *Queue) Snapshot() []Item {
	q.mu.Lock()
	defer q.mu.Unlock()
	result := make([]Item, 0, len(q.items))
	for _, item := range q.items {
		result = append(result, item)
	}
	return result
}
