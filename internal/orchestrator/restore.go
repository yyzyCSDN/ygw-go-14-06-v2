package orchestrator

import (
	"context"
	"time"

	"example.com/exportstream/internal/model"
	"example.com/exportstream/internal/restore"
)

type RestoreResult struct {
	Plan      restore.Plan
	Cursor    restore.Cursor
	Completed bool
}

func (s *Service) BeginRestore(ctx context.Context, id model.SnapshotID, target string) (restore.Plan, error) {
	if err := ctx.Err(); err != nil {
		return restore.Plan{}, err
	}
	snapshot, err := s.Catalog.Get(id)
	if err != nil {
		return restore.Plan{}, err
	}
	return restore.Build(snapshot, target)
}
func (s *Service) Restore(ctx context.Context, plan restore.Plan) (RestoreResult, error) {
	if err := plan.Validate(); err != nil {
		return RestoreResult{}, err
	}
	cursor := restore.Cursor{SnapshotID: plan.SnapshotID}
	leaseValue, err := s.Leases.Acquire(model.LeaseID("restore-"+string(plan.SnapshotID)), plan.CreatedFor, 5*time.Minute)
	if err != nil {
		return RestoreResult{}, err
	}
	defer s.Leases.Release(leaseValue.ID, plan.CreatedFor, leaseValue.Epoch)
	for _, step := range plan.Steps {
		if err := ctx.Err(); err != nil {
			return RestoreResult{Plan: plan, Cursor: cursor}, err
		}
		if err := cursor.Advance(plan, step.Chunk); err != nil {
			return RestoreResult{Plan: plan, Cursor: cursor}, err
		}
	}
	_, err = s.Journal.Append(model.Operation{ID: journalID(plan.SnapshotID), Kind: "restore", SnapshotID: plan.SnapshotID, At: s.Clock.Now()})
	if err != nil {
		return RestoreResult{}, err
	}
	s.Audit.Append("restored", plan.SnapshotID)
	return RestoreResult{Plan: plan, Cursor: cursor, Completed: cursor.Completed}, nil
}
func journalID(id model.SnapshotID) model.OperationID {
	return model.OperationID("restore-" + string(id))
}
