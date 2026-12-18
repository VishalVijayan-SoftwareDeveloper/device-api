package device

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func setupTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")

	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not configured")
	}

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}

	// Prevent integration tests from using the application database.
	if cfg.ConnConfig.Database != "devices_test_db" {
		t.Fatal("integration tests require devices_test_db")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(pool.Close)

	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}

	_, err = pool.Exec(ctx, "TRUNCATE TABLE devices")
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			5*time.Second,
		)
		defer cancel()

		if _, err := pool.Exec(ctx, "TRUNCATE TABLE devices"); err != nil {
			t.Errorf("database cleanup failed: %v", err)
		}
	})

	return pool
}

func createTestDevice(
	t *testing.T,
	repo *PostgresRepository,
	name string,
	brand string,
	state State,
) *Device {
	t.Helper()

	d := &Device{
		ID:    uuid.New(),
		Name:  name,
		Brand: brand,
		State: state,
	}

	if err := repo.Create(context.Background(), d); err != nil {
		t.Fatal(err)
	}

	return d
}

func TestPostgresRepositoryCreateAndGet(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewPostgresRepository(pool)

	ctx := context.Background()

	d := createTestDevice(
		t,
		repo,
		"Router",
		"Cisco",
		StateAvailable,
	)

	if d.CreatedAt.IsZero() {
		t.Error("expected database-generated creation time")
	}

	result, err := repo.GetByID(ctx, d.ID)
	if err != nil {
		t.Fatal(err)
	}

	if result.ID != d.ID {
		t.Error("incorrect device ID")
	}

	if result.Name != d.Name {
		t.Error("incorrect device name")
	}

	if result.Brand != d.Brand {
		t.Error("incorrect device brand")
	}

	if result.State != d.State {
		t.Error("incorrect device state")
	}

	if !result.CreatedAt.Equal(d.CreatedAt) {
		t.Error("incorrect creation time")
	}
}

func TestPostgresRepositoryGetNotFound(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewPostgresRepository(pool)

	_, err := repo.GetByID(
		context.Background(),
		uuid.New(),
	)

	if !errors.Is(err, ErrDeviceNotFound) {
		t.Errorf("expected ErrDeviceNotFound, got %v", err)
	}
}

func TestPostgresRepositoryGetAll(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewPostgresRepository(pool)

	ctx := context.Background()

	d1 := createTestDevice(
		t, repo, "Router 1", "Cisco", StateAvailable,
	)

	d2 := createTestDevice(
		t, repo, "Router 2", "Cisco", StateInUse,
	)

	d3 := createTestDevice(
		t, repo, "Router 3", "TP-Link", StateAvailable,
	)

	cisco := "Cisco"
	available := StateAvailable
	inactive := StateInactive

	tests := []struct {
		name   string
		filter DeviceFilter
		want   []uuid.UUID
	}{
		{
			name:   "all devices",
			filter: DeviceFilter{},
			want:   []uuid.UUID{d1.ID, d2.ID, d3.ID},
		},
		{
			name: "filter by brand",
			filter: DeviceFilter{
				Brand: &cisco,
			},
			want: []uuid.UUID{d1.ID, d2.ID},
		},
		{
			name: "filter by state",
			filter: DeviceFilter{
				State: &available,
			},
			want: []uuid.UUID{d1.ID, d3.ID},
		},
		{
			name: "filter by brand and state",
			filter: DeviceFilter{
				Brand: &cisco,
				State: &available,
			},
			want: []uuid.UUID{d1.ID},
		},
		{
			name: "no matching devices",
			filter: DeviceFilter{
				State: &inactive,
			},
			want: []uuid.UUID{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			devices, err := repo.GetAll(ctx, tt.filter)
			if err != nil {
				t.Fatal(err)
			}

			if devices == nil {
				t.Fatal("expected a non-nil device slice")
			}

			if len(devices) != len(tt.want) {
				t.Fatalf("expected %d devices, got %d",
					len(tt.want), len(devices))
			}

			found := make(map[uuid.UUID]bool)

			for _, d := range devices {
				found[d.ID] = true
			}

			for _, id := range tt.want {
				if !found[id] {
					t.Errorf("expected device %s", id)
				}
			}
		})
	}
}

