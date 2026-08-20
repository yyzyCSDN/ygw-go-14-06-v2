package httpapi

import (
	"encoding/json"
	"net/http"
)

type SnapshotRequest struct {
	ID       string            `json:"id"`
	BatchID  string            `json:"batch_id"`
	Chunks   []string          `json:"chunks"`
	Metadata map[string]string `json:"metadata"`
}

func DecodeSnapshot(r *http.Request) (SnapshotRequest, error) {
	var request SnapshotRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	return request, err
}
func MethodNotAllowed(w http.ResponseWriter) {
	w.Header().Set("allow", "GET")
	w.WriteHeader(http.StatusMethodNotAllowed)
}
