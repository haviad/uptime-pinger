// Package store keeps the monitored targets and their last result in memory.
package store

import (
	"errors"
	"strconv"
	"sync"
	"time"

	"github.com/haviad/uptime-pinger/internal/checker"
)

// Target statuses.
const (
	Pending = "pending"
	Up      = "up"
	Down    = "down"
)

// Target is one monitored URL with its last check result.
type Target struct {
	ID        string     `json:"id"`
	URL       string     `json:"url"`
	Status    string     `json:"status"`
	Code      int        `json:"code"`
	LatencyMs int64      `json:"latencyMs"`
	Error     string     `json:"error,omitempty"`
	CheckedAt *time.Time `json:"checkedAt"`
	Checks    int        `json:"checks"`
}

var (
	ErrDuplicate = errors.New("url already added")
	ErrFull      = errors.New("target limit reached")
)

// Store is safe for concurrent use.
type Store struct {
	mu     sync.RWMutex
	max    int
	nextID int
	byID   map[string]*Target
	order  []string
}

// New returns an empty store that holds at most max targets.
func New(max int) *Store {
	return &Store{max: max, byID: map[string]*Target{}}
}

// Add stores a new pending target.
func (s *Store) Add(url string) (Target, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.byID) >= s.max {
		return Target{}, ErrFull
	}
	for _, t := range s.byID {
		if t.URL == url {
			return Target{}, ErrDuplicate
		}
	}
	s.nextID++
	t := &Target{ID: strconv.Itoa(s.nextID), URL: url, Status: Pending}
	s.byID[t.ID] = t
	s.order = append(s.order, t.ID)
	return *t, nil
}

// List returns all targets in the order they were added.
func (s *Store) List() []Target {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Target, 0, len(s.order))
	for _, id := range s.order {
		out = append(out, *s.byID[id])
	}
	return out
}

// Remove deletes a target. It reports whether the target existed.
func (s *Store) Remove(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.byID[id]; !ok {
		return false
	}
	delete(s.byID, id)
	for i, v := range s.order {
		if v == id {
			s.order = append(s.order[:i], s.order[i+1:]...)
			break
		}
	}
	return true
}

// Apply records a check result. It reports false when the target was
// removed while the check ran.
func (s *Store) Apply(r checker.Result) (Target, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.byID[r.ID]
	if !ok {
		return Target{}, false
	}
	at := r.At
	t.Status = Down
	if r.Up {
		t.Status = Up
	}
	t.Code = r.Code
	t.LatencyMs = r.Latency.Milliseconds()
	t.Error = r.Err
	t.CheckedAt = &at
	t.Checks++
	return *t, true
}
