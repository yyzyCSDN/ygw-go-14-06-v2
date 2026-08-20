package planner

import (
	"sort"
	"time"

	"example.com/exportstream/internal/model"
)

type Input struct {
	ID        model.SnapshotID
	Batch     string
	Chunks    []string
	Priority  int
	CreatedAt time.Time
}
type Plan struct {
	Inputs      []Input
	GeneratedAt time.Time
	TotalChunks int
}

func Build(inputs []Input, now time.Time) Plan {
	ordered := append([]Input(nil), inputs...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Priority == ordered[j].Priority {
			return ordered[i].CreatedAt.Before(ordered[j].CreatedAt)
		}
		return ordered[i].Priority > ordered[j].Priority
	})
	total := 0
	for _, input := range ordered {
		total += len(input.Chunks)
	}
	return Plan{Inputs: ordered, GeneratedAt: now, TotalChunks: total}
}
func (p Plan) IDs() []model.SnapshotID {
	ids := make([]model.SnapshotID, len(p.Inputs))
	for i, input := range p.Inputs {
		ids[i] = input.ID
	}
	return ids
}
func (p Plan) Window(start, end int) []Input {
	if start < 0 {
		start = 0
	}
	if end > len(p.Inputs) {
		end = len(p.Inputs)
	}
	if start >= end {
		return nil
	}
	return append([]Input(nil), p.Inputs[start:end]...)
}
