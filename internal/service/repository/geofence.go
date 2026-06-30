package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Geofence struct {
	ID        uuid.UUID
	Name      string
	Geometry  string
	TenantID  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type GeofenceRepository interface {
	Create(ctx context.Context, g *Geofence) error
	GetByID(ctx context.Context, id uuid.UUID) (*Geofence, error)
	List(ctx context.Context, tenantID string) ([]*Geofence, error)
	Update(ctx context.Context, g *Geofence) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type pgGeofenceRepository struct {
	db *sql.DB
}

func NewGeofenceRepository(db *sql.DB) GeofenceRepository {
	return &pgGeofenceRepository{db: db}
}

func (r *pgGeofenceRepository) Create(ctx context.Context, g *Geofence) error {
	if g.ID == uuid.Nil {
		g.ID = uuid.New()
	}
	if g.TenantID == "" {
		g.TenantID = "default"
	}
	now := time.Now().UTC()
	g.CreatedAt = now
	g.UpdatedAt = now

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO geofences (id, name, geometry, tenant_id, created_at, updated_at)
		VALUES ($1, $2, ST_GeomFromText($3, 4326), $4, $5, $6)`,
		g.ID, g.Name, g.Geometry, g.TenantID, g.CreatedAt, g.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert geofence: %w", err)
	}
	return nil
}

func (r *pgGeofenceRepository) GetByID(ctx context.Context, id uuid.UUID) (*Geofence, error) {
	g, err := r.scanGeofence(ctx, `SELECT id, name, ST_AsText(geometry), tenant_id, created_at, updated_at FROM geofences WHERE id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("get geofence by id: %w", err)
	}
	return g, nil
}

func (r *pgGeofenceRepository) List(ctx context.Context, tenantID string) ([]*Geofence, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, ST_AsText(geometry), tenant_id, created_at, updated_at
		FROM geofences WHERE tenant_id = $1 ORDER BY created_at DESC`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list geofences: %w", err)
	}
	defer rows.Close()

	var geofences []*Geofence
	for rows.Next() {
		g, err := scanGeofenceRow(rows)
		if err != nil {
			return nil, err
		}
		geofences = append(geofences, g)
	}
	return geofences, rows.Err()
}

func (r *pgGeofenceRepository) Update(ctx context.Context, g *Geofence) error {
	g.UpdatedAt = time.Now().UTC()
	res, err := r.db.ExecContext(ctx, `
		UPDATE geofences SET name = $1, geometry = ST_GeomFromText($2, 4326), tenant_id = $3, updated_at = $4
		WHERE id = $5`,
		g.Name, g.Geometry, g.TenantID, g.UpdatedAt, g.ID,
	)
	if err != nil {
		return fmt.Errorf("update geofence: %w", err)
	}
	return checkRowsAffected(res)
}

func (r *pgGeofenceRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM geofences WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete geofence: %w", err)
	}
	return checkRowsAffected(res)
}

func (r *pgGeofenceRepository) scanGeofence(ctx context.Context, query string, args ...any) (*Geofence, error) {
	row := r.db.QueryRowContext(ctx, query, args...)
	return scanGeofenceRow(row)
}

func scanGeofenceRow(scanner interface {
	Scan(dest ...any) error
}) (*Geofence, error) {
	var g Geofence
	err := scanner.Scan(&g.ID, &g.Name, &g.Geometry, &g.TenantID, &g.CreatedAt, &g.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &g, nil
}
