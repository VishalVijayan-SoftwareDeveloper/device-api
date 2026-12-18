package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/VishalVijayan-SoftwareDeveloper/device-api/internal/config"
	"github.com/VishalVijayan-SoftwareDeveloper/device-api/internal/database"
	"github.com/VishalVijayan-SoftwareDeveloper/device-api/internal/device"
	"github.com/VishalVijayan-SoftwareDeveloper/device-api/internal/server"
)

func main() {
	logger := slog.New(
		slog.NewJSONHandler(os.Stdout, nil),
	)

	if err := run(logger); err != nil {
		logger.Error("application failed", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Initialize database.
	dbCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	pool, err := database.NewPostgresPool(dbCtx, cfg)
	cancel()

	if err != nil {
		return err
	}
	defer pool.Close()

	logger.Info("Successfully connected to the database")

	// Dependency injection.
	repo := device.NewPostgresRepository(pool)

	service := device.NewService(repo, nil)

	handler := device.NewHandler(service, logger)

	router := server.NewRouter(handler, pool)

	// HTTP server configuration.
	httpServer := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Listen for shutdown signals.
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	serverErrors := make(chan error, 1)

	go func() {
		logger.Info(
			"HTTP server started",
			"address", httpServer.Addr,
		)

		serverErrors <- httpServer.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}

	case <-ctx.Done():
		logger.Info("shutting down HTTP server")

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			_ = httpServer.Close()
			return err
		}
	}

	logger.Info("application stopped")

	return nil
}
