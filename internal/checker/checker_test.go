package checker

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func TestHTTPCheck(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			w.WriteHeader(200)
		case "/missing":
			w.WriteHeader(404)
		case "/slow":
			select {
			case <-time.After(2 * time.Second):
			case <-r.Context().Done():
			}
		case "/redirect":
			http.Redirect(w, r, "/ok", http.StatusFound)
		}
	}))
	defer srv.Close()

	c := NewHTTP(150*time.Millisecond, true)
	tests := []struct {
		path    string
		up      bool
		code    int
		errPart string
	}{
		{"/ok", true, 200, ""},
		{"/redirect", true, 200, ""},
		{"/missing", false, 404, "HTTP 404"},
		{"/slow", false, 0, "timeout"},
	}
	for _, tc := range tests {
		t.Run(tc.path, func(t *testing.T) {
			r := c.Check(context.Background(), Job{ID: "x", URL: srv.URL + tc.path})
			if r.Up != tc.up || r.Code != tc.code || r.Err != tc.errPart {
				t.Fatalf("got up=%v code=%d err=%q, want up=%v code=%d err=%q",
					r.Up, r.Code, r.Err, tc.up, tc.code, tc.errPart)
			}
			if r.ID != "x" {
				t.Fatalf("job ID lost: %q", r.ID)
			}
		})
	}
}

func TestHTTPCheckBlocksPrivate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close() // httptest listens on 127.0.0.1

	r := NewHTTP(time.Second, false).Check(context.Background(), Job{URL: srv.URL})
	if r.Up || r.Err != ErrBlocked.Error() {
		t.Fatalf("got up=%v err=%q, want blocked", r.Up, r.Err)
	}
}

func TestHTTPCheckCanceled(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(30*time.Millisecond, cancel)
	r := NewHTTP(5*time.Second, true).Check(ctx, Job{URL: srv.URL})
	if r.Up || r.Err != "canceled" {
		t.Fatalf("got up=%v err=%q, want canceled", r.Up, r.Err)
	}
}

// fake sleeps for a fixed time and tracks how many checks run at once.
type fake struct {
	delay   time.Duration
	active  atomic.Int32
	peak    atomic.Int32
	started atomic.Int32
}

func (f *fake) Check(ctx context.Context, j Job) Result {
	f.started.Add(1)
	n := f.active.Add(1)
	for {
		p := f.peak.Load()
		if n <= p || f.peak.CompareAndSwap(p, n) {
			break
		}
	}
	defer f.active.Add(-1)
	select {
	case <-time.After(f.delay):
	case <-ctx.Done():
	}
	return Result{Job: j, Up: true, Code: 200, At: time.Now()}
}

func jobs(n int) []Job {
	out := make([]Job, n)
	for i := range out {
		out[i] = Job{ID: strconv.Itoa(i), URL: "http://example.invalid/" + strconv.Itoa(i)}
	}
	return out
}

func TestCheckAllRunsConcurrentlyUpToWorkers(t *testing.T) {
	f := &fake{delay: 20 * time.Millisecond}
	got := CheckAll(context.Background(), f, jobs(100), 10, nil)

	if len(got) != 100 {
		t.Fatalf("got %d results, want 100", len(got))
	}
	seen := map[string]bool{}
	for _, r := range got {
		seen[r.ID] = true
	}
	if len(seen) != 100 {
		t.Fatalf("got %d distinct IDs, want 100", len(seen))
	}
	if p := f.peak.Load(); p < 2 || p > 10 {
		t.Fatalf("peak concurrency %d, want between 2 and 10", p)
	}
}

func TestCheckAllStopsOnCancel(t *testing.T) {
	f := &fake{delay: 50 * time.Millisecond}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancel()

	start := time.Now()
	got := CheckAll(ctx, f, jobs(10_000), 4, nil)
	if time.Since(start) > time.Second {
		t.Fatal("CheckAll did not stop after cancel")
	}
	if len(got) >= 10_000 {
		t.Fatal("expected partial results")
	}
}

type countWaiter struct{ n atomic.Int32 }

func (c *countWaiter) Wait(ctx context.Context) error {
	c.n.Add(1)
	return ctx.Err()
}

func TestPoolUsesLimiter(t *testing.T) {
	w := &countWaiter{}
	got := CheckAll(context.Background(), &fake{}, jobs(25), 5, w)
	if len(got) != 25 || w.n.Load() != 25 {
		t.Fatalf("results=%d waits=%d, want 25 and 25", len(got), w.n.Load())
	}
}

type failWaiter struct{}

func (failWaiter) Wait(context.Context) error { return errors.New("no tokens") }

func TestPoolWorkerStopsWhenLimiterFails(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	p := NewPool(&fake{}, 2, failWaiter{})
	p.Start(ctx)
	_ = p.Submit(ctx, Job{ID: "1"})
	_ = p.Submit(ctx, Job{ID: "2"}) // one job per worker
	select {
	case _, ok := <-p.Results():
		if ok {
			t.Fatal("want no result")
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("workers did not stop")
	}
}

func TestTrySubmitFull(t *testing.T) {
	p := NewPool(&fake{}, 1, nil) // not started: nobody reads jobs
	n := 0
	for p.TrySubmit(Job{}) {
		n++
	}
	if n != cap(p.jobs) {
		t.Fatalf("accepted %d jobs, want %d", n, cap(p.jobs))
	}
}
