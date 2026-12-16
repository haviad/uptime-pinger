// Package hub fans out events to many subscribers without blocking the sender.
package hub

import (
	"encoding/json"
	"sync"
)

// Event is one named message. Data is JSON.
type Event struct {
	Name string
	Data []byte
}

const buffer = 64

// Hub delivers each published event to every subscriber.
type Hub struct {
	mu   sync.Mutex
	subs map[chan Event]struct{}
}

func New() *Hub { return &Hub{subs: map[chan Event]struct{}{}} }

// Subscribe returns a channel of events and a function that ends the
// subscription. The channel is never closed, so a reader must also watch its
// own context.
func (h *Hub) Subscribe() (<-chan Event, func()) {
	ch := make(chan Event, buffer)
	h.mu.Lock()
	h.subs[ch] = struct{}{}
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		delete(h.subs, ch)
		h.mu.Unlock()
	}
}

// Publish sends an event to all subscribers. A subscriber whose buffer is
// full misses the event. The browser repairs this on the next result,
// because each result carries the full target.
func (h *Hub) Publish(name string, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		return
	}
	ev := Event{Name: name, Data: data}
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs {
		select {
		case ch <- ev:
		default:
		}
	}
}
