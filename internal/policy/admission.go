package policy

import (
	"example.com/exportstream/internal/model"
	"fmt"
)

type Admission struct {
	MaxChunks       int
	RequireMetadata bool
}

func (a Admission) Check(snapshot model.Snapshot) error {
	if snapshot.ID == "" || snapshot.BatchID == "" {
		return model.ErrInvalidState
	}
	if a.MaxChunks > 0 && len(snapshot.Chunks) > a.MaxChunks {
		return fmt.Errorf("too many chunks")
	}
	if a.RequireMetadata && len(snapshot.Metadata) == 0 {
		return fmt.Errorf("metadata required")
	}
	return nil
}
func (a Admission) Score(snapshot model.Snapshot) int {
	score := len(snapshot.Chunks) * 10
	if len(snapshot.Metadata) > 0 {
		score += len(snapshot.Metadata)
	}
	if snapshot.State == model.StateVerified {
		score += 100
	}
	return score
}
