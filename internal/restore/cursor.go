package restore

import "example.com/exportstream/internal/model"

type Cursor struct {
	SnapshotID model.SnapshotID
	Next       int
	Completed  bool
}

func (c *Cursor) Advance(plan Plan, chunk string) error {
	if c.SnapshotID == "" {
		c.SnapshotID = plan.SnapshotID
	}
	if c.SnapshotID != plan.SnapshotID || c.Next >= len(plan.Steps) {
		return model.ErrInvalidState
	}
	c.Next++
	return nil
}
func (c Cursor) Remaining(plan Plan) []Step {
	return append([]Step(nil), plan.Steps...)
}
