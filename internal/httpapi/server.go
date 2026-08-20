package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"example.com/exportstream/internal/catalog"
	"example.com/exportstream/internal/model"
)

type Server struct{ Catalog *catalog.Store }

func NewServer(store *catalog.Store) *Server { return &Server{Catalog: store} }
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/snapshots/", s.snapshot)
	mux.HandleFunc("/snapshots", s.list)
	return mux
}
func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("content-type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
func (s *Server) list(w http.ResponseWriter, _ *http.Request) {
	ids := s.Catalog.ActiveIDs()
	writeJSON(w, http.StatusOK, map[string]any{"count": len(ids), "ids": ids})
}
func (s *Server) snapshot(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/snapshots/")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing id"})
		return
	}
	snapshot, err := s.Catalog.Get(model.SnapshotID(id))
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, snapshot)
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
