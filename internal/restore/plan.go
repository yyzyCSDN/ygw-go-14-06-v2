package restore

import (
	"example.com/exportstream/internal/model"
	"fmt"
)

type Step struct {
	Sequence int
	Chunk    string
	Required bool
}
type Plan struct {
	SnapshotID model.SnapshotID
	Steps      []Step
	CreatedFor string
}

func Build(snapshot model.Snapshot, target string) (Plan, error) {
	if snapshot.ID == "" || target == "" {
		return Plan{}, model.ErrInvalidState
	}
	steps := make([]Step, len(snapshot.Chunks))
	for i, chunk := range snapshot.Chunks {
		steps[i] = Step{Sequence: i, Chunk: chunk, Required: true}
	}
	return Plan{SnapshotID: snapshot.ID, Steps: steps, CreatedFor: target}, nil
}
func (p Plan) Validate() error {
	for i, step := range p.Steps {
		if step.Sequence != i || step.Chunk == "" {
			return fmt.Errorf("%w: restore step %d", model.ErrInvalidState, i)
		}
	}
	return nil
}
