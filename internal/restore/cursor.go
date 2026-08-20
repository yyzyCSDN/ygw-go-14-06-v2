package restore

import "example.com/exportstream/internal/model"

type Cursor struct {
	SnapshotID model.SnapshotID
	Next       int
	Completed  bool
}

func (c *Cursor) Advance(plan Plan, chunk string) error {
	if err := plan.Validate(); err != nil {
		return err
	}
	if c.SnapshotID == "" {
		c.SnapshotID = plan.SnapshotID
	}
	if c.SnapshotID != plan.SnapshotID || c.Next >= len(plan.Steps) {
		return model.ErrInvalidState
	}
	if plan.Steps[c.Next].Chunk != chunk {
		return model.ErrSequenceGap
	}
	c.Next++
	c.Completed = c.Next == len(plan.Steps)
	return nil
}
func (c Cursor) Remaining(plan Plan) []Step {
	if c.Next >= len(plan.Steps) {
		return nil
	}
	return append([]Step(nil), plan.Steps[c.Next:]...)
}
