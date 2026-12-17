package device

import (
	"context"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{
		pool: pool,
	}
}

var _ Repository = (*PostgresRepository)(nil)

func (r *PostgresRepository) Create(ctx context.Context, d *Device) error {

	query := `
		INSERT INTO devices (id, name, brand, state)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at
	`

	err := r.pool.QueryRow(
		ctx,
		query,
		d.ID,
		d.Name,
		d.Brand,
		d.State,
	).Scan(&d.CreatedAt)

	if err != nil {
		return fmt.Errorf("create device: %w", err)
	}

	return nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*Device, error) {

	query := `
		SELECT id, name, brand, state, created_at
		FROM devices
		WHERE id = $1
	`

	var d Device

	err := r.pool.QueryRow(
		ctx,
		query,
		id,
	).Scan(
		&d.ID,
		&d.Name,
		&d.Brand,
		&d.State,
		&d.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrDeviceNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("get device: %w", err)
	}

	return &d, nil
}

func (r *PostgresRepository) GetAll(ctx context.Context, filter DeviceFilter) ([]Device, error) {

	query := `
		SELECT id, name, brand, state, created_at
		FROM devices
		WHERE 1 = 1
	`

	args := make([]any, 0, 2)

	if filter.Brand != nil {
		args = append(args, *filter.Brand)
		query += fmt.Sprintf(
			" AND brand = $%d",
			len(args),
		)
	}

	if filter.State != nil {
		args = append(args, *filter.State)
		query += fmt.Sprintf(
			" AND state = $%d",
			len(args),
		)
	}

	query += " ORDER BY created_at DESC, id DESC"

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get devices: %w", err)
	}
	defer rows.Close()

	devices := make([]Device, 0)

	for rows.Next() {
		var d Device

		err := rows.Scan(
			&d.ID,
			&d.Name,
			&d.Brand,
			&d.State,
			&d.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan device: %w", err)
		}

		devices = append(devices, d)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate devices: %w", err)
	}

	return devices, nil
}

func (r *PostgresRepository) Update(ctx context.Context, id uuid.UUID, apply func(*Device) error) (*Device, *Device, error) {

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf(
			"begin update transaction: %w", err,
		)
	}
	defer tx.Rollback(context.Background())

	var current Device

	selectQuery := `
		SELECT id, name, brand, state, created_at
		FROM devices
		WHERE id = $1
		FOR UPDATE
	`

	err = tx.QueryRow(
		ctx,
		selectQuery,
		id,
	).Scan(
		&current.ID,
		&current.Name,
		&current.Brand,
		&current.State,
		&current.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, ErrDeviceNotFound
	}

	if err != nil {
		return nil, nil, fmt.Errorf(
			"get device for update: %w", err,
		)
	}

	previous := current

	if err := apply(&current); err != nil {
		return nil, nil, err
	}

	updateQuery := `
		UPDATE devices
		SET name = $1,
		    brand = $2,
		    state = $3
		WHERE id = $4
		RETURNING id, name, brand, state, created_at
	`

	err = tx.QueryRow(
		ctx,
		updateQuery,
		current.Name,
		current.Brand,
		current.State,
		id,
	).Scan(
		&current.ID,
		&current.Name,
		&current.Brand,
		&current.State,
		&current.CreatedAt,
	)

	if err != nil {
		return nil, nil, fmt.Errorf(
			"update device: %w", err,
		)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, fmt.Errorf(
			"commit device update: %w", err,
		)
	}

	return &previous, &current, nil
}

func (r *PostgresRepository) Delete(ctx context.Context, id uuid.UUID) error {

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf(
			"begin delete transaction: %w", err,
		)
	}
	defer tx.Rollback(context.Background())

	var state State

	err = tx.QueryRow(
		ctx,
		`SELECT state FROM devices
		 WHERE id = $1 FOR UPDATE`,
		id,
	).Scan(&state)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrDeviceNotFound
	}

	if err != nil {
		return fmt.Errorf(
			"get device for deletion: %w", err,
		)
	}

	if state == StateInUse {
		return ErrDeviceInUse
	}

	_, err = tx.Exec(
		ctx,
		"DELETE FROM devices WHERE id = $1",
		id,
	)

	if err != nil {
		return fmt.Errorf("delete device: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf(
			"commit device deletion: %w", err,
		)
	}

	return nil
}
