package manifest

import "example.com/exportstream/internal/model"

type Store struct {
	versions map[model.SnapshotID][]Document
}

func NewStore() *Store { return &Store{versions: map[model.SnapshotID][]Document{}} }
func (s *Store) Publish(snapshot model.Snapshot) Document {
	doc := FromSnapshot(snapshot)
	s.versions[snapshot.ID] = append(s.versions[snapshot.ID], doc)
	return doc
}
func (s *Store) Latest(id model.SnapshotID) (Document, bool) {
	docs := s.versions[id]
	if len(docs) == 0 {
		return Document{}, false
	}
	return docs[len(docs)-1], true
}
func (s *Store) History(id model.SnapshotID) []Document {
	return append([]Document(nil), s.versions[id]...)
}
