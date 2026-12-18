package notification

import (
	"github.com/VishalVijayan-SoftwareDeveloper/device-api/internal/device"
	"sync"
)

type Hub struct {
	mu          sync.Mutex
	subscribers map[chan device.StateChangedEvent]struct{}
}

func NewHub() *Hub {

	return &Hub{
		subscribers: make(map[chan device.StateChangedEvent]struct{}),
	}
}

func (h *Hub) Subscribe() chan device.StateChangedEvent {
	h.mu.Lock()
	defer h.mu.Unlock()

	ch := make(chan device.StateChangedEvent, 16)
	h.subscribers[ch] = struct{}{}
	return ch
}

func (h *Hub) Unsubscribe(ch chan device.StateChangedEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, exists := h.subscribers[ch]; exists {
		delete(h.subscribers, ch)
		close(ch)
	}
}

func (h *Hub) Publish(event device.StateChangedEvent) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for ch := range h.subscribers {
		select {
		case ch <- event:
		default:
			// If the channel is full, we can choose to drop the event or handle it differently.
			// For now, we'll just drop it to avoid blocking.
			// Disconnect slow subscribers.
			delete(h.subscribers, ch)
			close(ch)
		}
	}
}

var _ device.EventPublisher = (*Hub)(nil)
