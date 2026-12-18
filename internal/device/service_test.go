package device

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

type mockRepository struct {
	device    Device
	updateErr error
	createErr error
}

func (m *mockRepository) Create(
	ctx context.Context,
	d *Device,
) error {
	if m.createErr != nil {
		return m.createErr
	}

	d.CreatedAt = time.Now().UTC()
	m.device = *d

	return nil
}

func (m *mockRepository) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (*Device, error) {
	if m.device.ID != id {
		return nil, ErrDeviceNotFound
	}

	d := m.device
	return &d, nil
}

func (m *mockRepository) GetAll(
	ctx context.Context,
	filter DeviceFilter,
) ([]Device, error) {
	if m.device.ID == uuid.Nil {
		return []Device{}, nil
	}

	return []Device{m.device}, nil
}

func (m *mockRepository) Update(
	ctx context.Context,
	id uuid.UUID,
	apply func(*Device) error,
) (*Device, *Device, error) {

	if m.device.ID != id {
		return nil, nil, ErrDeviceNotFound
	}

	previous := m.device
	current := m.device

	if err := apply(&current); err != nil {
		return nil, nil, err
	}

	if m.updateErr != nil {
		return nil, nil, m.updateErr
	}

	m.device = current

	return &previous, &current, nil
}

func (m *mockRepository) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {
	if m.device.ID != id {
		return ErrDeviceNotFound
	}

	if m.device.State == StateInUse {
		return ErrDeviceInUse
	}

	m.device = Device{}

	return nil
}

var _ Repository = (*mockRepository)(nil)

type mockPublisher struct {
	events []StateChangedEvent
}

func (m *mockPublisher) Publish(event StateChangedEvent) {
	m.events = append(m.events, event)
}

func TestServiceCreate(t *testing.T) {
	repo := &mockRepository{}
	publisher := &mockPublisher{}
	service := NewService(repo, publisher)

	req := CreateDeviceRequest{
		Name:  "Router",
		Brand: "Cisco",
		State: StateAvailable,
	}

	d, err := service.Create(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}

	if d.ID == uuid.Nil {
		t.Error("expected a generated device ID")
	}

	if d.Name != req.Name {
		t.Errorf("expected name %s, got %s", req.Name, d.Name)
	}

	if d.Brand != req.Brand {
		t.Errorf("expected brand %s, got %s", req.Brand, d.Brand)
	}

	if d.State != StateAvailable {
		t.Errorf("unexpected state: %s", d.State)
	}

	if d.CreatedAt.IsZero() {
		t.Error("expected creation time")
	}

	if len(publisher.events) != 0 {
		t.Error("device creation should not publish a state change event")
	}
}

func TestServiceCreateInvalidDevice(t *testing.T) {
	tests := []struct {
		name string
		req  CreateDeviceRequest
		want error
	}{
		{
			name: "invalid name",
			req: CreateDeviceRequest{
				Name:  "",
				Brand: "Cisco",
				State: StateAvailable,
			},
			want: ErrInvalidName,
		},
		{
			name: "invalid brand",
			req: CreateDeviceRequest{
				Name:  "Router",
				Brand: "",
				State: StateAvailable,
			},
			want: ErrInvalidBrand,
		},
		{
			name: "invalid state",
			req: CreateDeviceRequest{
				Name:  "Router",
				Brand: "Cisco",
				State: State("unknown"),
			},
			want: ErrInvalidState,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockRepository{}
			service := NewService(repo, nil)

			_, err := service.Create(context.Background(), tt.req)

			if !errors.Is(err, tt.want) {
				t.Errorf("expected %v, got %v", tt.want, err)
			}

			if repo.device.ID != uuid.Nil {
				t.Error("invalid device should not be persisted")
			}
		})
	}
}

