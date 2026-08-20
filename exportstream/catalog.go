package exportstream

import (
	"sort"
	"sync"
)

type MemoryCatalog struct {
	mu    sync.RWMutex
	plans map[string]ExportPlan
}

func NewMemoryCatalog() *MemoryCatalog { return &MemoryCatalog{plans: make(map[string]ExportPlan)} }
func (catalog *MemoryCatalog) Put(plan ExportPlan) {
	catalog.mu.Lock()
	catalog.plans[plan.BatchID] = clonePlan(plan)
	catalog.mu.Unlock()
}
func (catalog *MemoryCatalog) Get(batchID string) (ExportPlan, bool) {
	catalog.mu.RLock()
	plan, found := catalog.plans[batchID]
	catalog.mu.RUnlock()
	return clonePlan(plan), found
}
func (catalog *MemoryCatalog) IDs() []string {
	catalog.mu.RLock()
	ids := make([]string, 0, len(catalog.plans))
	for id := range catalog.plans {
		ids = append(ids, id)
	}
	catalog.mu.RUnlock()
	sort.Strings(ids)
	return ids
}
func clonePlan(plan ExportPlan) ExportPlan {
	plan.Records = append([]Record(nil), plan.Records...)
	return plan
}
