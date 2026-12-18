package device

import (
	"github.com/google/uuid"
	"time"
)

type StateChangedEvent struct {
	DeviceID      uuid.UUID `json:"device_id" format:"uuid" example:"550e8400-e29b-41d4-a716-446655440000"`
	PreviousState State     `json:"previous_state" enums:"available,in-use,inactive" example:"available"`
	NewState      State     `json:"new_state" enums:"available,in-use,inactive" example:"in-use"`
	Timestamp     time.Time `json:"timestamp" format:"date-time" example:"2026-12-18T10:00:00Z"`
}

type EventPublisher interface {
	Publish(event StateChangedEvent)
}
