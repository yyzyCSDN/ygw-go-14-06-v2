package checkpoint

import (
	"fmt"
	"time"
)

var order = map[string]int{"planned": 1, "staged": 2, "published": 3, "verified": 4, "restoring": 5, "complete": 6}

func ValidTransition(from, to string) bool {
	return order[to] == order[from]+1 || (from == "verified" && to == "complete")
}
func Transition(record Record, next string, cursor int, now time.Time) (Record, error) {
	if !ValidTransition(record.Stage, next) {
		return Record{}, fmt.Errorf("invalid checkpoint transition %s -> %s", record.Stage, next)
	}
	return Record{SnapshotID: record.SnapshotID, Stage: next, Version: record.Version + 1, Cursor: cursor, UpdatedAt: now}, nil
}