func TestPostgresRepositoryUpdate(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewPostgresRepository(pool)

	ctx := context.Background()

	d := createTestDevice(
		t, repo, "Router", "Cisco", StateAvailable,
	)

	previous, updated, err := repo.Update(
		ctx,
		d.ID,
		func(current *Device) error {
			current.Name = "Updated Router"
			current.Brand = "TP-Link"
			current.State = StateInactive
			return nil
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if previous.State != StateAvailable {
		t.Error("incorrect previous state")
	}

	if previous.Name != d.Name || previous.Brand != d.Brand {
		t.Error("incorrect previous device values")
	}

	if updated.State != StateInactive {
		t.Error("state was not updated")
	}

	if updated.Name != "Updated Router" {
		t.Error("name was not updated")
	}

	if updated.Brand != "TP-Link" {
		t.Error("brand was not updated")
	}

	if updated.ID != d.ID {
		t.Error("device ID changed")
	}

	if !updated.CreatedAt.Equal(d.CreatedAt) {
		t.Error("creation time changed")
	}

	// Verify that changes were actually persisted.
	persisted, err := repo.GetByID(ctx, d.ID)
	if err != nil {
		t.Fatal(err)
	}

	if persisted.Name != updated.Name ||
		persisted.Brand != updated.Brand ||
		persisted.State != updated.State {
		t.Error("database does not contain updated values")
	}
}

func TestPostgresRepositoryUpdateRollback(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewPostgresRepository(pool)

	ctx := context.Background()

	d := createTestDevice(
		t, repo, "Router", "Cisco", StateAvailable,
	)

	_, _, err := repo.Update(
		ctx,
		d.ID,
		func(current *Device) error {
			current.Name = "Invalid Update"
			current.State = StateInUse

			return ErrDeviceInUse
		},
	)

	if !errors.Is(err, ErrDeviceInUse) {
		t.Errorf("expected ErrDeviceInUse, got %v", err)
	}

	persisted, err := repo.GetByID(ctx, d.ID)
	if err != nil {
		t.Fatal(err)
	}

	if persisted.Name != d.Name {
		t.Error("name changed despite rollback")
	}

	if persisted.State != d.State {
		t.Error("state changed despite rollback")
	}
}

func TestPostgresRepositoryInvalidState(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewPostgresRepository(pool)

	ctx := context.Background()

	d := createTestDevice(
		t, repo, "Router", "Cisco", StateAvailable,
	)

	_, _, err := repo.Update(
		ctx,
		d.ID,
		func(current *Device) error {
			current.Name = "Should Not Persist"
			current.State = State("invalid-state")
			return nil
		},
	)

	if err == nil {
		t.Fatal("expected database constraint violation")
	}

	persisted, err := repo.GetByID(ctx, d.ID)
	if err != nil {
		t.Fatal(err)
	}

	if persisted.State != StateAvailable {
		t.Error("invalid state was persisted")
	}

	if persisted.Name != d.Name {
		t.Error("name changed despite failed SQL update")
	}
}

func TestPostgresRepositoryDelete(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewPostgresRepository(pool)

	ctx := context.Background()

	tests := []struct {
		name  string
		state State
		want  error
	}{
		{
			"delete available device",
			StateAvailable,
			nil,
		},
		{
			"delete inactive device",
			StateInactive,
			nil,
		},
		{
			"cannot delete in-use device",
			StateInUse,
			ErrDeviceInUse,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := createTestDevice(
				t, repo, "Router", "Cisco", tt.state,
			)

			err := repo.Delete(ctx, d.ID)

			if !errors.Is(err, tt.want) {
				t.Fatalf("expected %v, got %v", tt.want, err)
			}

			persisted, err := repo.GetByID(ctx, d.ID)

			if tt.want == nil {
				if !errors.Is(err, ErrDeviceNotFound) {
					t.Errorf("expected device to be deleted, got %v", err)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}

				if persisted.State != StateInUse {
					t.Error("in-use device was modified")
				}
			}
		})
	}
}

func TestPostgresRepositoryNotFound(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewPostgresRepository(pool)

	ctx := context.Background()
	id := uuid.New()

	_, _, err := repo.Update(
		ctx,
		id,
		func(current *Device) error {
			return nil
		},
	)

	if !errors.Is(err, ErrDeviceNotFound) {
		t.Errorf("expected ErrDeviceNotFound, got %v", err)
	}

	err = repo.Delete(ctx, id)

	if !errors.Is(err, ErrDeviceNotFound) {
		t.Errorf("expected ErrDeviceNotFound, got %v", err)
	}
}

func TestPostgresServiceStateChangeNotification(t *testing.T) {
	pool := setupTestDB(t)
	repo := NewPostgresRepository(pool)

	publisher := &mockPublisher{}
	service := NewService(repo, publisher)

	ctx := context.Background()

	d, err := service.Create(ctx, CreateDeviceRequest{
		Name:  "Router",
		Brand: "Cisco",
		State: StateAvailable,
	})

	if err != nil {
		t.Fatal(err)
	}

	state := StateInUse

	updated, err := service.PartialUpdate(
		ctx,
		d.ID,
		PatchDeviceRequest{
			State: &state,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if updated.State != StateInUse {
		t.Error("incorrect updated state")
	}

	persisted, err := repo.GetByID(ctx, d.ID)
	if err != nil {
		t.Fatal(err)
	}

	if persisted.State != StateInUse {
		t.Error("state was not persisted")
	}

	if len(publisher.events) != 1 {
		t.Fatalf("expected one event, got %d",
			len(publisher.events))
	}

	event := publisher.events[0]

	if event.DeviceID != d.ID ||
		event.PreviousState != StateAvailable ||
		event.NewState != StateInUse {
		t.Errorf("incorrect notification: %+v", event)
	}
}
