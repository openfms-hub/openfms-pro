package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

type Role struct {
	ID                  uuid.UUID    `json:"id"`
	Name                string       `json:"name"`
	TenantID            string       `json:"tenant_id"`
	TenantUUID          uuid.UUID    `json:"-"`
	Code                string       `json:"code"`
	Description         string       `json:"description,omitempty"`
	IsSystem            bool         `json:"is_system"`
	Status              string       `json:"status"`
	Permissions         []Permission `json:"permissions,omitempty"`
	PermissionCount     int          `json:"permission_count"`
	AccountBindingCount int          `json:"account_binding_count"`
	CreatedAt           time.Time    `json:"created_at"`
	UpdatedAt           time.Time    `json:"updated_at"`
}

type Permission struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Module      string    `json:"module"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

type RoleListFilter struct {
	Page                  PageRequest
	Keyword, Status, Sort string
}
type PermissionListFilter struct{ Module, Keyword string }
type AccountRoleBinding struct {
	RoleID    uuid.UUID  `json:"role_id"`
	RoleCode  string     `json:"role_code"`
	RoleName  string     `json:"role_name"`
	ScopeType string     `json:"scope_type"`
	ScopeID   *uuid.UUID `json:"scope_id"`
	ScopeName string     `json:"scope_name,omitempty"`
}

type RoleRepository interface {
	Create(ctx context.Context, r *Role) error
	GetByID(ctx context.Context, id uuid.UUID) (*Role, error)
	List(ctx context.Context, tenantID string) ([]*Role, error)
	AssignPermissions(ctx context.Context, roleID uuid.UUID, permissionIDs []uuid.UUID) error
	GetUserPermissions(ctx context.Context, userID uuid.UUID) ([]string, error)
	ListManagement(ctx context.Context, tenantID uuid.UUID, filter RoleListFilter) (*PagedResult[*Role], error)
	GetManagementDetail(ctx context.Context, tenantID, roleID uuid.UUID) (*Role, error)
	CreateManagement(ctx context.Context, tenantID, actorID uuid.UUID, role *Role) error
	UpdateManagement(ctx context.Context, tenantID, actorID, roleID uuid.UUID, name, description string) (*Role, error)
	Archive(ctx context.Context, tenantID, actorID, roleID uuid.UUID) error
	ListPermissions(ctx context.Context, filter PermissionListFilter) ([]Permission, error)
	ReplacePermissions(ctx context.Context, tenantID, actorID, roleID uuid.UUID, permissionIDs []uuid.UUID) error
	ListAccountRoleBindings(ctx context.Context, tenantID, accountID uuid.UUID) ([]AccountRoleBinding, error)
	ReplaceAccountRoleBindings(ctx context.Context, tenantID, actorID, accountID uuid.UUID, bindings []AccountRoleBinding) error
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
		INSERT INTO roles (id, name, code, tenant_uuid, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $5)`,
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
		SELECT id, name, tenant_uuid::text, tenant_uuid, COALESCE(code, name), created_at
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
		SELECT id, name, tenant_uuid::text, tenant_uuid, COALESCE(code, name), created_at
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

var roleCodePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9._-]{1,63}$`)

func (r *pgRoleRepository) ListManagement(ctx context.Context, tenantID uuid.UUID, filter RoleListFilter) (*PagedResult[*Role], error) {
	page := filter.Page.Normalize()
	where := []string{"r.tenant_uuid=$1"}
	args := []any{tenantID}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		args = append(args, keyword)
		i := len(args)
		where = append(where, fmt.Sprintf(`(r.name ILIKE '%%'||$%d||'%%' OR r.code ILIKE '%%'||$%d||'%%' OR COALESCE(r.description,'') ILIKE '%%'||$%d||'%%')`, i, i, i))
	}
	if filter.Status != "" {
		args = append(args, filter.Status)
		where = append(where, fmt.Sprintf("r.status=$%d", len(args)))
	}
	order := map[string]string{"name:asc": "r.name ASC", "name:desc": "r.name DESC", "code:asc": "r.code ASC", "code:desc": "r.code DESC", "created_at:asc": "r.created_at ASC", "created_at:desc": "r.created_at DESC", "updated_at:asc": "r.updated_at ASC", "updated_at:desc": "r.updated_at DESC"}[filter.Sort]
	if order == "" {
		order = "r.is_system DESC,r.name ASC"
	}
	clause := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM roles r WHERE "+clause, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count roles: %w", err)
	}
	args = append(args, page.PageSize, page.Offset())
	query := fmt.Sprintf(`SELECT r.id,r.name,r.tenant_uuid::text,r.tenant_uuid,r.code,COALESCE(r.description,''),r.is_system,r.status,r.created_at,r.updated_at,(SELECT COUNT(*) FROM account_roles ar WHERE ar.tenant_id=r.tenant_uuid AND ar.role_id=r.id),(SELECT COUNT(*) FROM role_permissions rp WHERE rp.role_id=r.id) FROM roles r WHERE %s ORDER BY %s LIMIT $%d OFFSET $%d`, clause, order, len(args)-1, len(args))
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list roles: %w", err)
	}
	defer rows.Close()
	items := make([]*Role, 0)
	for rows.Next() {
		role, err := scanManagementRole(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, role)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return &PagedResult[*Role]{Items: items, Pagination: NewPagination(page, total)}, nil
}

func (r *pgRoleRepository) GetManagementDetail(ctx context.Context, tenantID, roleID uuid.UUID) (*Role, error) {
	role, err := scanManagementRole(r.db.QueryRowContext(ctx, `SELECT r.id,r.name,r.tenant_uuid::text,r.tenant_uuid,r.code,COALESCE(r.description,''),r.is_system,r.status,r.created_at,r.updated_at,(SELECT COUNT(*) FROM account_roles ar WHERE ar.tenant_id=r.tenant_uuid AND ar.role_id=r.id),(SELECT COUNT(*) FROM role_permissions rp WHERE rp.role_id=r.id) FROM roles r WHERE r.tenant_uuid=$1 AND r.id=$2`, tenantID, roleID))
	if err != nil {
		return nil, roleScanError(err)
	}
	permissions, err := r.rolePermissions(ctx, tenantID, roleID)
	if err != nil {
		return nil, err
	}
	role.Permissions = permissions
	return role, nil
}

func (r *pgRoleRepository) CreateManagement(ctx context.Context, tenantID, actorID uuid.UUID, role *Role) error {
	role.Name = strings.TrimSpace(role.Name)
	role.Code = strings.TrimSpace(role.Code)
	role.Description = strings.TrimSpace(role.Description)
	if role.Name == "" || !roleCodePattern.MatchString(role.Code) {
		return ErrInvalidArgument
	}
	if role.ID == uuid.Nil {
		role.ID = uuid.New()
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now().UTC()
	_, err = tx.ExecContext(ctx, `INSERT INTO roles(id,name,tenant_uuid,code,description,is_system,status,created_at,updated_at) VALUES($1,$2,$3,$4,NULLIF($5,''),false,'active',$6,$6)`, role.ID, role.Name, tenantID, role.Code, role.Description, now)
	if err != nil {
		return roleWriteError(err)
	}
	role.TenantUUID = tenantID
	role.TenantID = tenantID.String()
	role.Status = "active"
	role.CreatedAt = now
	role.UpdatedAt = now
	if err = writeAudit(ctx, tx, tenantID, actorID, "role.created", "role", role.ID, nil, auditRole(role), nil); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *pgRoleRepository) UpdateManagement(ctx context.Context, tenantID, actorID, roleID uuid.UUID, name, description string) (*Role, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrInvalidArgument
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	before, err := getRoleAudit(ctx, tx, tenantID, roleID, true)
	if err != nil {
		return nil, err
	}
	if before["is_system"].(bool) {
		return nil, ErrSystemRoleProtected
	}
	if before["status"] == "archived" {
		return nil, ErrRoleArchived
	}
	_, err = tx.ExecContext(ctx, `UPDATE roles SET name=$1,description=NULLIF($2,''),updated_at=NOW() WHERE tenant_uuid=$3 AND id=$4`, name, strings.TrimSpace(description), tenantID, roleID)
	if err != nil {
		return nil, roleWriteError(err)
	}
	after := cloneMap(before)
	after["name"] = name
	after["description"] = strings.TrimSpace(description)
	if err = writeAudit(ctx, tx, tenantID, actorID, "role.updated", "role", roleID, before, after, nil); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetManagementDetail(ctx, tenantID, roleID)
}

func (r *pgRoleRepository) Archive(ctx context.Context, tenantID, actorID, roleID uuid.UUID) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	before, err := getRoleAudit(ctx, tx, tenantID, roleID, true)
	if err != nil {
		return err
	}
	if before["is_system"].(bool) {
		return ErrSystemRoleProtected
	}
	if before["status"] == "archived" {
		return ErrRoleArchived
	}
	var count int
	if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM account_roles WHERE tenant_id=$1 AND role_id=$2`, tenantID, roleID).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return ErrRoleInUse
	}
	_, err = tx.ExecContext(ctx, `UPDATE roles SET status='archived',updated_at=NOW() WHERE tenant_uuid=$1 AND id=$2`, tenantID, roleID)
	if err != nil {
		return err
	}
	after := cloneMap(before)
	after["status"] = "archived"
	if err = writeAudit(ctx, tx, tenantID, actorID, "role.archived", "role", roleID, before, after, nil); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *pgRoleRepository) ListPermissions(ctx context.Context, filter PermissionListFilter) ([]Permission, error) {
	where := []string{"1=1"}
	args := []any{}
	if filter.Module != "" {
		args = append(args, filter.Module)
		where = append(where, fmt.Sprintf("module=$%d", len(args)))
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		args = append(args, keyword)
		i := len(args)
		where = append(where, fmt.Sprintf(`(code ILIKE '%%'||$%d||'%%' OR name ILIKE '%%'||$%d||'%%' OR COALESCE(description,'') ILIKE '%%'||$%d||'%%')`, i, i, i))
	}
	rows, err := r.db.QueryContext(ctx, `SELECT id,name,COALESCE(code,name),COALESCE(module,''),COALESCE(description,''),created_at FROM permissions WHERE `+strings.Join(where, " AND ")+` ORDER BY module,code`, args...)
	if err != nil {
		return nil, fmt.Errorf("list permissions: %w", err)
	}
	defer rows.Close()
	items := make([]Permission, 0)
	for rows.Next() {
		var p Permission
		if err = rows.Scan(&p.ID, &p.Name, &p.Code, &p.Module, &p.Description, &p.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}

func (r *pgRoleRepository) ReplacePermissions(ctx context.Context, tenantID, actorID, roleID uuid.UUID, permissionIDs []uuid.UUID) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	role, err := getRoleAudit(ctx, tx, tenantID, roleID, true)
	if err != nil {
		return err
	}
	if role["is_system"].(bool) {
		return ErrSystemRoleProtected
	}
	if role["status"] == "archived" {
		return ErrRoleArchived
	}
	ids := uniqueUUIDs(permissionIDs)
	if len(ids) > 0 {
		var count int
		if err = tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM permissions WHERE id=ANY($1)`, ids).Scan(&count); err != nil {
			return err
		}
		if count != len(ids) {
			return ErrInvalidArgument
		}
	}
	before, err := permissionCodesTx(ctx, tx, roleID)
	if err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM role_permissions WHERE role_id=$1`, roleID); err != nil {
		return err
	}
	for _, id := range ids {
		if _, err = tx.ExecContext(ctx, `INSERT INTO role_permissions(role_id,permission_id) VALUES($1,$2)`, roleID, id); err != nil {
			return err
		}
	}
	after, err := permissionCodesTx(ctx, tx, roleID)
	if err != nil {
		return err
	}
	if err = writeAudit(ctx, tx, tenantID, actorID, "role.permissions_replaced", "role", roleID, map[string]any{"permissions": before}, map[string]any{"permissions": after}, nil); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *pgRoleRepository) ListAccountRoleBindings(ctx context.Context, tenantID, accountID uuid.UUID) ([]AccountRoleBinding, error) {
	var exists bool
	if err := r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM accounts WHERE tenant_id=$1 AND id=$2)`, tenantID, accountID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrNotFound
	}
	rows, err := r.db.QueryContext(ctx, `SELECT ar.role_id,r.code,r.name,ar.scope_type,ar.scope_id,COALESCE(o.name,'') FROM account_roles ar JOIN roles r ON r.id=ar.role_id AND r.tenant_uuid=ar.tenant_id LEFT JOIN organizations o ON o.id=ar.scope_id AND o.tenant_id=ar.tenant_id WHERE ar.tenant_id=$1 AND ar.account_id=$2 ORDER BY r.name,ar.scope_type,o.name`, tenantID, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]AccountRoleBinding, 0)
	for rows.Next() {
		var b AccountRoleBinding
		if err = rows.Scan(&b.RoleID, &b.RoleCode, &b.RoleName, &b.ScopeType, &b.ScopeID, &b.ScopeName); err != nil {
			return nil, err
		}
		items = append(items, b)
	}
	return items, rows.Err()
}

func (r *pgRoleRepository) ReplaceAccountRoleBindings(ctx context.Context, tenantID, actorID, accountID uuid.UUID, bindings []AccountRoleBinding) error {
	if actorID == accountID {
		return ErrAccountSelfProtected
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var status string
	if err = tx.QueryRowContext(ctx, `SELECT status FROM accounts WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, tenantID, accountID).Scan(&status); err != nil {
		return roleScanError(err)
	}
	if status == "locked" {
		return ErrAccountLocked
	}
	normalized, err := validateRoleBindings(ctx, tx, tenantID, bindings)
	if err != nil {
		return err
	}
	before, err := listBindingsTx(ctx, tx, tenantID, accountID)
	if err != nil {
		return err
	}
	if err = ensureTenantAdministratorRemains(ctx, tx, tenantID, accountID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM account_roles WHERE tenant_id=$1 AND account_id=$2`, tenantID, accountID); err != nil {
		return err
	}
	for _, b := range normalized {
		if _, err = tx.ExecContext(ctx, `INSERT INTO account_roles(tenant_id,account_id,role_id,scope_type,scope_id) VALUES($1,$2,$3,$4,$5)`, tenantID, accountID, b.RoleID, b.ScopeType, b.ScopeID); err != nil {
			return err
		}
	}
	after, err := listBindingsTx(ctx, tx, tenantID, accountID)
	if err != nil {
		return err
	}
	if err = writeAudit(ctx, tx, tenantID, actorID, "account.role_bindings_replaced", "account", accountID, map[string]any{"bindings": before}, map[string]any{"bindings": after}, nil); err != nil {
		return err
	}
	return tx.Commit()
}

func scanManagementRole(s interface{ Scan(...any) error }) (*Role, error) {
	role := &Role{}
	if err := s.Scan(&role.ID, &role.Name, &role.TenantID, &role.TenantUUID, &role.Code, &role.Description, &role.IsSystem, &role.Status, &role.CreatedAt, &role.UpdatedAt, &role.AccountBindingCount, &role.PermissionCount); err != nil {
		return nil, roleScanError(err)
	}
	return role, nil
}
func roleScanError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
func roleWriteError(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return ErrRoleCodeConflict
	}
	return err
}
func auditRole(r *Role) map[string]any {
	return map[string]any{"name": r.Name, "code": r.Code, "description": r.Description, "is_system": r.IsSystem, "status": r.Status}
}
func getRoleAudit(ctx context.Context, tx *sql.Tx, tenantID, roleID uuid.UUID, lock bool) (map[string]any, error) {
	q := `SELECT name,code,COALESCE(description,''),is_system,status FROM roles WHERE tenant_uuid=$1 AND id=$2`
	if lock {
		q += " FOR UPDATE"
	}
	var name, code, description, status string
	var system bool
	if err := tx.QueryRowContext(ctx, q, tenantID, roleID).Scan(&name, &code, &description, &system, &status); err != nil {
		return nil, roleScanError(err)
	}
	return map[string]any{"name": name, "code": code, "description": description, "is_system": system, "status": status}, nil
}
func (r *pgRoleRepository) rolePermissions(ctx context.Context, tenantID, roleID uuid.UUID) ([]Permission, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT p.id,p.name,COALESCE(p.code,p.name),COALESCE(p.module,''),COALESCE(p.description,''),p.created_at FROM permissions p JOIN role_permissions rp ON rp.permission_id=p.id JOIN roles r ON r.id=rp.role_id WHERE r.tenant_uuid=$1 AND r.id=$2 ORDER BY p.module,p.code`, tenantID, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]Permission, 0)
	for rows.Next() {
		var p Permission
		if err = rows.Scan(&p.ID, &p.Name, &p.Code, &p.Module, &p.Description, &p.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	return items, rows.Err()
}
func uniqueUUIDs(ids []uuid.UUID) []uuid.UUID {
	seen := map[uuid.UUID]struct{}{}
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if id == uuid.Nil {
			continue
		}
		if _, ok := seen[id]; !ok {
			seen[id] = struct{}{}
			out = append(out, id)
		}
	}
	return out
}
func permissionCodesTx(ctx context.Context, tx *sql.Tx, roleID uuid.UUID) ([]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT COALESCE(p.code,p.name) FROM permissions p JOIN role_permissions rp ON rp.permission_id=p.id WHERE rp.role_id=$1 ORDER BY 1`, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var code string
		if err = rows.Scan(&code); err != nil {
			return nil, err
		}
		out = append(out, code)
	}
	return out, rows.Err()
}
func validateRoleBindings(ctx context.Context, tx *sql.Tx, tenantID uuid.UUID, bindings []AccountRoleBinding) ([]AccountRoleBinding, error) {
	seen := map[string]struct{}{}
	out := make([]AccountRoleBinding, 0, len(bindings))
	for _, b := range bindings {
		if b.ScopeType != "tenant" && b.ScopeType != "organization" {
			return nil, ErrInvalidRoleBinding
		}
		if b.ScopeType == "tenant" && b.ScopeID != nil {
			return nil, ErrInvalidRoleBinding
		}
		if b.ScopeType == "organization" && b.ScopeID == nil {
			return nil, ErrInvalidRoleBinding
		}
		var active bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM roles WHERE tenant_uuid=$1 AND id=$2 AND status='active')`, tenantID, b.RoleID).Scan(&active); err != nil {
			return nil, err
		}
		if !active {
			return nil, ErrInvalidRoleBinding
		}
		if b.ScopeType == "organization" {
			if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM organizations WHERE tenant_id=$1 AND id=$2 AND status='active')`, tenantID, *b.ScopeID).Scan(&active); err != nil {
				return nil, err
			}
			if !active {
				return nil, ErrInvalidRoleBinding
			}
		}
		scope := ""
		if b.ScopeID != nil {
			scope = b.ScopeID.String()
		}
		key := b.RoleID.String() + "|" + b.ScopeType + "|" + scope
		if _, ok := seen[key]; !ok {
			seen[key] = struct{}{}
			out = append(out, b)
		}
	}
	return out, nil
}
func listBindingsTx(ctx context.Context, tx *sql.Tx, tenantID, accountID uuid.UUID) ([]map[string]any, error) {
	rows, err := tx.QueryContext(ctx, `SELECT role_id,scope_type,scope_id FROM account_roles WHERE tenant_id=$1 AND account_id=$2 ORDER BY role_id,scope_type,scope_id NULLS FIRST`, tenantID, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var roleID uuid.UUID
		var scopeType string
		var scopeID *uuid.UUID
		if err = rows.Scan(&roleID, &scopeType, &scopeID); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"role_id": roleID, "scope_type": scopeType, "scope_id": scopeID})
	}
	return out, rows.Err()
}
