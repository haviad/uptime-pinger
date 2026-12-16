package hub

import (
	"testing"
	"time"
)

func TestPublishReachesAllSubscribers(t *testing.T) {
	h := New()
	a, cancelA := h.Subscribe()
	b, cancelB := h.Subscribe()
	defer cancelB()

	h.Publish("result", map[string]int{"n": 1})
	for _, ch := range []<-chan Event{a, b} {
		select {
		case ev := <-ch:
			if ev.Name != "result" || string(ev.Data) != `{"n":1}` {
				t.Fatalf("got %s %s", ev.Name, ev.Data)
			}
		case <-time.After(time.Second):
			t.Fatal("no event")
		}
	}

	cancelA()
	h.Publish("result", 2)
	select {
	case <-a:
		t.Fatal("canceled subscriber received an event")
	default:
	}
}

func TestSlowSubscriberDoesNotBlock(t *testing.T) {
	h := New()
	slow, cancel := h.Subscribe() // never read
	defer cancel()
	fast, cancelFast := h.Subscribe()
	defer cancelFast()

	done := make(chan struct{})
	go func() {
		for i := 0; i < buffer*3; i++ {
			h.Publish("e", i)
			<-fast
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("publisher blocked by a slow subscriber")
	}
	if len(slow) != buffer {
		t.Fatalf("slow buffer holds %d, want %d", len(slow), buffer)
	}
}
