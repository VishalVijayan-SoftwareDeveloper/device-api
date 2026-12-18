package notification

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	hub *Hub
}

func NewHandler(hub *Hub) *Handler {
	return &Handler{
		hub: hub,
	}
}

// Subscribe godoc
// @Summary Subscribe to device state changes
// @Description Opens a long-lived Server-Sent Events connection.
// @Description A connected event confirms subscription establishment.
// @Description Device state change events contain device_id, previous_state, new_state and timestamp.
// @Description Notifications are sent only after successful database persistence.
// @Description Heartbeat comments are sent every 15 seconds.
// @Description Missed events are not stored or replayed.
// @Description Use curl -N or a browser EventSource client to consume the stream.
// @Tags Notifications
// @Produce text/event-stream
// @Success 200 {string} string "Server-Sent Events stream"
// @Router /events [get]
func (h *Handler) Subscribe(c *gin.Context) {
	ch := h.hub.Subscribe()
	defer h.hub.Unsubscribe(ch)

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("X-Accel-Buffering", "no")

	c.Status(http.StatusOK)

	// SSE connection is establishing
	c.SSEvent("connected", "subscribed")
	c.Writer.Flush()

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	ctx := c.Request.Context()

	for {
		select {
		case <-ctx.Done():
			return

		case event, ok := <-ch:
			if !ok {
				return
			}

			c.SSEvent("device_state_changed", event)
			c.Writer.Flush()

		case <-ticker.C:
			// Keep the connection alive.
			if _, err := fmt.Fprint(
				c.Writer,
				": heartbeat\n\n",
			); err != nil {
				return
			}

			c.Writer.Flush()
		}
	}
}
