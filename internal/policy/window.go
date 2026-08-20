package policy

import "time"

type Window struct {
	Start time.Time
	End   time.Time
}

func (w Window) Valid() bool { return !w.Start.IsZero() && w.End.After(w.Start) }
func (w Window) Contains(value time.Time) bool {
	return w.Valid() && !value.Before(w.Start) && value.Before(w.End)
}
func (w Window) Duration() time.Duration {
	if !w.Valid() {
		return 0
	}
	return w.End.Sub(w.Start)
}
func (w Window) Split(parts int) []Window {
	if parts < 1 || !w.Valid() {
		return nil
	}
	step := w.Duration() / time.Duration(parts)
	result := make([]Window, parts)
	for i := range result {
		result[i] = Window{Start: w.Start.Add(step * time.Duration(i)), End: w.Start.Add(step * time.Duration(i+1))}
	}
	result[len(result)-1].End = w.End
	return result
}
