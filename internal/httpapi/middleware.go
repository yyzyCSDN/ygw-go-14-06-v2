package httpapi

import (
	"log"
	"net/http"
	"time"
)

type Access struct {
	Method   string
	Path     string
	Status   int
	Duration time.Duration
}

func Logging(next http.Handler, sink func(Access)) http.Handler {
	if sink == nil {
		sink = func(access Access) {
			log.Printf("%s %s %d %s", access.Method, access.Path, access.Status, access.Duration)
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		capture := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(capture, r)
		sink(Access{Method: r.Method, Path: r.URL.Path, Status: capture.status, Duration: time.Since(started)})
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}
