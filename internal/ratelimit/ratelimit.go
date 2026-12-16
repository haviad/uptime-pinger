// Package ratelimit provides a token bucket and a per-key set of buckets.
package ratelimit

import (
	"context"
	"sync"
	"time"
)

// Bucket is a token bucket. It refills at rate tokens per second up to burst.
type Bucket struct {
	mu     sync.Mutex
	rate   float64
	burst  float64
	tokens float64
	last   time.Time
	now    func() time.Time
}

// New returns a full bucket.
func New(rate float64, burst int) *Bucket {
	return newBucket(rate, burst, time.Now)
}

func newBucket(rate float64, burst int, now func() time.Time) *Bucket {
	return &Bucket{rate: rate, burst: float64(burst), tokens: float64(burst), last: now(), now: now}
}

func (b *Bucket) refill() {
	t := b.now()
	b.tokens += t.Sub(b.last).Seconds() * b.rate
	if b.tokens > b.burst {
		b.tokens = b.burst
	}
	b.last = t
}

// Allow takes one token if one is available. It never blocks.
func (b *Bucket) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill()
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

// Wait blocks until one token is available or ctx ends.
func (b *Bucket) Wait(ctx context.Context) error {
	b.mu.Lock()
	b.refill()
	b.tokens--
	var delay time.Duration
	if b.tokens < 0 {
		delay = time.Duration(-b.tokens / b.rate * float64(time.Second))
	}
	b.mu.Unlock()
	if delay <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		b.mu.Lock()
		b.tokens++
		b.mu.Unlock()
		return ctx.Err()
	}
}

const (
	idleAfter     = 10 * time.Minute
	pruneInterval = time.Minute
)

type entry struct {
	b    *Bucket
	seen time.Time
}

// Keyed keeps one bucket per key, for example one per client IP.
type Keyed struct {
	rate      float64
	burst     int
	now       func() time.Time
	mu        sync.Mutex
	m         map[string]*entry
	lastPrune time.Time
}

// NewKeyed returns a limiter with one bucket per key.
func NewKeyed(rate float64, burst int) *Keyed {
	return &Keyed{rate: rate, burst: burst, now: time.Now, m: map[string]*entry{}}
}

// Allow takes one token from the bucket of key.
func (k *Keyed) Allow(key string) bool {
	k.mu.Lock()
	t := k.now()
	if t.Sub(k.lastPrune) > pruneInterval {
		for key, e := range k.m {
			if t.Sub(e.seen) > idleAfter {
				delete(k.m, key)
			}
		}
		k.lastPrune = t
	}
	e, ok := k.m[key]
	if !ok {
		e = &entry{b: newBucket(k.rate, k.burst, k.now)}
		k.m[key] = e
	}
	e.seen = t
	k.mu.Unlock()
	return e.b.Allow()
}
