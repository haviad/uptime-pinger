// Package monitor connects the store, the worker pool, and the hub.
package monitor

import (
	"context"
	"time"

	"github.com/haviad/uptime-pinger/internal/checker"
	"github.com/haviad/uptime-pinger/internal/hub"
	"github.com/haviad/uptime-pinger/internal/store"
)

// Monitor re-checks every target on an interval and publishes each result.
type Monitor struct {
	store    *store.Store
	hub      *hub.Hub
	pool     *checker.Pool
	interval time.Duration
}

func New(s *store.Store, h *hub.Hub, p *checker.Pool, interval time.Duration) *Monitor {
	return &Monitor{store: s, hub: h, pool: p, interval: interval}
}

// Check asks for an immediate check of one target. If the queue is full the
// target waits for the next interval.
func (m *Monitor) Check(t store.Target) {
	m.pool.TrySubmit(checker.Job{ID: t.ID, URL: t.URL})
}

// Run starts the pool and blocks until ctx ends. One goroutine collects
// results, so it is the only writer of results to the store (invariant 3).
func (m *Monitor) Run(ctx context.Context) {
	m.pool.Start(ctx)

	done := make(chan struct{})
	go func() {
		defer close(done)
		for r := range m.pool.Results() {
			if t, ok := m.store.Apply(r); ok {
				m.hub.Publish("result", t)
			}
		}
	}()

	tick := time.NewTicker(m.interval)
	defer tick.Stop()
loop:
	for {
		select {
		case <-ctx.Done():
			break loop
		case <-tick.C:
			for _, t := range m.store.List() {
				if m.pool.Submit(ctx, checker.Job{ID: t.ID, URL: t.URL}) != nil {
					break loop
				}
			}
		}
	}
	<-done
}
