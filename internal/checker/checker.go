// Package checker runs HTTP checks and a worker pool that runs them
// concurrently. It does not know about the API or the event hub.
package checker

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"syscall"
	"time"
)

// Job is one URL to check. ID is opaque to this package.
type Job struct {
	ID  string
	URL string
}

// Result is the outcome of one Job.
type Result struct {
	Job
	Up      bool
	Code    int
	Latency time.Duration // time to response headers
	Err     string
	At      time.Time
}

// Checker checks one job.
type Checker interface {
	Check(ctx context.Context, j Job) Result
}

// HTTP checks URLs with GET requests.
type HTTP struct {
	client  *http.Client
	timeout time.Duration
}

// ErrBlocked is returned when a URL resolves to a private address.
var ErrBlocked = errors.New("address is private or loopback")

// NewHTTP returns a checker. Each check gets timeout as its deadline.
// Unless allowPrivate is true, the dialer refuses loopback, private,
// link-local, and unspecified addresses. The check happens after DNS
// resolution, so redirects and DNS tricks are covered.
func NewHTTP(timeout time.Duration, allowPrivate bool) *HTTP {
	d := &net.Dialer{Timeout: timeout}
	if !allowPrivate {
		d.Control = func(_, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			if ip := net.ParseIP(host); ip == nil || isPrivate(ip) {
				return ErrBlocked
			}
			return nil
		}
	}
	tr := &http.Transport{
		DialContext:         d.DialContext,
		MaxIdleConnsPerHost: 128,
		IdleConnTimeout:     30 * time.Second,
		TLSHandshakeTimeout: timeout,
	}
	return &HTTP{
		timeout: timeout,
		client: &http.Client{
			Transport: tr,
			CheckRedirect: func(_ *http.Request, via []*http.Request) error {
				if len(via) >= 5 {
					return errors.New("too many redirects")
				}
				return nil
			},
		},
	}
}

func isPrivate(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast()
}

// Check implements Checker. It never returns an error: a failure is a Result
// with Up false and Err set.
func (h *HTTP) Check(ctx context.Context, j Job) Result {
	res := Result{Job: j, At: time.Now()}
	ctx, cancel := context.WithTimeout(ctx, h.timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, j.URL, nil)
	if err != nil {
		res.Err = "bad request"
		return res
	}
	req.Header.Set("User-Agent", "uptime-pinger/1.0")

	start := time.Now()
	resp, err := h.client.Do(req)
	res.Latency = time.Since(start)
	if err != nil {
		res.Err = describe(err)
		return res
	}
	// Drain a small part of the body so the connection can be reused.
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	_ = resp.Body.Close()

	res.Code = resp.StatusCode
	res.Up = resp.StatusCode < 400
	if !res.Up {
		res.Err = fmt.Sprintf("HTTP %d", resp.StatusCode)
	}
	return res
}

func describe(err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.Is(err, ErrBlocked):
		return ErrBlocked.Error()
	}
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Err.Error()
	}
	return err.Error()
}
