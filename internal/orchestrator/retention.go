package orchestrator

import (
	"example.com/exportstream/internal/model"
	"time"
)

func (s *Service) Retain(now time.Time) []model.SnapshotID {
	protected := map[model.SnapshotID]bool{}
	candidates := s.Catalog.RetentionCandidates(now, s.Retention.Keep, protected)
	expired := make([]model.SnapshotID, 0)
	for _, candidate := range candidates {
		if candidate.State == model.StateExpired {
			if s.Catalog.Transition(candidate.ID, model.StateExpired) == nil {
				expired = append(expired, candidate.ID)
			}
		}
	}
	return expired
}
