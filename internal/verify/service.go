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

func (s *Service) Check(snapshot model.Snapshot, now time.Time) (model.VerificationReceipt, error) {
	if snapshot.ID == "" || len(snapshot.Chunks) == 0 || snapshot.State != model.StatePublished {
		return model.VerificationReceipt{}, model.ErrInvalidState
	}
	hash := sha256.Sum256([]byte(strings.Join(snapshot.Chunks, "|")))
	receipt := model.VerificationReceipt{SnapshotID: snapshot.ID, Digest: hex.EncodeToString(hash[:]), VerifiedAt: now, Checks: len(snapshot.Chunks), Version: snapshot.Version}
	s.receipts[snapshot.ID] = receipt
	return receipt, nil
}

func (s *Service) Receipt(id model.SnapshotID) (model.VerificationReceipt, error) {
	receipt, ok := s.receipts[id]
	if !ok {
		return model.VerificationReceipt{}, fmt.Errorf("%w: receipt", model.ErrNotFound)
	}
	return receipt, nil
}
