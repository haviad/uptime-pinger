package ratelimit

import (
	"context"
	"testing"
	"time"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func TestBucketAllow(t *testing.T) {
	c := &clock{t: time.Unix(0, 0)}
	b := newBucket(2, 3, c.now)

	for i := 0; i < 3; i++ {
		if !b.Allow() {
			t.Fatalf("token %d: want allowed", i)
		}
	}
	if b.Allow() {
		t.Fatal("bucket should be empty")
	}

	c.t = c.t.Add(500 * time.Millisecond) // 2 tokens/s -> 1 token
	if !b.Allow() {
		t.Fatal("want allowed after refill")
	}
	if b.Allow() {
		t.Fatal("want denied after one refilled token")
	}

	c.t = c.t.Add(time.Hour) // refill is capped at burst
	for i := 0; i < 3; i++ {
		if !b.Allow() {
			t.Fatalf("capped refill, token %d: want allowed", i)
		}
	}
	if b.Allow() {
		t.Fatal("refill must not exceed burst")
	}
}

func TestBucketWait(t *testing.T) {
	b := New(100, 1) // one token every 10 ms
	ctx := context.Background()
	start := time.Now()
	for i := 0; i < 4; i++ {
		if err := b.Wait(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if got := time.Since(start); got < 25*time.Millisecond {
		t.Fatalf("4 waits finished in %v, want at least 25ms", got)
	}
}

func TestBucketWaitCancel(t *testing.T) {
	b := New(0.01, 1)
	_ = b.Allow()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := b.Wait(ctx); err == nil {
		t.Fatal("want context error")
	}
}

func TestKeyed(t *testing.T) {
	c := &clock{t: time.Unix(0, 0)}
	k := NewKeyed(1, 1)
	k.now = c.now

	if !k.Allow("a") {
		t.Fatal("a first: want allowed")
	}
	if k.Allow("a") {
		t.Fatal("a second: want denied")
	}
	if !k.Allow("b") {
		t.Fatal("b has its own bucket: want allowed")
	}

	c.t = c.t.Add(time.Hour)
	k.Allow("c") // triggers prune of idle keys
	if len(k.m) != 1 {
		t.Fatalf("idle keys not pruned: %d left", len(k.m))
	}
}
