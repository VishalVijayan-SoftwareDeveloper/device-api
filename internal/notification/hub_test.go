package notification

import (
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/VishalVijayan-SoftwareDeveloper/device-api/internal/device"
)

func TestHubPublish(t *testing.T) {
	hub := NewHub()

	ch := hub.Subscribe()
	defer hub.Unsubscribe(ch)

	event := device.StateChangedEvent{
		DeviceID:      uuid.New(),
		PreviousState: device.StateAvailable,
		NewState:      device.StateInUse,
		Timestamp:     time.Now().UTC(),
	}

	hub.Publish(event)

	select {
	case received := <-ch:
		if received != event {
			t.Errorf("expected %+v, got %+v", event, received)
		}

	case <-time.After(time.Second):
		t.Fatal("event was not received")
	}
}

func TestHubMultipleSubscribers(t *testing.T) {
	hub := NewHub()

	ch1 := hub.Subscribe()
	ch2 := hub.Subscribe()

	defer hub.Unsubscribe(ch1)
	defer hub.Unsubscribe(ch2)

	event := device.StateChangedEvent{
		DeviceID:      uuid.New(),
		PreviousState: device.StateAvailable,
		NewState:      device.StateInactive,
	}

	hub.Publish(event)

	for i, ch := range []chan device.StateChangedEvent{ch1, ch2} {
		select {
		case received, ok := <-ch:
			if !ok || received != event {
				t.Errorf("subscriber %d received incorrect event", i)
			}

		case <-time.After(time.Second):
			t.Fatalf("subscriber %d did not receive event", i)
		}
	}
}

func TestHubUnsubscribe(t *testing.T) {
	hub := NewHub()

	ch := hub.Subscribe()

	hub.Unsubscribe(ch)

	select {
	case _, ok := <-ch:
		if ok {
			t.Error("expected channel to be closed")
		}

	case <-time.After(time.Second):
		t.Fatal("subscriber channel was not closed")
	}

	// Repeated unsubscribe should not panic.
	hub.Unsubscribe(ch)

	hub.Publish(device.StateChangedEvent{})
}

func TestHubSlowSubscriber(t *testing.T) {
	hub := NewHub()

	slow := hub.Subscribe()
	fast := hub.Subscribe()

	defer hub.Unsubscribe(slow)
	defer hub.Unsubscribe(fast)

	event := device.StateChangedEvent{
		DeviceID: uuid.New(),
	}

	// Fill the slow subscriber's buffer.
	for i := 0; i < cap(slow); i++ {
		hub.Publish(event)
		<-fast
	}

	// The next event should remove the slow subscriber.
	hub.Publish(event)

	select {
	case received := <-fast:
		if received != event {
			t.Error("fast subscriber received incorrect event")
		}

	case <-time.After(time.Second):
		t.Fatal("slow subscriber blocked publishing")
	}

	// Drain buffered events and verify channel closure.
	for i := 0; i < cap(slow); i++ {
		select {
		case _, ok := <-slow:
			if !ok {
				t.Fatal("channel closed before buffered events were drained")
			}
		case <-time.After(time.Second):
			t.Fatal("missing buffered event")
		}
	}

	select {
	case _, ok := <-slow:
		if ok {
			t.Error("expected slow subscriber channel to be closed")
		}

	case <-time.After(time.Second):
		t.Fatal("slow subscriber was not removed")
	}
}

func TestHubConcurrentOperations(t *testing.T) {
	hub := NewHub()

	var wg sync.WaitGroup

	for i := 0; i < 50; i++ {
		wg.Add(2)

		go func() {
			defer wg.Done()

			ch := hub.Subscribe()
			hub.Unsubscribe(ch)
		}()

		go func() {
			defer wg.Done()

			hub.Publish(device.StateChangedEvent{
				DeviceID: uuid.New(),
			})
		}()
	}

	wg.Wait()

	hub.mu.Lock()
	defer hub.mu.Unlock()

	if len(hub.subscribers) != 0 {
		t.Error("expected all subscribers to be removed")
	}
}
