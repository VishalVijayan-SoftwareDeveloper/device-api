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