func TestServiceUpdateInUseDevice(t *testing.T) {
	newName := "New Router"
	newBrand := "New Brand"
	available := StateAvailable

	tests := []struct {
		name string
		req  PatchDeviceRequest
		want error
	}{
		{
			name: "cannot change name",
			req: PatchDeviceRequest{
				Name: &newName,
			},
			want: ErrDeviceInUse,
		},
		{
			name: "cannot change brand",
			req: PatchDeviceRequest{
				Brand: &newBrand,
			},
			want: ErrDeviceInUse,
		},
		{
			name: "can change state",
			req: PatchDeviceRequest{
				State: &available,
			},
		},
		{
			name: "cannot rename while changing state",
			req: PatchDeviceRequest{
				Name:  &newName,
				State: &available,
			},
			want: ErrDeviceInUse,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := Device{
				ID:        uuid.New(),
				Name:      "Router",
				Brand:     "Cisco",
				State:     StateInUse,
				CreatedAt: time.Now().UTC(),
			}

			repo := &mockRepository{device: d}
			publisher := &mockPublisher{}
			service := NewService(repo, publisher)

			_, err := service.PartialUpdate(
				context.Background(),
				d.ID,
				tt.req,
			)

			if !errors.Is(err, tt.want) {
				t.Errorf("expected %v, got %v", tt.want, err)
			}

			if tt.want != nil {
				if repo.device != d {
					t.Error("rejected update modified the device")
				}

				if len(publisher.events) != 0 {
					t.Error("rejected update published an event")
				}
			} else {
				if repo.device.State != available {
					t.Error("expected state to be available")
				}

				if len(publisher.events) != 1 {
					t.Error("expected one state change event")
				}
			}
		})
	}
}

func TestServiceStateChangeNotification(t *testing.T) {
	d := Device{
		ID:        uuid.New(),
		Name:      "Router",
		Brand:     "Cisco",
		State:     StateAvailable,
		CreatedAt: time.Now().UTC(),
	}

	repo := &mockRepository{device: d}
	publisher := &mockPublisher{}
	service := NewService(repo, publisher)

	newState := StateInUse

	updated, err := service.PartialUpdate(
		context.Background(),
		d.ID,
		PatchDeviceRequest{
			State: &newState,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if updated.State != StateInUse {
		t.Errorf("unexpected state: %s", updated.State)
	}

	if !updated.CreatedAt.Equal(d.CreatedAt) {
		t.Error("creation time should not change")
	}

	if len(publisher.events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(publisher.events))
	}

	event := publisher.events[0]

	if event.DeviceID != d.ID {
		t.Error("incorrect device ID in event")
	}

	if event.PreviousState != StateAvailable {
		t.Error("incorrect previous state")
	}

	if event.NewState != StateInUse {
		t.Error("incorrect new state")
	}

	if event.Timestamp.IsZero() {
		t.Error("expected event timestamp")
	}
}

func TestServiceNoNotificationOnPersistenceFailure(t *testing.T) {
	dbErr := errors.New("database update failed")

	d := Device{
		ID:        uuid.New(),
		Name:      "Router",
		Brand:     "Cisco",
		State:     StateAvailable,
		CreatedAt: time.Now().UTC(),
	}

	repo := &mockRepository{
		device:    d,
		updateErr: dbErr,
	}

	publisher := &mockPublisher{}
	service := NewService(repo, publisher)

	newState := StateInUse

	_, err := service.PartialUpdate(
		context.Background(),
		d.ID,
		PatchDeviceRequest{
			State: &newState,
		},
	)

	if !errors.Is(err, dbErr) {
		t.Errorf("expected database error, got %v", err)
	}

	if len(publisher.events) != 0 {
		t.Error("event published despite persistence failure")
	}

	if repo.device.State != StateAvailable {
		t.Error("device state should remain unchanged")
	}
}

func TestServiceNoNotificationWithoutStateChange(t *testing.T) {
	d := Device{
		ID:        uuid.New(),
		Name:      "Router",
		Brand:     "Cisco",
		State:     StateAvailable,
		CreatedAt: time.Now().UTC(),
	}

	repo := &mockRepository{device: d}
	publisher := &mockPublisher{}
	service := NewService(repo, publisher)

	state := StateAvailable
	name := "Updated Router"

	_, err := service.PartialUpdate(
		context.Background(),
		d.ID,
		PatchDeviceRequest{
			State: &state,
			Name:  &name,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if repo.device.Name != name {
		t.Error("expected name to be updated")
	}

	if len(publisher.events) != 0 {
		t.Error("unchanged state should not publish an event")
	}
}

func TestServiceEmptyPartialUpdate(t *testing.T) {
	service := NewService(&mockRepository{}, nil)

	_, err := service.PartialUpdate(
		context.Background(),
		uuid.New(),
		PatchDeviceRequest{},
	)

	if !errors.Is(err, ErrEmptyUpdate) {
		t.Errorf("expected ErrEmptyUpdate, got %v", err)
	}
}
