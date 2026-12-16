package checker

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

// BenchmarkCheckAll1000 checks 1,000 distinct URLs on a local server that
// answers after 50 ms. The server stands in for a remote site with a
// 50 ms response time, so the numbers show the cost of the pool and of the
// HTTP client, not the cost of the network.
//
//	go test ./internal/checker -run '^$' -bench CheckAll1000 -benchtime 1x
func BenchmarkCheckAll1000(b *testing.B) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
	}))
	defer srv.Close()

	js := make([]Job, 1000)
	for i := range js {
		js[i] = Job{ID: strconv.Itoa(i), URL: srv.URL + "/" + strconv.Itoa(i)}
	}

	for _, workers := range []int{8, 32, 128, 256} {
		b.Run(fmt.Sprintf("workers=%d", workers), func(b *testing.B) {
			c := NewHTTP(5*time.Second, true)
			for i := 0; i < b.N; i++ {
				res := CheckAll(context.Background(), c, js, workers, nil)
				if len(res) != len(js) {
					b.Fatalf("got %d results", len(res))
				}
				for _, r := range res {
					if !r.Up {
						b.Fatalf("check failed: %s", r.Err)
					}
				}
			}
		})
	}
}
