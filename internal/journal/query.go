package journal

import (
	"example.com/exportstream/internal/model"
	"sort"
)

func BySnapshot(entries []model.Operation, id model.SnapshotID) []model.Operation {
	result := make([]model.Operation, 0)
	for _, entry := range entries {
		if entry.SnapshotID == id {
			result = append(result, entry.Clone())
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Sequence < result[j].Sequence })
	return result
}
func Kinds(entries []model.Operation) map[string]int {
	result := map[string]int{}
	for _, entry := range entries {
		result[entry.Kind]++
	}
	return result
}
