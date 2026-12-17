package device

import (
	"context"
	"github.com/google/uuid"
)

type Repository interface {
	Create(ctx context.Context, device *Device) error
	GetByID(ctx context.Context, id uuid.UUID) (*Device, error)
	GetAll(ctx context.Context, filter DeviceFilter) ([]Device, error)
	Update(ctx context.Context, id uuid.UUID, apply func(*Device) error) (*Device, *Device, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
