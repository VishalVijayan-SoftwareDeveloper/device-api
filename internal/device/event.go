package device

import (
	"github.com/google/uuid"
	"time"
)

type StateChangedEvent struct {
	DeviceID      uuid.UUID `json:"device_id"`
	PreviousState State     `json:"previous_state"`
	NewState      State     `json:"new_state"`
	Timestamp     time.Time `json:"timestamp"`
}

type EventPublisher interface {
	Publish(event StateChangedEvent)
}
