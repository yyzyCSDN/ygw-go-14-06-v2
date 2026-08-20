package reporter

import (
	"fmt"
	"sort"

	"example.com/exportstream/internal/audit"
	"example.com/exportstream/internal/model"
)

type Summary struct {
	Snapshots int
	Verified  int
	Audits    int
	IDs       []model.SnapshotID
}

func Build(ids []model.SnapshotID, verified int, events []audit.Event) Summary {
	copyIDs := append([]model.SnapshotID(nil), ids...)
	sort.Slice(copyIDs, func(i, j int) bool { return copyIDs[i] < copyIDs[j] })
	return Summary{Snapshots: len(copyIDs), Verified: verified, Audits: len(events), IDs: copyIDs}
}
func (s Summary) String() string {
	return fmt.Sprintf("snapshots=%d verified=%d audits=%d ids=%v", s.Snapshots, s.Verified, s.Audits, s.IDs)
}
