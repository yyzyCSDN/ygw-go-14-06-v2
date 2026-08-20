package catalog

import (
	"sort"
	"time"

	"example.com/exportstream/internal/model"
)

type RetentionView struct {
	ID        model.SnapshotID
	State     model.SnapshotState
	CreatedAt time.Time
	Protected bool
}

func (s *Store) RetentionCandidates(now time.Time, keep int, protected map[model.SnapshotID]bool) []RetentionView {
	if keep < 0 {
		keep = 0
	}
	ids := s.IDs()
	views := make([]RetentionView, 0, len(ids))
	for _, id := range ids {
		snapshot, err := s.Get(id)
		if err != nil {
			continue
		}
		views = append(views, RetentionView{ID: id, State: snapshot.State, CreatedAt: snapshot.CreatedAt, Protected: protected[id] || snapshot.State == model.StateRetained})
	}
	sort.Slice(views, func(i, j int) bool { return views[i].CreatedAt.After(views[j].CreatedAt) })
	for index := range views {
		if index >= keep && !views[index].Protected && views[index].CreatedAt.Before(now) {
			views[index].State = model.StateExpired
		}
	}
	return views
}
