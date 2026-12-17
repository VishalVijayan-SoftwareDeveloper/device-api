package database

import (
	"context"
	"fmt"
	"github.com/VishalVijayan-SoftwareDeveloper/device-api/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
	"net"
	"net/url"
	"time"
)

func NewPostgresPool(ctx context.Context, cfg *config.Config) (*pgxpool.Pool, error) {
	// Implementation for creating a new Postgres connection pool
	// using the provided configuration.
	connectionURL := url.URL{
		Scheme: "postgres",
		User: url.UserPassword(
			cfg.DBUser,
			cfg.DBPassword,
		),
		Host: net.JoinHostPort(cfg.DBHost, cfg.DBPort),
		Path: cfg.DBName,
	}
	query := url.Values{}
	query.Set("sslmode", cfg.DBSSLMode)
	connectionURL.RawQuery = query.Encode()

	poolConfig, err := pgxpool.ParseConfig(
		connectionURL.String(),
	)
	if err != nil {
		return nil, fmt.Errorf("parse database configuration: %w", err)
	}

	// Configure connection pool.
	poolConfig.MaxConns = 10
	poolConfig.MinConns = 2
	poolConfig.MaxConnLifetime = time.Hour
	poolConfig.MaxConnIdleTime = 30 * time.Minute

	//create connection pool
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("create database connection pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, nil

}
