package status

import "fmt"

var allowed = map[string]map[string]bool{"new": {"queued": true, "failed": true}, "queued": {"running": true, "failed": true}, "running": {"succeeded": true, "failed": true, "cancelled": true}, "failed": {"queued": true}, "succeeded": {}, "cancelled": {}}

func Can(from, to string) bool { return allowed[from][to] }
func Require(from, to string) error {
	if !Can(from, to) {
		return fmt.Errorf("invalid status transition %s -> %s", from, to)
	}
	return nil
}
