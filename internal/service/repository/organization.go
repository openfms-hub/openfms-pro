package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Organization struct {
	ID        uuid.UUID
	TenantID  uuid.UUID
	ParentID  *uuid.UUID
	Name      string
	Code      string
	Type      string
	Status    string
	Path      string
	Depth     int
	CreatedAt time.Time
	UpdatedAt time.Time
}

type OrganizationRepository interface {
	List(ctx context.Context, tenantID uuid.UUID, orgType *string) ([]*Organization, error)
	ListFleets(ctx context.Context, tenantID uuid.UUID) ([]*Organization, error)
	GetByID(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*Organization, error)
	CreateFleet(ctx context.Context, org *Organization) error
	UpdateFleet(ctx context.Context, org *Organization) error
	DeleteFleet(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) error
}

type pgOrganizationRepository struct {
	db *sql.DB
}

func NewOrganizationRepository(db *sql.DB) OrganizationRepository {
	return &pgOrganizationRepository{db: db}
}

func (r *pgOrganizationRepository) List(ctx context.Context, tenantID uuid.UUID, orgType *string) ([]*Organization, error) {
	query := `
		SELECT id, tenant_id, parent_id, name, code, type, status, path, depth, created_at, updated_at
		FROM organizations
		WHERE tenant_id = $1`
	args := []any{tenantID}
	if orgType != nil && *orgType != "" {
		query += ` AND type = $2`
		args = append(args, *orgType)
	}
	query += ` ORDER BY path ASC, created_at DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list organizations: %w", err)
	}
	defer rows.Close()

	var organizations []*Organization
	for rows.Next() {
		org, err := scanOrganizationRow(rows)
		if err != nil {
			return nil, err
		}
		organizations = append(organizations, org)
	}
	return organizations, rows.Err()
}

func (r *pgOrganizationRepository) ListFleets(ctx context.Context, tenantID uuid.UUID) ([]*Organization, error) {
	orgType := "fleet"
	return r.List(ctx, tenantID, &orgType)
}

func (r *pgOrganizationRepository) GetByID(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*Organization, error) {
	org, err := r.scanOrganization(ctx, `
		SELECT id, tenant_id, parent_id, name, code, type, status, path, depth, created_at, updated_at
		FROM organizations
		WHERE tenant_id = $1 AND id = $2`, tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("get organization by id: %w", err)
	}
	return org, nil
}

func (r *pgOrganizationRepository) CreateFleet(ctx context.Context, org *Organization) error {
	if org.ID == uuid.Nil {
		org.ID = uuid.New()
	}
	if org.Code == "" {
		org.Code = "fleet-" + org.ID.String()
	}
	root, err := r.scanOrganization(ctx, `
		SELECT id, tenant_id, parent_id, name, code, type, status, path, depth, created_at, updated_at
		FROM organizations
		WHERE tenant_id = $1 AND code = 'root'`, org.TenantID)
	if err != nil {
		return fmt.Errorf("get root organization: %w", err)
	}

	org.ParentID = &root.ID
	org.Type = "fleet"
	if org.Status == "" {
		org.Status = "active"
	}
	org.Path = root.Path + "/" + org.Code
	org.Depth = root.Depth + 1

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO organizations (id, tenant_id, parent_id, name, code, type, status, path, depth)
		VALUES ($1, $2, $3, $4, $5, 'fleet', $6, $7, $8)`,
		org.ID, org.TenantID, org.ParentID, org.Name, org.Code, org.Status, org.Path, org.Depth,
	)
	if err != nil {
		return fmt.Errorf("insert fleet organization: %w", err)
	}
	return nil
}

func (r *pgOrganizationRepository) UpdateFleet(ctx context.Context, org *Organization) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE organizations
		SET name = $1, status = $2, updated_at = $3
		WHERE tenant_id = $4 AND id = $5 AND type = 'fleet'`,
		org.Name, org.Status, time.Now().UTC(), org.TenantID, org.ID,
	)
	if err != nil {
		return fmt.Errorf("update fleet organization: %w", err)
	}
	return checkRowsAffected(res)
}

func (r *pgOrganizationRepository) DeleteFleet(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE organizations
		SET status = 'archived', updated_at = $1
		WHERE tenant_id = $2 AND id = $3 AND type = 'fleet'`,
		time.Now().UTC(), tenantID, id,
	)
	if err != nil {
		return fmt.Errorf("archive fleet organization: %w", err)
	}
	return checkRowsAffected(res)
}

func (r *pgOrganizationRepository) scanOrganization(ctx context.Context, query string, args ...any) (*Organization, error) {
	row := r.db.QueryRowContext(ctx, query, args...)
	return scanOrganizationRow(row)
}

func scanOrganizationRow(scanner interface {
	Scan(dest ...any) error
}) (*Organization, error) {
	var org Organization
	if err := scanner.Scan(
		&org.ID,
		&org.TenantID,
		&org.ParentID,
		&org.Name,
		&org.Code,
		&org.Type,
		&org.Status,
		&org.Path,
		&org.Depth,
		&org.CreatedAt,
		&org.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &org, nil
}
