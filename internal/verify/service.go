package verify

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"example.com/exportstream/internal/model"
)

type Service struct {
	receipts map[model.SnapshotID]model.VerificationReceipt
}

func New() *Service { return &Service{receipts: map[model.SnapshotID]model.VerificationReceipt{}} }

// Check validates that the snapshot may be verified and computes its receipt.
// Only a published snapshot is eligible: a snapshot that is still staged (or
// already verified) must be rejected so the publish step cannot be skipped.
// Check does not persist the receipt; Record commits it once the state machine
// has accepted the published -> verified transition, so a failed transition
// leaves no stale receipt behind.
func (s *Service) Check(snapshot model.Snapshot, now time.Time) (model.VerificationReceipt, error) {
	if snapshot.ID == "" || len(snapshot.Chunks) == 0 {
		return model.VerificationReceipt{}, model.ErrInvalidState
	}
	if snapshot.State != model.StatePublished {
		return model.VerificationReceipt{}, fmt.Errorf("%w: snapshot %s not published (state=%s)", model.ErrInvalidState, snapshot.ID, snapshot.State)
	}
	hash := sha256.Sum256([]byte(strings.Join(snapshot.Chunks, "|")))
	return model.VerificationReceipt{SnapshotID: snapshot.ID, Digest: hex.EncodeToString(hash[:]), VerifiedAt: now, Checks: len(snapshot.Chunks), Version: snapshot.Version}, nil
}

func (s *Service) Record(receipt model.VerificationReceipt) {
	s.receipts[receipt.SnapshotID] = receipt
}

func (s *Service) Receipt(id model.SnapshotID) (model.VerificationReceipt, error) {
	receipt, ok := s.receipts[id]
	if !ok {
		return model.VerificationReceipt{}, fmt.Errorf("%w: receipt", model.ErrNotFound)
	}
	return receipt, nil
}
