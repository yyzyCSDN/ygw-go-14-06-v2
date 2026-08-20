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
	if c.SnapshotID != plan.SnapshotID {
		return model.ErrInvalidState
	}
	if c.Completed || c.Next >= len(plan.Steps) {
		return model.ErrAlreadyApplied
	}
	// The cursor is the gatekeeper for planned order: a chunk may only land at
	// its expected position. Anything out of sequence is rejected outright so a
	// late-arriving chunk can never leapfrog an earlier one.
	if chunk != plan.Steps[c.Next].Chunk {
		return model.ErrSequenceGap
	}
	c.Next++
	if c.Next == len(plan.Steps) {
		c.Completed = true
	}
	return nil
}
// Remaining reports the plan steps that have not yet been applied. Once the
// cursor reaches the end of the plan it reports an empty slice, so a fully
// restored plan never shows outstanding work.
func (c Cursor) Remaining(plan Plan) []Step {
	if c.Next >= len(plan.Steps) {
		return nil
	}
	return append([]Step(nil), plan.Steps[c.Next:]...)
}
