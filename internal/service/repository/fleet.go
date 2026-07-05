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
	Code        string
	Path        string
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
	db   *sql.DB
	orgs OrganizationRepository
}

func NewFleetRepository(db *sql.DB) FleetRepository {
	return &pgFleetRepository{db: db, orgs: NewOrganizationRepository(db)}
}

func (r *pgFleetRepository) Create(ctx context.Context, f *Fleet) error {
	if f.ID == uuid.Nil {
		f.ID = uuid.New()
	}
	tenantID, err := r.resolveTenantID(ctx, f.TenantID)
	if err != nil {
		return err
	}

	org := &Organization{
		ID:       f.ID,
		TenantID: tenantID,
		Name:     f.Name,
		Code:     f.Code,
		Status:   "active",
	}
	if err := r.orgs.CreateFleet(ctx, org); err != nil {
		return err
	}
	f.TenantID = tenantID.String()
	f.Code = org.Code
	f.Path = org.Path
	return nil
}

func (r *pgFleetRepository) GetByID(ctx context.Context, id uuid.UUID) (*Fleet, error) {
	f, err := r.scanFleet(ctx, `
		SELECT
			org.id,
			org.name,
			COALESCE(org.metadata->>'description', ''),
			org.tenant_id::text,
			org.code,
			org.path,
			org.created_at,
			org.updated_at
		FROM organizations org
		WHERE org.id = $1 AND org.type = 'fleet'`, id)
	if err != nil {
		return nil, fmt.Errorf("get fleet by id: %w", err)
	}
	return f, nil
}

func (r *pgFleetRepository) List(ctx context.Context, tenantID string) ([]*Fleet, error) {
	resolvedTenantID, err := r.resolveTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			org.id,
			org.name,
			COALESCE(org.metadata->>'description', ''),
			org.tenant_id::text,
			org.code,
			org.path,
			org.created_at,
			org.updated_at
		FROM organizations org
		WHERE org.tenant_id = $1 AND org.type = 'fleet'
		ORDER BY org.path ASC, org.created_at DESC`, resolvedTenantID)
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
	tenantID, err := r.resolveTenantID(ctx, f.TenantID)
	if err != nil {
		return err
	}
	res, err := r.db.ExecContext(ctx, `
		UPDATE organizations
		SET name = $1,
		    metadata = jsonb_set(metadata, '{description}', to_jsonb($2::text), true),
		    updated_at = $3
		WHERE tenant_id = $4 AND id = $5 AND type = 'fleet'`,
		f.Name, f.Description, time.Now().UTC(), tenantID, f.ID,
	)
	if err != nil {
		return fmt.Errorf("update fleet: %w", err)
	}
	return checkRowsAffected(res)
}

func (r *pgFleetRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE organizations
		SET status = 'archived', updated_at = $1
		WHERE id = $2 AND type = 'fleet'`, time.Now().UTC(), id)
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
	err := scanner.Scan(&f.ID, &f.Name, &f.Description, &f.TenantID, &f.Code, &f.Path, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &f, nil
}

func (r *pgFleetRepository) resolveTenantID(ctx context.Context, tenantID string) (uuid.UUID, error) {
	if tenantID == "" {
		tenantID = "default"
	}
	if parsed, err := uuid.Parse(tenantID); err == nil {
		return parsed, nil
	}
	tenant, err := NewTenantRepository(r.db).GetBySlug(ctx, tenantID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("resolve fleet tenant: %w", err)
	}
	return tenant.ID, nil
}
