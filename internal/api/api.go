// Package api serves the JSON API, the SSE stream, and the static web page.
package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/haviad/uptime-pinger/internal/hub"
	"github.com/haviad/uptime-pinger/internal/ratelimit"
	"github.com/haviad/uptime-pinger/internal/store"
)

const (
	maxBody   = 4 << 10
	maxURLLen = 2048
	heartbeat = 15 * time.Second
	retryMs   = 3000
)

// Server holds the dependencies of the HTTP handlers.
type Server struct {
	Store   *store.Store
	Hub     *hub.Hub
	Check   func(store.Target) // asks for an immediate check
	Limiter *ratelimit.Keyed   // limits write requests per client IP
	Static  http.Handler       // serves the web page; may be nil
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("GET /api/targets", s.list)
	mux.Handle("POST /api/targets", s.limited(http.HandlerFunc(s.add)))
	mux.Handle("DELETE /api/targets/{id}", s.limited(http.HandlerFunc(s.remove)))
	mux.HandleFunc("GET /api/events", s.events)
	if s.Static != nil {
		mux.Handle("/", s.Static)
	}
	return mux
}

func (s *Server) limited(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.Limiter != nil && !s.Limiter.Allow(clientIP(r)) {
			w.Header().Set("Retry-After", "1")
			writeErr(w, http.StatusTooManyRequests, "too many requests, slow down")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// clientIP uses the socket address. It ignores X-Forwarded-For because any
// client can forge that header.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (s *Server) list(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.Store.List())
}

func (s *Server) add(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	var in struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, http.StatusBadRequest, "body must be JSON like {\"url\":\"https://example.com\"}")
		return
	}
	u, err := normalize(in.URL)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	t, err := s.Store.Add(u)
	switch {
	case errors.Is(err, store.ErrDuplicate):
		writeErr(w, http.StatusConflict, "that URL is already in the list")
		return
	case errors.Is(err, store.ErrFull):
		writeErr(w, http.StatusInsufficientStorage, "the list is full, remove a URL first")
		return
	case err != nil:
		writeErr(w, http.StatusInternalServerError, "could not add the URL")
		return
	}
	s.Hub.Publish("result", t)
	if s.Check != nil {
		s.Check(t)
	}
	writeJSON(w, http.StatusCreated, t)
}

func (s *Server) remove(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !s.Store.Remove(id) {
		writeErr(w, http.StatusNotFound, "no such URL")
		return
	}
	s.Hub.Publish("removed", map[string]string{"id": id})
	w.WriteHeader(http.StatusNoContent)
}

// normalize accepts "example.com" and "https://example.com/x" and returns an
// absolute http or https URL.
func normalize(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("enter a URL")
	}
	if len(raw) > maxURLLen {
		return "", errors.New("URL is too long")
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return "", errors.New("that is not a valid URL")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("scheme %q is not supported, use http or https", u.Scheme)
	}
	return u.String(), nil
}

// events streams Server-Sent Events: one "snapshot" with all targets, then
// "result" and "removed" events.
func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	rc := http.NewResponseController(w)
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("X-Accel-Buffering", "no")

	// Subscribe before the snapshot so no event is lost in between.
	// A result may arrive twice. That is safe: each result is a full target.
	events, cancel := s.Hub.Subscribe()
	defer cancel()

	snap, _ := json.Marshal(s.Store.List())
	fmt.Fprintf(w, "retry: %d\n", retryMs)
	writeEvent(w, hub.Event{Name: "snapshot", Data: snap})
	if rc.Flush() != nil {
		return
	}

	beat := time.NewTicker(heartbeat)
	defer beat.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case ev := <-events:
			writeEvent(w, ev)
		case <-beat.C:
			fmt.Fprint(w, ": keep-alive\n\n")
		}
		if rc.Flush() != nil {
			return
		}
	}
}

func writeEvent(w http.ResponseWriter, ev hub.Event) {
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Name, ev.Data)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
