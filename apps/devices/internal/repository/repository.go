package repository

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"architecture-pro-warmhouse/apps/devices/internal/model"
)

var ErrNotFound = errors.New("not found")

type Repo struct {
	db *pgxpool.Pool
}

func Connect(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, errors.New("empty devices dsn")
	}
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("connect devices db: %w", err)
	}
	if err := db.Ping(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping devices db: %w", err)
	}
	return db, nil
}

func New(db *pgxpool.Pool) *Repo {
	return &Repo{db: db}
}

func (r *Repo) Migrate(ctx context.Context) error {
	_, err := r.db.Exec(ctx, `
CREATE TABLE IF NOT EXISTS devices (
	id uuid PRIMARY KEY,
	tenant_id uuid NOT NULL,
	type text NOT NULL,
	name text NOT NULL,
	status boolean NOT NULL,
	state text NOT NULL,
	created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS triggers (
	id uuid PRIMARY KEY,
	device_id uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
	type text NOT NULL,
	value double precision NOT NULL,
	created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS scenarios (
	id uuid PRIMARY KEY,
	device_id uuid NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
	trigger_id uuid NOT NULL REFERENCES triggers(id) ON DELETE CASCADE,
	state text NOT NULL,
	status boolean NOT NULL,
	created_at timestamptz NOT NULL DEFAULT now()
)`)
	return err
}

func (r *Repo) CreateDevice(ctx context.Context, d model.Device) (model.Device, error) {
	d.ID = newUUID()
	err := r.db.QueryRow(ctx, `
INSERT INTO devices (id, tenant_id, type, name, status, state)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id::text, tenant_id::text, type, name, status, state`,
		d.ID, d.TenantID, d.Type, d.Name, d.Status, d.State).Scan(&d.ID, &d.TenantID, &d.Type, &d.Name, &d.Status, &d.State)
	return d, err
}

func (r *Repo) ListDevices(ctx context.Context, tenantID string) ([]model.Device, error) {
	rows, err := r.db.Query(ctx, `SELECT id::text, tenant_id::text, type, name, status, state FROM devices WHERE tenant_id = $1 ORDER BY created_at`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Device
	for rows.Next() {
		var d model.Device
		if err := rows.Scan(&d.ID, &d.TenantID, &d.Type, &d.Name, &d.Status, &d.State); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *Repo) Device(ctx context.Context, id string) (model.Device, error) {
	var d model.Device
	err := r.db.QueryRow(ctx, `SELECT id::text, tenant_id::text, type, name, status, state FROM devices WHERE id = $1`, id).
		Scan(&d.ID, &d.TenantID, &d.Type, &d.Name, &d.Status, &d.State)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Device{}, ErrNotFound
	}
	return d, err
}

func (r *Repo) UpdateDevice(ctx context.Context, d model.Device) (model.Device, error) {
	err := r.db.QueryRow(ctx, `
UPDATE devices SET tenant_id=$2, type=$3, name=$4, status=$5, state=$6
WHERE id=$1 RETURNING id::text, tenant_id::text, type, name, status, state`,
		d.ID, d.TenantID, d.Type, d.Name, d.Status, d.State).Scan(&d.ID, &d.TenantID, &d.Type, &d.Name, &d.Status, &d.State)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Device{}, ErrNotFound
	}
	return d, err
}

func (r *Repo) PatchDevice(ctx context.Context, id string, patch map[string]any) (model.Device, error) {
	current, err := r.Device(ctx, id)
	if err != nil {
		return model.Device{}, err
	}
	if v, ok := patch["tenantId"]; ok {
		value, ok := v.(string)
		if !ok {
			return model.Device{}, errors.New("bad tenantId")
		}
		current.TenantID = value
	}
	if v, ok := patch["type"]; ok {
		value, ok := v.(string)
		if !ok {
			return model.Device{}, errors.New("bad type")
		}
		current.Type = value
	}
	if v, ok := patch["name"]; ok {
		value, ok := v.(string)
		if !ok {
			return model.Device{}, errors.New("bad name")
		}
		current.Name = value
	}
	if v, ok := patch["status"]; ok {
		value, ok := v.(bool)
		if !ok {
			return model.Device{}, errors.New("bad status")
		}
		current.Status = value
	}
	if v, ok := patch["state"]; ok {
		value, ok := v.(string)
		if !ok {
			return model.Device{}, errors.New("bad state")
		}
		current.State = value
	}
	return r.UpdateDevice(ctx, current)
}

func (r *Repo) CreateTrigger(ctx context.Context, t model.Trigger) (model.Trigger, error) {
	t.ID = newUUID()
	t.TriggerID = t.ID
	err := r.db.QueryRow(ctx, `
INSERT INTO triggers (id, device_id, type, value)
VALUES ($1, $2, $3, $4)
RETURNING id::text, device_id::text, type, value`, t.ID, t.DeviceID, t.Type, t.Value).
		Scan(&t.ID, &t.DeviceID, &t.Type, &t.Value)
	t.TriggerID = t.ID
	return t, err
}

func (r *Repo) ListTriggers(ctx context.Context) ([]model.Trigger, error) {
	rows, err := r.db.Query(ctx, `SELECT id::text, device_id::text, type, value FROM triggers ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Trigger
	for rows.Next() {
		var t model.Trigger
		if err := rows.Scan(&t.ID, &t.DeviceID, &t.Type, &t.Value); err != nil {
			return nil, err
		}
		t.TriggerID = t.ID
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *Repo) CreateScenario(ctx context.Context, s model.Scenario) (model.Scenario, error) {
	s.ID = newUUID()
	err := r.db.QueryRow(ctx, `
INSERT INTO scenarios (id, device_id, trigger_id, state, status)
VALUES ($1, $2, $3, $4, $5)
RETURNING id::text, device_id::text, trigger_id::text, state, status`, s.ID, s.DeviceID, s.TriggerID, s.State, s.Status).
		Scan(&s.ID, &s.DeviceID, &s.TriggerID, &s.State, &s.Status)
	return s, err
}

func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "00000000-0000-4000-8000-000000000000"
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func (r *Repo) ListScenarios(ctx context.Context, tenantID, deviceID string) ([]model.Scenario, error) {
	sql := `SELECT s.id::text, s.device_id::text, s.trigger_id::text, s.state, s.status
FROM scenarios s JOIN devices d ON d.id = s.device_id
WHERE d.tenant_id = $1`
	args := []any{tenantID}
	if deviceID != "" {
		sql += ` AND s.device_id = $2`
		args = append(args, deviceID)
	}
	rows, err := r.db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.Scenario
	for rows.Next() {
		var s model.Scenario
		if err := rows.Scan(&s.ID, &s.DeviceID, &s.TriggerID, &s.State, &s.Status); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *Repo) ApplyTrigger(ctx context.Context, triggerID string) error {
	rows, err := r.db.Query(ctx, `SELECT device_id::text, state, status FROM scenarios WHERE trigger_id = $1`, triggerID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var deviceID, state string
		var status bool
		if err := rows.Scan(&deviceID, &state, &status); err != nil {
			return err
		}
		if _, err := r.db.Exec(ctx, `UPDATE devices SET state=$2, status=$3 WHERE id=$1`, deviceID, state, status); err != nil {
			return err
		}
	}
	return rows.Err()
}
