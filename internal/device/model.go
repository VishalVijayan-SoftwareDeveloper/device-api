package device

import (
	"github.com/google/uuid"
	"time"
)

type State string

const (
	StateAvailable State = "available"
	StateInUse     State = "in-use"
	StateInactive  State = "inactive"
)

func (s State) IsValid() bool {
	switch s {
	case StateAvailable, StateInUse, StateInactive:
		return true
	default:
		return false
	}
}

type Device struct {
	ID        uuid.UUID `json:"id" format:"uuid" example:"550e8400-e29b-41d4-a716-446655440000"`
	Name      string    `json:"name" example:"Router 001"`
	Brand     string    `json:"brand" example:"Cisco"`
	State     State     `json:"state" enums:"available,in-use,inactive" example:"available"`
	CreatedAt time.Time `json:"created_at" format:"date-time" example:"2026-12-18T10:00:00Z"`
}
