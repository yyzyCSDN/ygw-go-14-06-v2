package manifest

import (
	"encoding/json"
	"fmt"
	"sort"

	"example.com/exportstream/internal/model"
)

type Document struct {
	SnapshotID model.SnapshotID    `json:"snapshot_id"`
	Version    int                 `json:"version"`
	State      model.SnapshotState `json:"state"`
	Chunks     []string            `json:"chunks"`
	Metadata   map[string]string   `json:"metadata"`
}

func FromSnapshot(snapshot model.Snapshot) Document {
	metadata := map[string]string{}
	for k, v := range snapshot.Metadata {
		metadata[k] = v
	}
	return Document{SnapshotID: snapshot.ID, Version: snapshot.Version, State: snapshot.State, Chunks: append([]string(nil), snapshot.Chunks...), Metadata: metadata}
}
func (d Document) JSON() ([]byte, error) {
	sort.Strings(d.Chunks)
	if d.Metadata == nil {
		d.Metadata = map[string]string{}
	}
	return json.Marshal(d)
}
func Decode(data []byte) (Document, error) {
	var d Document
	if err := json.Unmarshal(data, &d); err != nil {
		return Document{}, fmt.Errorf("decode manifest: %w", err)
	}
	return d, nil
}
