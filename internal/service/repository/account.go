package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

var accountUsernamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{2,63}$`)

type Account struct {
	ID           uuid.UUID  `json:"id"`
	TenantID     uuid.UUID  `json:"tenant_id"`
	TenantSlug   string     `json:"tenant_slug"`
	Username     string     `json:"username"`
	Email        string     `json:"email,omitempty"`
	Phone        string     `json:"phone,omitempty"`
	DisplayName  string     `json:"display_name,omitempty"`
	Locale       string     `json:"locale"`
	Timezone     string     `json:"timezone"`
	Status       string     `json:"status"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
	AuthVersion  int        `json:"-"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	RoleCodes    []string   `json:"role_codes"`
	ScopeTypes   []string   `json:"scope_types"`
	Permissions  []string   `json:"permissions,omitempty"`
	PasswordHash string     `json:"-"`
}

type AccountListFilter struct {
	Page           PageRequest
	Keyword        string
	Status         string
	RoleCode       string
	RoleID         *uuid.UUID
	ScopeType      string
	OrganizationID *uuid.UUID
	Sort           string
}

type AccountProfileUpdate struct {
	DisplayName string
	Email       string
	Phone       string
	Locale      string
	Timezone    string
}

type AccountRepository interface {
	ListManagement(ctx context.Context, tenantID uuid.UUID, filter AccountListFilter) (*PagedResult[*Account], error)
	GetDetail(ctx context.Context, tenantID, accountID uuid.UUID) (*Account, error)
	GetAuthStateByUsername(ctx context.Context, username string) (*Account, error)
	GetAuthStateByID(ctx context.Context, accountID uuid.UUID) (*Account, error)
	CreateAccount(ctx context.Context, actorID uuid.UUID, account *Account) error
	UpdateProfile(ctx context.Context, tenantID, actorID, accountID uuid.UUID, update AccountProfileUpdate) (*Account, error)
	Disable(ctx context.Context, tenantID, actorID, accountID uuid.UUID) error
	Enable(ctx context.Context, tenantID, actorID, accountID uuid.UUID) error
	ResetPassword(ctx context.Context, tenantID, actorID, accountID uuid.UUID, passwordHash string) error
	UpdateLastLogin(ctx context.Context, tenantID, accountID uuid.UUID, occurredAt time.Time) error
}

type pgAccountRepository struct{ db *sql.DB }

func NewAccountRepository(db *sql.DB) AccountRepository { return &pgAccountRepository{db: db} }

func (r *pgAccountRepository) ListManagement(ctx context.Context, tenantID uuid.UUID, filter AccountListFilter) (*PagedResult[*Account], error) {
	page := filter.Page.Normalize()
	where := []string{"a.tenant_id = $1"}
	args := []any{tenantID}
	add := func(condition string, value any) {
		args = append(args, value)
		where = append(where, fmt.Sprintf(condition, len(args)))
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		args = append(args, keyword)
		index := len(args)
		where = append(where, fmt.Sprintf(`(a.username ILIKE '%%' || $%d || '%%' OR COALESCE(a.display_name, '') ILIKE '%%' || $%d || '%%' OR COALESCE(a.email, '') ILIKE '%%' || $%d || '%%')`, index, index, index))
	}
	if filter.Status != "" {
		add("a.status = $%d", filter.Status)
	}
	if filter.RoleCode != "" {
		add("EXISTS (SELECT 1 FROM account_roles ar JOIN roles r ON r.id = ar.role_id WHERE ar.tenant_id = a.tenant_id AND ar.account_id = a.id AND r.code = $%d)", filter.RoleCode)
	}
	if filter.RoleID != nil {
		add("EXISTS (SELECT 1 FROM account_roles ar WHERE ar.tenant_id = a.tenant_id AND ar.account_id = a.id AND ar.role_id = $%d)", *filter.RoleID)
	}
	if filter.ScopeType != "" {
		add("EXISTS (SELECT 1 FROM account_roles ar WHERE ar.tenant_id = a.tenant_id AND ar.account_id = a.id AND ar.scope_type = $%d)", filter.ScopeType)
	}
	if filter.OrganizationID != nil {
		add("EXISTS (SELECT 1 FROM account_roles ar WHERE ar.tenant_id = a.tenant_id AND ar.account_id = a.id AND ar.scope_type = 'organization' AND ar.scope_id = $%d)", *filter.OrganizationID)
	}
	order := map[string]string{"username:asc": "a.username ASC", "username:desc": "a.username DESC", "display_name:asc": "a.display_name ASC NULLS LAST", "display_name:desc": "a.display_name DESC NULLS LAST", "created_at:asc": "a.created_at ASC", "created_at:desc": "a.created_at DESC", "updated_at:asc": "a.updated_at ASC", "updated_at:desc": "a.updated_at DESC", "last_login_at:asc": "a.last_login_at ASC NULLS LAST", "last_login_at:desc": "a.last_login_at DESC NULLS LAST"}[filter.Sort]
	if order == "" {
		order = "a.created_at DESC"
	}
	clause := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM accounts a WHERE "+clause, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count accounts: %w", err)
	}
	args = append(args, page.PageSize, page.Offset())
	query := fmt.Sprintf(`SELECT a.id, a.tenant_id, t.slug, a.username, COALESCE(a.email,''), COALESCE(a.phone,''), COALESCE(a.display_name,''), COALESCE(a.locale,t.default_locale), COALESCE(a.timezone,t.default_timezone), a.status, a.last_login_at, a.created_at, a.updated_at,
		COALESCE((SELECT json_agg(code)::text FROM (SELECT DISTINCT r.code FROM account_roles ar JOIN roles r ON r.id=ar.role_id WHERE ar.tenant_id=a.tenant_id AND ar.account_id=a.id ORDER BY r.code) roles), '[]'),
		COALESCE((SELECT json_agg(scope_type)::text FROM (SELECT DISTINCT ar.scope_type FROM account_roles ar WHERE ar.tenant_id=a.tenant_id AND ar.account_id=a.id ORDER BY ar.scope_type) scopes), '[]')
		FROM accounts a JOIN tenants t ON t.id=a.tenant_id WHERE %s ORDER BY %s LIMIT $%d OFFSET $%d`, clause, order, len(args)-1, len(args))
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list accounts: %w", err)
	}
	defer rows.Close()
	items := make([]*Account, 0)
	for rows.Next() {
		a, err := scanAccountPublic(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &PagedResult[*Account]{Items: items, Pagination: NewPagination(page, total)}, nil
}

func (r *pgAccountRepository) GetDetail(ctx context.Context, tenantID, accountID uuid.UUID) (*Account, error) {
	a, err := scanAccountPublic(r.db.QueryRowContext(ctx, `SELECT a.id,a.tenant_id,t.slug,a.username,COALESCE(a.email,''),COALESCE(a.phone,''),COALESCE(a.display_name,''),COALESCE(a.locale,t.default_locale),COALESCE(a.timezone,t.default_timezone),a.status,a.last_login_at,a.created_at,a.updated_at,
		COALESCE((SELECT json_agg(code)::text FROM (SELECT DISTINCT r.code FROM account_roles ar JOIN roles r ON r.id=ar.role_id WHERE ar.tenant_id=a.tenant_id AND ar.account_id=a.id ORDER BY r.code) roles), '[]'),
		COALESCE((SELECT json_agg(scope_type)::text FROM (SELECT DISTINCT ar.scope_type FROM account_roles ar WHERE ar.tenant_id=a.tenant_id AND ar.account_id=a.id ORDER BY ar.scope_type) scopes), '[]')
		FROM accounts a JOIN tenants t ON t.id=a.tenant_id WHERE a.tenant_id=$1 AND a.id=$2`, tenantID, accountID))
	if err != nil {
		return nil, accountScanError("get account", err)
	}
	rows, err := r.db.QueryContext(ctx, `SELECT DISTINCT p.code FROM permissions p JOIN role_permissions rp ON rp.permission_id=p.id JOIN account_roles ar ON ar.role_id=rp.role_id WHERE ar.tenant_id=$1 AND ar.account_id=$2 ORDER BY p.code`, tenantID, accountID)
	if err != nil {
		return nil, fmt.Errorf("list account permissions: %w", err)
	}
	defer rows.Close()
	a.Permissions = []string{}
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		a.Permissions = append(a.Permissions, code)
	}
	return a, rows.Err()
}

func (r *pgAccountRepository) GetAuthStateByUsername(ctx context.Context, username string) (*Account, error) {
	return r.scanAuth(r.db.QueryRowContext(ctx, authAccountSQL+" WHERE a.username=$1", strings.TrimSpace(username)))
}
func (r *pgAccountRepository) GetAuthStateByID(ctx context.Context, id uuid.UUID) (*Account, error) {
	return r.scanAuth(r.db.QueryRowContext(ctx, authAccountSQL+" WHERE a.id=$1", id))
}

const authAccountSQL = `SELECT a.id,a.tenant_id,t.slug,a.username,a.password_hash,COALESCE(a.email,''),COALESCE(a.phone,''),COALESCE(a.display_name,''),COALESCE(a.locale,t.default_locale),COALESCE(a.timezone,t.default_timezone),a.status,a.last_login_at,a.auth_version,a.created_at,a.updated_at FROM accounts a JOIN tenants t ON t.id=a.tenant_id`

func (r *pgAccountRepository) scanAuth(row *sql.Row) (*Account, error) {
	var a Account
	if err := row.Scan(&a.ID, &a.TenantID, &a.TenantSlug, &a.Username, &a.PasswordHash, &a.Email, &a.Phone, &a.DisplayName, &a.Locale, &a.Timezone, &a.Status, &a.LastLoginAt, &a.AuthVersion, &a.CreatedAt, &a.UpdatedAt); err != nil {
		return nil, accountScanError("get account auth state", err)
	}
	return &a, nil
}

func (r *pgAccountRepository) CreateAccount(ctx context.Context, actorID uuid.UUID, a *Account) error {
	a.Username = strings.TrimSpace(a.Username)
	a.Email = strings.ToLower(strings.TrimSpace(a.Email))
	if !accountUsernamePattern.MatchString(a.Username) {
		return ErrInvalidArgument
	}
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if a.Locale == "" || a.Timezone == "" {
		if err := tx.QueryRowContext(ctx, `SELECT default_locale,default_timezone FROM tenants WHERE id=$1`, a.TenantID).Scan(&a.Locale, &a.Timezone); err != nil {
			return accountScanError("get tenant defaults", err)
		}
	}
	now := time.Now().UTC()
	a.Status = "active"
	a.AuthVersion = 1
	a.CreatedAt = now
	a.UpdatedAt = now
	_, err = tx.ExecContext(ctx, `INSERT INTO accounts(id,tenant_id,username,password_hash,email,phone,display_name,locale,timezone,status,auth_version,created_at,updated_at) VALUES($1,$2,$3,$4,NULLIF($5,''),NULLIF($6,''),NULLIF($7,''),$8,$9,'active',1,$10,$10)`, a.ID, a.TenantID, a.Username, a.PasswordHash, a.Email, a.Phone, a.DisplayName, a.Locale, a.Timezone, now)
	if err != nil {
		return accountWriteError(err)
	}
	if err = writeAudit(ctx, tx, a.TenantID, actorID, "account.created", "account", a.ID, nil, auditAccount(a), nil); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *pgAccountRepository) UpdateProfile(ctx context.Context, tenantID, actorID, accountID uuid.UUID, u AccountProfileUpdate) (*Account, error) {
	u.Email = strings.ToLower(strings.TrimSpace(u.Email))
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	before, err := getAccountAudit(ctx, tx, tenantID, accountID, true)
	if err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(ctx, `UPDATE accounts SET display_name=NULLIF($1,''),email=NULLIF($2,''),phone=NULLIF($3,''),locale=NULLIF($4,''),timezone=NULLIF($5,''),updated_at=NOW() WHERE tenant_id=$6 AND id=$7`, strings.TrimSpace(u.DisplayName), u.Email, strings.TrimSpace(u.Phone), strings.TrimSpace(u.Locale), strings.TrimSpace(u.Timezone), tenantID, accountID)
	if err != nil {
		return nil, accountWriteError(err)
	}
	after := map[string]any{"username": before["username"], "display_name": u.DisplayName, "email": u.Email, "phone": u.Phone, "locale": u.Locale, "timezone": u.Timezone, "status": before["status"]}
	if err = writeAudit(ctx, tx, tenantID, actorID, "account.updated", "account", accountID, before, after, nil); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetDetail(ctx, tenantID, accountID)
}

func (r *pgAccountRepository) Disable(ctx context.Context, tenantID, actorID, accountID uuid.UUID) error {
	if actorID == accountID {
		return ErrAccountSelfProtected
	}
	return r.changeStatus(ctx, tenantID, actorID, accountID, "active", "disabled", true)
}
func (r *pgAccountRepository) Enable(ctx context.Context, tenantID, actorID, accountID uuid.UUID) error {
	return r.changeStatus(ctx, tenantID, actorID, accountID, "disabled", "active", false)
}
func (r *pgAccountRepository) changeStatus(ctx context.Context, tenantID, actorID, accountID uuid.UUID, from, to string, protectAdmin bool) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	before, err := getAccountAudit(ctx, tx, tenantID, accountID, true)
	if err != nil {
		return err
	}
	if before["status"] == "locked" {
		return ErrAccountLocked
	}
	if before["status"] != from {
		return ErrInvalidAccountStatus
	}
	if protectAdmin {
		if err = ensureTenantAdministratorRemains(ctx, tx, tenantID, accountID); err != nil {
			return err
		}
	}
	inc := ""
	if to == "disabled" {
		inc = ", auth_version=auth_version+1"
	}
	res, err := tx.ExecContext(ctx, fmt.Sprintf(`UPDATE accounts SET status=$1,updated_at=NOW()%s WHERE tenant_id=$2 AND id=$3 AND status=$4`, inc), to, tenantID, accountID, from)
	if err != nil {
		return err
	}
	if err = checkRowsAffected(res); err != nil {
		return err
	}
	after := cloneMap(before)
	after["status"] = to
	if err = writeAudit(ctx, tx, tenantID, actorID, "account."+map[bool]string{true: "disabled", false: "enabled"}[to == "disabled"], "account", accountID, before, after, nil); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *pgAccountRepository) ResetPassword(ctx context.Context, tenantID, actorID, accountID uuid.UUID, passwordHash string) error {
	if actorID == accountID {
		return ErrAccountSelfProtected
	}
	if strings.TrimSpace(passwordHash) == "" {
		return ErrInvalidArgument
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	before, err := getAccountAudit(ctx, tx, tenantID, accountID, true)
	if err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `UPDATE accounts SET password_hash=$1,auth_version=auth_version+1,updated_at=NOW() WHERE tenant_id=$2 AND id=$3`, passwordHash, tenantID, accountID)
	if err != nil {
		return err
	}
	if err = checkRowsAffected(res); err != nil {
		return err
	}
	if err = writeAudit(ctx, tx, tenantID, actorID, "account.password_reset", "account", accountID, before, before, map[string]any{"auth_version_incremented": true}); err != nil {
		return err
	}
	return tx.Commit()
}
func (r *pgAccountRepository) UpdateLastLogin(ctx context.Context, tenantID, accountID uuid.UUID, at time.Time) error {
	res, err := r.db.ExecContext(ctx, `UPDATE accounts SET last_login_at=$1,updated_at=NOW() WHERE tenant_id=$2 AND id=$3 AND status='active'`, at.UTC(), tenantID, accountID)
	if err != nil {
		return err
	}
	return checkRowsAffected(res)
}

func ensureTenantAdministratorRemains(ctx context.Context, tx *sql.Tx, tenantID, excluded uuid.UUID) error {
	var isAdmin bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM account_roles ar JOIN roles r ON r.id=ar.role_id WHERE ar.tenant_id=$1 AND ar.account_id=$2 AND ar.scope_type='tenant' AND ar.scope_id IS NULL AND r.code='admin' AND r.status='active')`, tenantID, excluded).Scan(&isAdmin); err != nil {
		return err
	}
	if !isAdmin {
		return nil
	}
	rows, err := tx.QueryContext(ctx, `SELECT a.id FROM accounts a JOIN account_roles ar ON ar.account_id=a.id AND ar.tenant_id=a.tenant_id JOIN roles r ON r.id=ar.role_id AND r.tenant_uuid=a.tenant_id WHERE a.tenant_id=$1 AND a.status='active' AND ar.scope_type='tenant' AND ar.scope_id IS NULL AND r.code='admin' AND r.status='active' FOR UPDATE OF a`, tenantID)
	if err != nil {
		return err
	}
	defer rows.Close()
	remaining := 0
	for rows.Next() {
		var id uuid.UUID
		if err = rows.Scan(&id); err != nil {
			return err
		}
		if id != excluded {
			remaining++
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	if remaining == 0 {
		return ErrLastTenantAdministrator
	}
	return nil
}

func scanAccountPublic(s interface{ Scan(...any) error }) (*Account, error) {
	a := &Account{}
	var roleCodesJSON, scopeTypesJSON string
	if err := s.Scan(&a.ID, &a.TenantID, &a.TenantSlug, &a.Username, &a.Email, &a.Phone, &a.DisplayName, &a.Locale, &a.Timezone, &a.Status, &a.LastLoginAt, &a.CreatedAt, &a.UpdatedAt, &roleCodesJSON, &scopeTypesJSON); err != nil {
		return nil, accountScanError("scan account", err)
	}
	if err := json.Unmarshal([]byte(roleCodesJSON), &a.RoleCodes); err != nil {
		return nil, fmt.Errorf("scan account roles: %w", err)
	}
	if err := json.Unmarshal([]byte(scopeTypesJSON), &a.ScopeTypes); err != nil {
		return nil, fmt.Errorf("scan account scopes: %w", err)
	}
	return a, nil
}
func accountScanError(op string, err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return fmt.Errorf("%s: %w", op, err)
}
func accountWriteError(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		if strings.Contains(pg.ConstraintName, "email") {
			return ErrAccountEmailConflict
		}
		return ErrAccountUsernameConflict
	}
	return fmt.Errorf("write account: %w", err)
}
func auditAccount(a *Account) map[string]any {
	return map[string]any{"username": a.Username, "display_name": a.DisplayName, "email": a.Email, "phone": a.Phone, "locale": a.Locale, "timezone": a.Timezone, "status": a.Status}
}
func cloneMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
func getAccountAudit(ctx context.Context, tx *sql.Tx, tenantID, accountID uuid.UUID, lock bool) (map[string]any, error) {
	q := `SELECT username,COALESCE(display_name,''),COALESCE(email,''),COALESCE(phone,''),COALESCE(locale,''),COALESCE(timezone,''),status FROM accounts WHERE tenant_id=$1 AND id=$2`
	if lock {
		q += " FOR UPDATE"
	}
	var username, name, email, phone, locale, timezone, status string
	if err := tx.QueryRowContext(ctx, q, tenantID, accountID).Scan(&username, &name, &email, &phone, &locale, &timezone, &status); err != nil {
		return nil, accountScanError("get account", err)
	}
	return map[string]any{"username": username, "display_name": name, "email": email, "phone": phone, "locale": locale, "timezone": timezone, "status": status}, nil
}
func writeAudit(ctx context.Context, tx *sql.Tx, tenantID, actorID uuid.UUID, action, resourceType string, resourceID uuid.UUID, before, after, metadata map[string]any) error {
	if metadata == nil {
		metadata = map[string]any{}
	}
	beforeJSON, _ := json.Marshal(before)
	afterJSON, _ := json.Marshal(after)
	metadataJSON, _ := json.Marshal(metadata)
	var actor any = actorID
	if actorID == uuid.Nil {
		actor = nil
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO audit_logs(tenant_id,actor_account_id,action,resource_type,resource_id,before_data,after_data,metadata) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, tenantID, actor, action, resourceType, resourceID, nullJSON(before, beforeJSON), nullJSON(after, afterJSON), metadataJSON)
	if err != nil {
		return fmt.Errorf("write audit: %w", err)
	}
	return nil
}
func nullJSON(value map[string]any, data []byte) any {
	if value == nil {
		return nil
	}
	return data
}
