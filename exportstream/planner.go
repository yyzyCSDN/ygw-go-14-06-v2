package exportstream

import (
	"fmt"
	"sort"
	"time"
)

func BuildPlan(batchID string, records []Record, maxChunkBytes int) (ExportPlan, error) {
	if batchID == "" || maxChunkBytes < 1 {
		return ExportPlan{}, fmt.Errorf("%w: batch id and chunk budget are required", ErrInvalidPlan)
	}
	ordered := append([]Record(nil), records...)
	for _, record := range ordered {
		if record.ID == "" {
			return ExportPlan{}, fmt.Errorf("%w: missing record id", ErrInvalidRecord)
		}
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].CreatedAt.Equal(ordered[j].CreatedAt) {
			return ordered[i].ID < ordered[j].ID
		}
		return ordered[i].CreatedAt.Before(ordered[j].CreatedAt)
	})
	return ExportPlan{BatchID: batchID, Records: ordered, MaxChunkBytes: maxChunkBytes}, nil
}

func RecordsBefore(records []Record, cutoff time.Time) []Record {
	selected := make([]Record, 0)
	for _, record := range records {
		if !record.CreatedAt.After(cutoff) {
			selected = append(selected, record)
		}
	}
	return selected
}
