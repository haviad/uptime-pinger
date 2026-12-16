package store

import (
	"errors"
	"testing"
	"time"

	"github.com/haviad/uptime-pinger/internal/checker"
)

func TestAddListRemove(t *testing.T) {
	s := New(2)
	a, err := s.Add("http://a.test")
	if err != nil || a.Status != Pending {
		t.Fatalf("add: %+v %v", a, err)
	}
	if _, err := s.Add("http://a.test"); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("want ErrDuplicate, got %v", err)
	}
	b, _ := s.Add("http://b.test")
	if _, err := s.Add("http://c.test"); !errors.Is(err, ErrFull) {
		t.Fatalf("want ErrFull, got %v", err)
	}

	if got := s.List(); len(got) != 2 || got[0].ID != a.ID || got[1].ID != b.ID {
		t.Fatalf("list order: %+v", got)
	}
	if !s.Remove(a.ID) || s.Remove(a.ID) {
		t.Fatal("remove should succeed once")
	}
	if got := s.List(); len(got) != 1 || got[0].ID != b.ID {
		t.Fatalf("after remove: %+v", got)
	}
	if _, err := s.Add("http://a.test"); err != nil {
		t.Fatalf("re-add after remove: %v", err)
	}
}

func TestApply(t *testing.T) {
	s := New(10)
	a, _ := s.Add("http://a.test")
	at := time.Now()

	up, ok := s.Apply(checker.Result{Job: checker.Job{ID: a.ID}, Up: true, Code: 200, Latency: 42 * time.Millisecond, At: at})
	if !ok || up.Status != Up || up.LatencyMs != 42 || up.Checks != 1 || up.CheckedAt == nil {
		t.Fatalf("up: %+v ok=%v", up, ok)
	}
	down, _ := s.Apply(checker.Result{Job: checker.Job{ID: a.ID}, Err: "timeout", At: at})
	if down.Status != Down || down.Error != "timeout" || down.Checks != 2 {
		t.Fatalf("down: %+v", down)
	}

	s.Remove(a.ID)
	if _, ok := s.Apply(checker.Result{Job: checker.Job{ID: a.ID}}); ok {
		t.Fatal("apply to a removed target must report false")
	}
}
