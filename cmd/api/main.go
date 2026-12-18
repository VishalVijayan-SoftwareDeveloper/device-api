package main

import (
	"context"
	"github.com/VishalVijayan-SoftwareDeveloper/device-api/internal/config"
	"github.com/VishalVijayan-SoftwareDeveloper/device-api/internal/database"
	"github.com/VishalVijayan-SoftwareDeveloper/device-api/internal/device"
	"log/slog"
	"os"
	"time"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()

	if err != nil {
		logger.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := database.NewPostgresPool(ctx, cfg)
	if err != nil {
		logger.Error("failed to create database connection pool", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	logger.Info("Successfully connected to the database")

	repo := device.NewPostgresRepository(pool)

	service := device.NewService(
		repo,
		testPublisher{},
	)

	testCtx := context.Background()

	// Test 1: Create device.
	d, err := service.Create(
		testCtx,
		device.CreateDeviceRequest{
			Name:  "Test Router",
			Brand: "Cisco",
			State: device.StateAvailable,
		},
	)
	if err != nil {
		logger.Error("create failed", "error", err)
		return
	}

	logger.Info("device created", "device", d)

	// Test 2: Change state to in-use.
	state := device.StateInUse

	updated, err := service.PartialUpdate(
		testCtx,
		d.ID,
		device.PatchDeviceRequest{
			State: &state,
		},
	)
	if err != nil {
		logger.Error("update failed", "error", err)
		return
	}

	logger.Info("device updated", "device", updated)

	// Test 3: Attempt to rename an in-use device.
	name := "New Router"

	_, err = service.PartialUpdate(
		testCtx,
		d.ID,
		device.PatchDeviceRequest{
			Name: &name,
		},
	)

	logger.Info("rename in-use device", "error", err)

	// Test 4: Attempt to delete an in-use device.
	err = service.Delete(testCtx, d.ID)

	logger.Info("delete in-use device", "error", err)

	// Test 5: Change state back to available.
	state = device.StateAvailable

	_, err = service.PartialUpdate(
		testCtx,
		d.ID,
		device.PatchDeviceRequest{
			State: &state,
		},
	)
	if err != nil {
		logger.Error("update failed", "error", err)
		return
	}

	// Test 6: Delete available device.
	err = service.Delete(testCtx, d.ID)

	logger.Info("delete available device", "error", err)
}

type testPublisher struct{}

func (testPublisher) Publish(event device.StateChangedEvent) {
	slog.Info("state changed", "event", event)
}
