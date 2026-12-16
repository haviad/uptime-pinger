package monitor

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/haviad/uptime-pinger/internal/checker"
	"github.com/haviad/uptime-pinger/internal/hub"
	"github.com/haviad/uptime-pinger/internal/store"
)

type stub struct{}

func (stub) Check(_ context.Context, j checker.Job) checker.Result {
	return checker.Result{Job: j, Up: true, Code: 200, Latency: 7 * time.Millisecond, At: time.Now()}
}

func start(t *testing.T, interval time.Duration) (*Monitor, *store.Store, <-chan hub.Event) {
	t.Helper()
	s, h := store.New(10), hub.New()
	m := New(s, h, checker.NewPool(stub{}, 2, nil), interval)
	events, cancelSub := h.Subscribe()

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { m.Run(ctx); close(done) }()
	t.Cleanup(func() {
		cancel()
		cancelSub()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Error("Run did not stop after cancel")
		}
	})
	return m, s, events
}

func next(t *testing.T, ch <-chan hub.Event) store.Target {
	t.Helper()
	select {
	case ev := <-ch:
		if ev.Name != "result" {
			t.Fatalf("event %q, want result", ev.Name)
		}
		var tg store.Target
		if err := json.Unmarshal(ev.Data, &tg); err != nil {
			t.Fatal(err)
		}
		return tg
	case <-time.After(2 * time.Second):
		t.Fatal("no event")
		return store.Target{}
	}
}

func TestCheckPublishesResult(t *testing.T) {
	m, s, events := start(t, time.Hour)
	tg, _ := s.Add("http://a.test")
	m.Check(tg)

	got := next(t, events)
	if got.ID != tg.ID || got.Status != store.Up || got.LatencyMs != 7 {
		t.Fatalf("got %+v", got)
	}
}

func TestIntervalRechecks(t *testing.T) {
	_, s, events := start(t, 20*time.Millisecond)
	tg, _ := s.Add("http://a.test")

	next(t, events)
	got := next(t, events)
	if got.ID != tg.ID || got.Checks < 2 {
		t.Fatalf("got %+v, want at least 2 checks", got)
	}
}

func TestRemovedTargetIsNotPublished(t *testing.T) {
	m, s, events := start(t, time.Hour)
	tg, _ := s.Add("http://a.test")
	s.Remove(tg.ID)
	m.Check(tg)

	select {
	case ev := <-events:
		t.Fatalf("unexpected event %s", ev.Name)
	case <-time.After(150 * time.Millisecond):
	}
}
