package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type Role struct {
	ID         uuid.UUID
	Name       string
	TenantID   string
	TenantUUID uuid.UUID
	Code       string
	CreatedAt  time.Time
}

type Permission struct {
	ID          uuid.UUID
	Name        string
	Description string
	CreatedAt   time.Time
}

type RoleRepository interface {
	Create(ctx context.Context, r *Role) error
	GetByID(ctx context.Context, id uuid.UUID) (*Role, error)
	List(ctx context.Context, tenantID string) ([]*Role, error)
	AssignPermissions(ctx context.Context, roleID uuid.UUID, permissionIDs []uuid.UUID) error
	GetUserPermissions(ctx context.Context, userID uuid.UUID) ([]string, error)
}

type pgRoleRepository struct {
	db *sql.DB
}

func NewRoleRepository(db *sql.DB) RoleRepository {
	return &pgRoleRepository{db: db}
}

func (r *pgRoleRepository) Create(ctx context.Context, role *Role) error {
	if role.ID == uuid.Nil {
		role.ID = uuid.New()
	}
	tenantID, err := r.resolveRoleTenantID(ctx, role.TenantID)
	if err != nil {
		return err
	}
	if role.Code == "" {
		role.Code = role.Name
	}
	role.CreatedAt = time.Now().UTC()

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO roles (id, name, code, tenant_uuid, tenant_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $4::text, $5, $5)`,
		role.ID, role.Name, role.Code, tenantID, role.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert role: %w", err)
	}
	role.TenantUUID = tenantID
	role.TenantID = tenantID.String()
	return nil
}

func (r *pgRoleRepository) GetByID(ctx context.Context, id uuid.UUID) (*Role, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, name, COALESCE(tenant_uuid::text, tenant_id), tenant_uuid, COALESCE(code, name), created_at
		FROM roles
		WHERE id = $1`, id)
	var role Role
	err := row.Scan(&role.ID, &role.Name, &role.TenantID, &role.TenantUUID, &role.Code, &role.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get role by id: %w", err)
	}
	return &role, nil
}

func (r *pgRoleRepository) List(ctx context.Context, tenantID string) ([]*Role, error) {
	resolvedTenantID, err := r.resolveRoleTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, name, COALESCE(tenant_uuid::text, tenant_id), tenant_uuid, COALESCE(code, name), created_at
		FROM roles
		WHERE tenant_uuid = $1
		ORDER BY created_at DESC`, resolvedTenantID)
	if err != nil {
		return nil, fmt.Errorf("list roles: %w", err)
	}
	defer rows.Close()

	roles := make([]*Role, 0)
	for rows.Next() {
		var role Role
		if err := rows.Scan(&role.ID, &role.Name, &role.TenantID, &role.TenantUUID, &role.Code, &role.CreatedAt); err != nil {
			return nil, err
		}
		roles = append(roles, &role)
	}
	return roles, rows.Err()
}

func (r *pgRoleRepository) AssignPermissions(ctx context.Context, roleID uuid.UUID, permissionIDs []uuid.UUID) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	for _, pid := range permissionIDs {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO role_permissions (role_id, permission_id) VALUES ($1, $2)
			ON CONFLICT DO NOTHING`, roleID, pid)
		if err != nil {
			return fmt.Errorf("assign permission: %w", err)
		}
	}

	return tx.Commit()
}

func (r *pgRoleRepository) GetUserPermissions(ctx context.Context, userID uuid.UUID) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT COALESCE(p.code, p.name) FROM permissions p
		JOIN role_permissions rp ON rp.permission_id = p.id
		JOIN account_roles ar ON ar.role_id = rp.role_id
		JOIN accounts account ON account.id = ar.account_id AND account.tenant_id = ar.tenant_id
		WHERE ar.account_id = $1
		  AND account.status = 'active'`, userID)
	if err != nil {
		return nil, fmt.Errorf("get user permissions: %w", err)
	}
	defer rows.Close()

	var perms []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		perms = append(perms, name)
	}
	return perms, rows.Err()
}

func (r *pgRoleRepository) resolveRoleTenantID(ctx context.Context, tenantID string) (uuid.UUID, error) {
	if tenantID == "" {
		tenantID = "default"
	}
	if parsed, err := uuid.Parse(tenantID); err == nil {
		return parsed, nil
	}
	tenant, err := NewTenantRepository(r.db).GetBySlug(ctx, tenantID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("resolve role tenant: %w", err)
	}
	return tenant.ID, nil
}
