package notification

import (
	"bufio"
	"context"
	"encoding/json"
	"github.com/VishalVijayan-SoftwareDeveloper/device-api/internal/device"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func setupSSEServer(t *testing.T, hub *Hub) *httptest.Server {
	t.Helper()

	gin.SetMode(gin.TestMode)

	handler := NewHandler(hub)

	router := gin.New()
	router.GET("/api/v1/events", handler.Subscribe)

	server := httptest.NewServer(router)

	t.Cleanup(server.Close)

	return server
}

func connectSSE(
	t *testing.T,
	server *httptest.Server,
) *http.Response {
	t.Helper()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	t.Cleanup(cancel)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		server.URL+"/api/v1/events",
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	req.Header.Set("Accept", "text/event-stream")

	response, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		response.Body.Close()
	})

	return response
}

func readSSEEvent(
	t *testing.T,
	reader *bufio.Reader,
) (string, string) {
	t.Helper()

	var eventType string
	var data string

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatalf("failed to read SSE event: %v", err)
		}

		line = strings.TrimRight(line, "\r\n")

		if line == "" {
			if eventType != "" || data != "" {
				return eventType, data
			}

			continue
		}

		if strings.HasPrefix(line, "event:") {
			eventType = strings.TrimSpace(
				strings.TrimPrefix(line, "event:"),
			)
		}

		if strings.HasPrefix(line, "data:") {
			data = strings.TrimSpace(
				strings.TrimPrefix(line, "data:"),
			)
		}
	}
}

func TestSSEConnection(t *testing.T) {
	hub := NewHub()
	server := setupSSEServer(t, hub)

	response := connectSSE(t, server)

	if response.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d",
			response.StatusCode)
	}

	contentType := response.Header.Get("Content-Type")

	if !strings.HasPrefix(contentType, "text/event-stream") {
		t.Errorf("unexpected content type: %s", contentType)
	}

	if response.Header.Get("Cache-Control") != "no-cache" {
		t.Error("expected Cache-Control: no-cache")
	}

	reader := bufio.NewReader(response.Body)

	eventType, data := readSSEEvent(t, reader)

	if eventType != "connected" {
		t.Errorf("expected connected event, got %s",
			eventType)
	}

	if data != "subscribed" {
		t.Errorf("unexpected event data: %s", data)
	}
}

func TestSSEStateChangeNotification(t *testing.T) {
	hub := NewHub()
	server := setupSSEServer(t, hub)

	response := connectSSE(t, server)

	reader := bufio.NewReader(response.Body)

	// Read the initial connection event.
	eventType, _ := readSSEEvent(t, reader)

	if eventType != "connected" {
		t.Fatalf("expected connected event, got %s",
			eventType)
	}

	event := device.StateChangedEvent{
		DeviceID:      uuid.New(),
		PreviousState: device.StateAvailable,
		NewState:      device.StateInUse,
		Timestamp:     time.Now().UTC(),
	}

	hub.Publish(event)

	eventType, data := readSSEEvent(t, reader)

	if eventType != "device_state_changed" {
		t.Fatalf("unexpected event type: %s", eventType)
	}

	var received device.StateChangedEvent

	if err := json.Unmarshal([]byte(data), &received); err != nil {
		t.Fatal(err)
	}

	if received.DeviceID != event.DeviceID {
		t.Error("incorrect device ID")
	}

	if received.PreviousState != event.PreviousState {
		t.Error("incorrect previous state")
	}

	if received.NewState != event.NewState {
		t.Error("incorrect new state")
	}

	if !received.Timestamp.Equal(event.Timestamp) {
		t.Error("incorrect event timestamp")
	}
}

func TestSSEMultipleClients(t *testing.T) {
	hub := NewHub()
	server := setupSSEServer(t, hub)

	response1 := connectSSE(t, server)
	response2 := connectSSE(t, server)

	reader1 := bufio.NewReader(response1.Body)
	reader2 := bufio.NewReader(response2.Body)

	// Read initial connection events.
	for _, reader := range []*bufio.Reader{
		reader1, reader2,
	} {
		eventType, _ := readSSEEvent(t, reader)

		if eventType != "connected" {
			t.Fatalf("unexpected event: %s", eventType)
		}
	}

	event := device.StateChangedEvent{
		DeviceID:      uuid.New(),
		PreviousState: device.StateAvailable,
		NewState:      device.StateInactive,
		Timestamp:     time.Now().UTC(),
	}

	hub.Publish(event)

	for i, reader := range []*bufio.Reader{
		reader1, reader2,
	} {
		eventType, data := readSSEEvent(t, reader)

		if eventType != "device_state_changed" {
			t.Fatalf("client %d received incorrect event", i+1)
		}

		var received device.StateChangedEvent

		if err := json.Unmarshal([]byte(data), &received); err != nil {
			t.Fatal(err)
		}

		if received.DeviceID != event.DeviceID ||
			received.PreviousState != event.PreviousState ||
			received.NewState != event.NewState {
			t.Errorf("client %d received incorrect data", i+1)
		}
	}
}

func TestSSEClientDisconnect(t *testing.T) {
	hub := NewHub()
	server := setupSSEServer(t, hub)

	response := connectSSE(t, server)

	reader := bufio.NewReader(response.Body)

	eventType, _ := readSSEEvent(t, reader)

	if eventType != "connected" {
		t.Fatal("expected connected event")
	}

	hub.mu.Lock()
	count := len(hub.subscribers)
	hub.mu.Unlock()

	if count != 1 {
		t.Fatalf("expected 1 subscriber, got %d", count)
	}

	// Disconnect the HTTP client.
	if err := response.Body.Close(); err != nil {
		t.Fatal(err)
	}

	timeout := time.NewTimer(2 * time.Second)
	defer timeout.Stop()

	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		hub.mu.Lock()
		count = len(hub.subscribers)
		hub.mu.Unlock()

		if count == 0 {
			return
		}

		select {
		case <-timeout.C:
			t.Fatal("subscriber was not removed after disconnect")

		case <-ticker.C:
		}
	}
}
