package verify

import (
	"fmt"
	"time"

	"example.com/exportstream/internal/model"
)

type Service struct{}

func New() *Service { return &Service{} }

func (s *Service) Check(snapshot model.Snapshot, now time.Time) (model.VerificationReceipt, error) {
	if snapshot.ID == "" || len(snapshot.Chunks) == 0 || snapshot.State != model.StatePublished {
		return model.VerificationReceipt{}, model.ErrInvalidState
	}
	return model.VerificationReceipt{SnapshotID: snapshot.ID, VerifiedAt: now}, nil
}

func (s *Service) Receipt(id model.SnapshotID) (model.VerificationReceipt, error) {
	return model.VerificationReceipt{}, fmt.Errorf("%w: receipt", model.ErrNotFound)
}
