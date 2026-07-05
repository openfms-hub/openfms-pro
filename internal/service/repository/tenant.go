package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Tenant struct {
	ID              uuid.UUID
	Slug            string
	Name            string
	Status          string
	DefaultLocale   string
	DefaultTimezone string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type TenantRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*Tenant, error)
	GetBySlug(ctx context.Context, slug string) (*Tenant, error)
	Default(ctx context.Context) (*Tenant, error)
}

type pgTenantRepository struct {
	db *sql.DB
}

func NewTenantRepository(db *sql.DB) TenantRepository {
	return &pgTenantRepository{db: db}
}

func (r *pgTenantRepository) GetByID(ctx context.Context, id uuid.UUID) (*Tenant, error) {
	tenant, err := r.scanTenant(ctx, `
		SELECT id, slug, name, status, default_locale, default_timezone, created_at, updated_at
		FROM tenants
		WHERE id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("get tenant by id: %w", err)
	}
	return tenant, nil
}

func (r *pgTenantRepository) GetBySlug(ctx context.Context, slug string) (*Tenant, error) {
	tenant, err := r.scanTenant(ctx, `
		SELECT id, slug, name, status, default_locale, default_timezone, created_at, updated_at
		FROM tenants
		WHERE slug = $1`, slug)
	if err != nil {
		return nil, fmt.Errorf("get tenant by slug: %w", err)
	}
	return tenant, nil
}

func (r *pgTenantRepository) Default(ctx context.Context) (*Tenant, error) {
	return r.GetBySlug(ctx, "default")
}

func (r *pgTenantRepository) scanTenant(ctx context.Context, query string, args ...any) (*Tenant, error) {
	row := r.db.QueryRowContext(ctx, query, args...)
	return scanTenantRow(row)
}

func scanTenantRow(scanner interface {
	Scan(dest ...any) error
}) (*Tenant, error) {
	var tenant Tenant
	if err := scanner.Scan(
		&tenant.ID,
		&tenant.Slug,
		&tenant.Name,
		&tenant.Status,
		&tenant.DefaultLocale,
		&tenant.DefaultTimezone,
		&tenant.CreatedAt,
		&tenant.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &tenant, nil
}
