package metrics

import "sync"

type Counter struct {
	mu     sync.RWMutex
	values map[string]int64
}

func New() *Counter                             { return &Counter{values: map[string]int64{}} }
func (c *Counter) Add(name string, delta int64) { c.mu.Lock(); c.values[name] += delta; c.mu.Unlock() }
func (c *Counter) Inc(name string)              { c.Add(name, 1) }
func (c *Counter) Get(name string) int64        { c.mu.RLock(); defer c.mu.RUnlock(); return c.values[name] }
func (c *Counter) Snapshot() map[string]int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := map[string]int64{}
	for k, v := range c.values {
		result[k] = v
	}
	return result
}
func (c *Counter) Merge(other map[string]int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, v := range other {
		c.values[k] += v
	}
}
