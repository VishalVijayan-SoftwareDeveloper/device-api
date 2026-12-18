package device

import (
	"context"
	"github.com/google/uuid"
	"strings"
	"time"
)

type Service struct {
	repo      Repository
	publisher EventPublisher
}

func NewService(repo Repository, publisher EventPublisher) *Service {
	return &Service{
		repo:      repo,
		publisher: publisher,
	}

}

func (s *Service) Create(ctx context.Context, req CreateDeviceRequest) (*Device, error) {
	//validate name and brand
	name := strings.TrimSpace(req.Name)
	brand := strings.TrimSpace(req.Brand)

	if err := validateName(name); err != nil {
		return nil, err
	}

	if err := validateBrand(brand); err != nil {
		return nil, err
	}

	if err := validateState(req.State); err != nil {
		return nil, err
	}

	device := &Device{
		ID:    uuid.New(),
		Name:  req.Name,
		Brand: req.Brand,
		State: req.State,
	}

	err := s.repo.Create(ctx, device)
	if err != nil {
		return nil, err
	}

	return device, nil

}
func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*Device, error) {

	device, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return device, nil
}

func (s *Service) GetAll(ctx context.Context, filter DeviceFilter) ([]Device, error) {
	if filter.Brand != nil {
		brand := strings.TrimSpace(*filter.Brand)

		if err := validateBrand(brand); err != nil {
			return nil, err
		}

		filter.Brand = &brand
	}

	if filter.State != nil {
		if err := validateState(*filter.State); err != nil {
			return nil, err
		}
	}
	devices, err := s.repo.GetAll(ctx, filter)
	if err != nil {
		return nil, err
	}

	return devices, nil

}

func (s *Service) Update(ctx context.Context, id uuid.UUID, req UpdateDeviceRequest) (*Device, error) {

	patch := PatchDeviceRequest{
		Name:  &req.Name,
		Brand: &req.Brand,
		State: &req.State,
	}

	return s.update(ctx, id, patch)
}

func (s *Service) PartialUpdate(ctx context.Context, id uuid.UUID, req PatchDeviceRequest) (*Device, error) {

	if req.Name == nil &&
		req.Brand == nil &&
		req.State == nil {
		return nil, ErrEmptyUpdate
	}

	return s.update(ctx, id, req)
}

func (s *Service) update(ctx context.Context, id uuid.UUID, req PatchDeviceRequest) (*Device, error) {

	previous, updated, err := s.repo.Update(
		ctx,
		id,
		func(current *Device) error {

			// Validate and normalize the requested name.
			if req.Name != nil {
				name := strings.TrimSpace(*req.Name)

				if err := validateName(name); err != nil {
					return err
				}

				if current.State == StateInUse &&
					current.Name != name {
					return ErrDeviceInUse
				}

				current.Name = name
			}

			// Validate and normalize the requested brand.
			if req.Brand != nil {
				brand := strings.TrimSpace(*req.Brand)

				if err := validateBrand(brand); err != nil {
					return err
				}

				if current.State == StateInUse &&
					current.Brand != brand {
					return ErrDeviceInUse
				}

				current.Brand = brand
			}

			// Validate and update the device state.
			if req.State != nil {
				if err := validateState(*req.State); err != nil {
					return err
				}

				current.State = *req.State
			}

			return nil
		},
	)

	if err != nil {
		return nil, err
	}

	// Publish only after successful database commit.
	if previous.State != updated.State &&
		s.publisher != nil {

		s.publisher.Publish(StateChangedEvent{
			DeviceID:      updated.ID,
			PreviousState: previous.State,
			NewState:      updated.State,
			Timestamp:     time.Now().UTC(),
		})
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}
