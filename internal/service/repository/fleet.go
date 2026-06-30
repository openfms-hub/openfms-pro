package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Fleet struct {
	ID          uuid.UUID
	Name        string
	Description string
	TenantID    string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type FleetRepository interface {
	Create(ctx context.Context, f *Fleet) error
	GetByID(ctx context.Context, id uuid.UUID) (*Fleet, error)
	List(ctx context.Context, tenantID string) ([]*Fleet, error)
	Update(ctx context.Context, f *Fleet) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type pgFleetRepository struct {
	db *sql.DB
}

func NewFleetRepository(db *sql.DB) FleetRepository {
	return &pgFleetRepository{db: db}
}

func (r *pgFleetRepository) Create(ctx context.Context, f *Fleet) error {
	if f.ID == uuid.Nil {
		f.ID = uuid.New()
	}
	if f.TenantID == "" {
		f.TenantID = "default"
	}
	now := time.Now().UTC()
	f.CreatedAt = now
	f.UpdatedAt = now

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO fleets (id, name, description, tenant_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		f.ID, f.Name, f.Description, f.TenantID, f.CreatedAt, f.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert fleet: %w", err)
	}
	return nil
}

func (r *pgFleetRepository) GetByID(ctx context.Context, id uuid.UUID) (*Fleet, error) {
	f, err := r.scanFleet(ctx, `SELECT id, name, description, tenant_id, created_at, updated_at FROM fleets WHERE id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("get fleet by id: %w", err)
	}
	return f, nil
}

func (r *pgFleetRepository) List(ctx context.Context, tenantID string) ([]*Fleet, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, description, tenant_id, created_at, updated_at
		FROM fleets WHERE tenant_id = $1 ORDER BY created_at DESC`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list fleets: %w", err)
	}
	defer rows.Close()

	var fleets []*Fleet
	for rows.Next() {
		f, err := scanFleetRow(rows)
		if err != nil {
			return nil, err
		}
		fleets = append(fleets, f)
	}
	return fleets, rows.Err()
}

func (r *pgFleetRepository) Update(ctx context.Context, f *Fleet) error {
	f.UpdatedAt = time.Now().UTC()
	res, err := r.db.ExecContext(ctx, `
		UPDATE fleets SET name = $1, description = $2, tenant_id = $3, updated_at = $4
		WHERE id = $5`,
		f.Name, f.Description, f.TenantID, f.UpdatedAt, f.ID,
	)
	if err != nil {
		return fmt.Errorf("update fleet: %w", err)
	}
	return checkRowsAffected(res)
}

func (r *pgFleetRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM fleets WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete fleet: %w", err)
	}
	return checkRowsAffected(res)
}

func (r *pgFleetRepository) scanFleet(ctx context.Context, query string, args ...any) (*Fleet, error) {
	row := r.db.QueryRowContext(ctx, query, args...)
	return scanFleetRow(row)
}

func scanFleetRow(scanner interface {
	Scan(dest ...any) error
}) (*Fleet, error) {
	var f Fleet
	err := scanner.Scan(&f.ID, &f.Name, &f.Description, &f.TenantID, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &f, nil
}
