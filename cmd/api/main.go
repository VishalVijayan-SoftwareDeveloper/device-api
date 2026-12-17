package main

import (
	"context"
	"github.com/VishalVijayan-SoftwareDeveloper/device-api/internal/config"
	"github.com/VishalVijayan-SoftwareDeveloper/device-api/internal/database"
	"github.com/VishalVijayan-SoftwareDeveloper/device-api/internal/device"
	"github.com/google/uuid"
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
	newDevice := &device.Device{
		ID:    uuid.New(),
		Name:  "Test Router",
		Brand: "Cisco",
		State: device.StateAvailable,
	}

	if err := repo.Create(ctx, newDevice); err != nil {
		logger.Error("failed to create device", "error", err)
		return
	}

	logger.Info("device created", "device", newDevice)

	result, err := repo.GetByID(ctx, newDevice.ID)
	if err != nil {
		logger.Error("failed to get device", "error", err)
		return
	}

	logger.Info("device retrieved", "device", result)

	brand := "Cisco"

	devices, err := repo.GetAll(ctx, device.DeviceFilter{
		Brand: &brand,
	})
	if err != nil {
		logger.Error("failed to get devices", "error", err)
		return
	}

	logger.Info("devices retrieved", "devices", devices)
}
