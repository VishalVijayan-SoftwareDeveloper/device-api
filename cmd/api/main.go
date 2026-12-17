package main

import (
	"context"
	"github.com/VishalVijayan-SoftwareDeveloper/device-api/internal/config"
	"github.com/VishalVijayan-SoftwareDeveloper/device-api/internal/database"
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
}
