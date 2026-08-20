package planner

import "example.com/exportstream/internal/model"

type Dependency struct {
	Before model.SnapshotID
	After  model.SnapshotID
}

func Topological(inputs []Input, dependencies []Dependency) []Input {
	byID := map[model.SnapshotID]Input{}
	for _, input := range inputs {
		byID[input.ID] = input
	}
	result := make([]Input, 0, len(inputs))
	used := map[model.SnapshotID]bool{}
	for len(result) < len(inputs) {
		progress := false
		for _, input := range inputs {
			if used[input.ID] {
				continue
			}
			ready := true
			for _, dependency := range dependencies {
				if dependency.After == input.ID && !used[dependency.Before] {
					ready = false
				}
			}
			if ready {
				used[input.ID] = true
				result = append(result, input)
				progress = true
			}
		}
		if !progress {
			break
		}
	}
	return result
}
