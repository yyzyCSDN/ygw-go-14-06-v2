package status

import (
	"sync"
	"time"
)

type Event struct {
	Name   string
	State  string
	At     time.Time
	Detail string
}
type Tracker struct {
	mu     sync.RWMutex
	events map[string][]Event
}

func New() *Tracker { return &Tracker{events: map[string][]Event{}} }
func (t *Tracker) Record(key, state, detail string, at time.Time) Event {
	t.mu.Lock()
	defer t.mu.Unlock()
	event := Event{Name: key, State: state, Detail: detail, At: at}
	t.events[key] = append(t.events[key], event)
	return event
}
func (t *Tracker) Latest(key string) (Event, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	events := t.events[key]
	if len(events) == 0 {
		return Event{}, false
	}
	return events[len(events)-1], true
}
func (t *Tracker) History(key string) []Event {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return append([]Event(nil), t.events[key]...)
}
func (t *Tracker) Count(state string) int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	count := 0
	for _, events := range t.events {
		if len(events) > 0 && events[len(events)-1].State == state {
			count++
		}
	}
	return count
}
