package catalog

import (
	"example.com/exportstream/internal/model"
	"strings"
)

func (s *Store) FindByMetadata(key, value string) []model.Snapshot {
	result := make([]model.Snapshot, 0)
	for _, id := range s.IDs() {
		snapshot, err := s.Get(id)
		if err == nil && snapshot.Metadata[key] == value {
			result = append(result, snapshot)
		}
	}
	return result
}
func NormalizeBatch(batch string) string { return strings.TrimSpace(strings.ToLower(batch)) }
func (s *Store) BatchIDs() []string {
	result := make([]string, 0)
	for _, id := range s.IDs() {
		snapshot, err := s.Get(id)
		if err == nil {
			result = append(result, NormalizeBatch(snapshot.BatchID))
		}
	}
	return result
}
