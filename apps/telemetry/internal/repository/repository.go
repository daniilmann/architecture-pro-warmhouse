package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"architecture-pro-warmhouse/apps/telemetry/internal/model"
)

type TelemetryCachedRepository struct {
	db     *pgxpool.Pool
	buffer chan model.DeviceValue
	batch  int
}

func Connect(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, errors.New("empty telemetry dsn")
	}
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("connect telemetry db: %w", err)
	}
	if err := db.Ping(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping telemetry db: %w", err)
	}
	return db, nil
}

func NewTelemetryCachedRepository(db *pgxpool.Pool, capacity, batch int) *TelemetryCachedRepository {
	if capacity <= 0 {
		capacity = 256
	}
	if batch <= 0 {
		batch = 32
	}
	return &TelemetryCachedRepository{
		db:     db,
		buffer: make(chan model.DeviceValue, capacity),
		batch:  batch,
	}
}

func (r *TelemetryCachedRepository) Migrate(ctx context.Context) error {
	_, err := r.db.Exec(ctx, `
CREATE TABLE IF NOT EXISTS telemetry (
	device_id uuid NOT NULL,
	occurred_at timestamptz NOT NULL,
	value real NOT NULL,
	PRIMARY KEY (device_id, occurred_at)
)`)
	return err
}

func (r *TelemetryCachedRepository) Save(ctx context.Context, value model.DeviceValue) error {
	select {
	case r.buffer <- value:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	default:
		return r.flush(ctx, []model.DeviceValue{value})
	}
}

func (r *TelemetryCachedRepository) Run(ctx context.Context) error {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	batch := make([]model.DeviceValue, 0, r.batch)
	for {
		select {
		case <-ctx.Done():
			if len(batch) > 0 {
				return r.flush(context.Background(), batch)
			}
			return ctx.Err()
		case value := <-r.buffer:
			batch = append(batch, value)
			if len(batch) >= r.batch {
				if err := r.flush(ctx, batch); err != nil {
					return err
				}
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) == 0 {
				continue
			}
			if err := r.flush(ctx, batch); err != nil {
				return err
			}
			batch = batch[:0]
		}
	}
}

func (r *TelemetryCachedRepository) flush(ctx context.Context, values []model.DeviceValue) error {
	if len(values) == 0 {
		return nil
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, value := range values {
		if _, err := tx.Exec(ctx,
			`INSERT INTO telemetry (device_id, occurred_at, value) VALUES ($1, $2, $3)`,
			value.DeviceID, value.OccurredAt, value.Value,
		); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
