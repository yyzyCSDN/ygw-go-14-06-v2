package metrics

import (
	"sort"
	"sync"
	"time"
)

type Histogram struct {
	mu      sync.RWMutex
	samples map[string][]time.Duration
}

func NewHistogram() *Histogram { return &Histogram{samples: map[string][]time.Duration{}} }
func (h *Histogram) Observe(name string, value time.Duration) {
	h.mu.Lock()
	h.samples[name] = append(h.samples[name], value)
	h.mu.Unlock()
}
func (h *Histogram) Quantile(name string, quantile float64) time.Duration {
	h.mu.RLock()
	values := append([]time.Duration(nil), h.samples[name]...)
	h.mu.RUnlock()
	if len(values) == 0 {
		return 0
	}
	if quantile < 0 {
		quantile = 0
	}
	if quantile > 1 {
		quantile = 1
	}
	sort.Slice(values, func(i, j int) bool { return values[i] < values[j] })
	index := int(float64(len(values)-1) * quantile)
	return values[index]
}
func (h *Histogram) Count(name string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.samples[name])
}
func (h *Histogram) Names() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	names := make([]string, 0, len(h.samples))
	for name := range h.samples {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
