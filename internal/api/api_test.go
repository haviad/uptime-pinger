package api

import (
	"bufio"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/haviad/uptime-pinger/internal/hub"
	"github.com/haviad/uptime-pinger/internal/ratelimit"
	"github.com/haviad/uptime-pinger/internal/store"
)

func newServer(t *testing.T, burst int) (*httptest.Server, *Server, *[]store.Target) {
	t.Helper()
	var checked []store.Target
	s := &Server{
		Store:   store.New(3),
		Hub:     hub.New(),
		Check:   func(tg store.Target) { checked = append(checked, tg) },
		Limiter: ratelimit.NewKeyed(0.001, burst),
	}
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)
	return ts, s, &checked
}

func post(t *testing.T, ts *httptest.Server, body string) *http.Response {
	t.Helper()
	res, err := http.Post(ts.URL+"/api/targets", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { res.Body.Close() })
	return res
}

func TestAddListRemove(t *testing.T) {
	ts, _, checked := newServer(t, 100)

	res := post(t, ts, `{"url":"example.com"}`)
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("add: status %d", res.StatusCode)
	}
	var tg store.Target
	json.NewDecoder(res.Body).Decode(&tg)
	if tg.URL != "https://example.com" || tg.Status != store.Pending {
		t.Fatalf("added target: %+v", tg)
	}
	if len(*checked) != 1 || (*checked)[0].ID != tg.ID {
		t.Fatalf("immediate check not requested: %+v", *checked)
	}

	res, _ = http.Get(ts.URL + "/api/targets")
	var list []store.Target
	json.NewDecoder(res.Body).Decode(&list)
	if len(list) != 1 || list[0].ID != tg.ID {
		t.Fatalf("list: %+v", list)
	}

	req, _ := http.NewRequest(http.MethodDelete, ts.URL+"/api/targets/"+tg.ID, nil)
	res, _ = http.DefaultClient.Do(req)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("delete: status %d", res.StatusCode)
	}
	res, _ = http.DefaultClient.Do(req)
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("second delete: status %d", res.StatusCode)
	}
}

func TestAddRejects(t *testing.T) {
	ts, _, _ := newServer(t, 100)
	tests := []struct {
		name, body string
		want       int
	}{
		{"not json", `nope`, 400},
		{"empty", `{"url":"  "}`, 400},
		{"bad scheme", `{"url":"ftp://example.com"}`, 400},
		{"no host", `{"url":"https://"}`, 400},
		{"too long", `{"url":"https://a.test/` + strings.Repeat("x", 3000) + `"}`, 400},
		{"ok", `{"url":"https://a.test"}`, 201},
		{"duplicate", `{"url":"https://a.test"}`, 409},
		{"ok 2", `{"url":"https://b.test"}`, 201},
		{"ok 3", `{"url":"https://c.test"}`, 201},
		{"full", `{"url":"https://d.test"}`, 507},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := post(t, ts, tc.body).StatusCode; got != tc.want {
				t.Fatalf("status %d, want %d", got, tc.want)
			}
		})
	}
}

func TestRateLimit(t *testing.T) {
	ts, _, _ := newServer(t, 2)
	codes := []int{}
	for i := 0; i < 4; i++ {
		codes = append(codes, post(t, ts, `{"url":"bad"}`).StatusCode)
	}
	// "bad" becomes https://bad, which is a valid URL, so the first two
	// requests pass the limiter and the add succeeds or conflicts.
	if codes[2] != http.StatusTooManyRequests || codes[3] != http.StatusTooManyRequests {
		t.Fatalf("codes %v, want the last two to be 429", codes)
	}
	res, _ := http.Get(ts.URL + "/api/targets") // reads are not limited
	if res.StatusCode != 200 {
		t.Fatalf("list status %d", res.StatusCode)
	}
}

func TestEventsStream(t *testing.T) {
	ts, s, _ := newServer(t, 100)
	s.Store.Add("https://a.test")

	res, err := http.Get(ts.URL + "/api/events")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if ct := res.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("content type %q", ct)
	}

	lines := make(chan string, 32)
	go func() {
		sc := bufio.NewScanner(res.Body)
		for sc.Scan() {
			lines <- sc.Text()
		}
		close(lines)
	}()
	wait := func(prefix string) string {
		t.Helper()
		timeout := time.After(2 * time.Second)
		for {
			select {
			case l, ok := <-lines:
				if !ok {
					t.Fatalf("stream ended before %q", prefix)
				}
				if strings.HasPrefix(l, prefix) {
					return l
				}
			case <-timeout:
				t.Fatalf("timeout waiting for %q", prefix)
			}
		}
	}

	wait("event: snapshot")
	if d := wait("data: "); !strings.Contains(d, "https://a.test") {
		t.Fatalf("snapshot data: %s", d)
	}

	s.Hub.Publish("removed", map[string]string{"id": "1"})
	wait("event: removed")
	if d := wait("data: "); d != `data: {"id":"1"}` {
		t.Fatalf("removed data: %s", d)
	}
}
