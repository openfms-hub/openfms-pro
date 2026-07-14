package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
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
	SortOrder int
	CreatedAt time.Time
	UpdatedAt time.Time
}

type OrganizationRepository interface {
	List(ctx context.Context, tenantID uuid.UUID, orgType *string) ([]*Organization, error)
	ListAll(ctx context.Context, tenantID uuid.UUID) ([]*Organization, error)
	ListByPathPrefix(ctx context.Context, tenantID uuid.UUID, pathPrefix string) ([]*Organization, error)
	ListFleets(ctx context.Context, tenantID uuid.UUID) ([]*Organization, error)
	GetByID(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*Organization, error)
	ResolveAccountScope(ctx context.Context, tenantID uuid.UUID, accountID uuid.UUID) (*AccountScope, error)
	CreateFleet(ctx context.Context, org *Organization) error
	UpdateFleet(ctx context.Context, org *Organization) error
	DeleteFleet(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) error
	ListManagement(ctx context.Context, tenantID uuid.UUID, filter OrganizationListFilter, scope *AccountScope) (*PagedResult[Organization], error)
	GetDetail(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, scope *AccountScope) (*OrganizationDetail, error)
	CreateOrganization(ctx context.Context, organization *Organization) error
	UpdateOrganization(ctx context.Context, organization *Organization) error
	ArchiveOrganization(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) error
}

type OrganizationListFilter struct {
	Page           PageRequest
	Keyword        string
	Type           string
	Status         string
	ParentID       *uuid.UUID
	OrganizationID *uuid.UUID
	Sort           string
}

type OrganizationDetail struct {
	Organization
	ParentName        string
	DirectChildCount  int
	DescendantCount   int
	DirectAssetCount  int
	AccountScopeCount int
}

type DirectScope struct {
	ScopeType string     `json:"scope_type"`
	ScopeID   *uuid.UUID `json:"scope_id"`
}

type AccountScope struct {
	TenantID                 uuid.UUID       `json:"tenant_id"`
	HasTenantScope           bool            `json:"has_tenant_scope"`
	DirectScopes             []DirectScope   `json:"direct_scopes"`
	RootOrganizationIDs      []uuid.UUID     `json:"root_organization_ids"`
	OrganizationIDs          []uuid.UUID     `json:"organization_ids"`
	Organizations            []*Organization `json:"organizations"`
	AssetGroupIDs            []uuid.UUID     `json:"asset_group_ids,omitempty"`
	AssetIDs                 []uuid.UUID     `json:"asset_ids,omitempty"`
	DeviceIDs                []uuid.UUID     `json:"device_ids,omitempty"`
	AllowUnassignedResources bool            `json:"allow_unassigned_resources"`
	AllowUnknownDevices      bool            `json:"allow_unknown_devices"`
}

type pgOrganizationRepository struct {
	db *sql.DB
}

func NewOrganizationRepository(db *sql.DB) OrganizationRepository {
	return &pgOrganizationRepository{db: db}
}

func (r *pgOrganizationRepository) List(ctx context.Context, tenantID uuid.UUID, orgType *string) ([]*Organization, error) {
	query := `
		SELECT id, tenant_id, parent_id, name, code, type, status, path, depth, sort_order, created_at, updated_at
		FROM organizations
		WHERE tenant_id = $1 AND status = 'active'`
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

func (r *pgOrganizationRepository) ListAll(ctx context.Context, tenantID uuid.UUID) ([]*Organization, error) {
	return r.List(ctx, tenantID, nil)
}

func (r *pgOrganizationRepository) ListByPathPrefix(ctx context.Context, tenantID uuid.UUID, pathPrefix string) ([]*Organization, error) {
	cleanPrefix := strings.TrimRight(pathPrefix, "/")
	if cleanPrefix == "" {
		cleanPrefix = pathPrefix
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, tenant_id, parent_id, name, code, type, status, path, depth, sort_order, created_at, updated_at
		FROM organizations
		WHERE tenant_id = $1
		  AND status = 'active'
		  AND (path = $2 OR path LIKE $3)
		ORDER BY path ASC, name ASC`, tenantID, cleanPrefix, cleanPrefix+"/%")
	if err != nil {
		return nil, fmt.Errorf("list organizations by path prefix: %w", err)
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
		SELECT id, tenant_id, parent_id, name, code, type, status, path, depth, sort_order, created_at, updated_at
		FROM organizations
		WHERE tenant_id = $1 AND id = $2 AND status = 'active'`, tenantID, id)
	if err != nil {
		return nil, fmt.Errorf("get organization by id: %w", err)
	}
	return org, nil
}

func (r *pgOrganizationRepository) ResolveAccountScope(ctx context.Context, tenantID uuid.UUID, accountID uuid.UUID) (*AccountScope, error) {
	scope := &AccountScope{
		TenantID:            tenantID,
		DirectScopes:        []DirectScope{},
		RootOrganizationIDs: []uuid.UUID{},
		OrganizationIDs:     []uuid.UUID{},
		Organizations:       []*Organization{},
		AssetGroupIDs:       []uuid.UUID{},
		AssetIDs:            []uuid.UUID{},
		DeviceIDs:           []uuid.UUID{},
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT ar.scope_type, ar.scope_id
		FROM account_roles ar
		JOIN accounts account ON account.id = ar.account_id AND account.tenant_id = ar.tenant_id
		JOIN roles role ON role.id = ar.role_id AND role.tenant_uuid = ar.tenant_id
		WHERE ar.tenant_id = $1
		  AND ar.account_id = $2
		  AND account.status = 'active'
		ORDER BY ar.scope_type, ar.scope_id NULLS FIRST`, tenantID, accountID)
	if err != nil {
		return nil, fmt.Errorf("list account scopes: %w", err)
	}
	defer rows.Close()

	orgRoots := make([]DirectScope, 0)
	for rows.Next() {
		var direct DirectScope
		if err := rows.Scan(&direct.ScopeType, &direct.ScopeID); err != nil {
			return nil, err
		}
		switch direct.ScopeType {
		case "tenant":
			if direct.ScopeID == nil || *direct.ScopeID == tenantID {
				scope.HasTenantScope = true
				normalized := direct
				if normalized.ScopeID == nil {
					scopeID := tenantID
					normalized.ScopeID = &scopeID
				}
				scope.DirectScopes = append(scope.DirectScopes, normalized)
			}
		case "organization":
			if direct.ScopeID != nil {
				orgRoots = append(orgRoots, direct)
			}
		case "asset_group":
			if direct.ScopeID != nil {
				scope.DirectScopes = append(scope.DirectScopes, direct)
				scope.AssetGroupIDs = appendUUIDUnique(scope.AssetGroupIDs, *direct.ScopeID)
			}
		case "asset":
			if direct.ScopeID != nil {
				scope.DirectScopes = append(scope.DirectScopes, direct)
				scope.AssetIDs = appendUUIDUnique(scope.AssetIDs, *direct.ScopeID)
			}
		case "device":
			if direct.ScopeID != nil {
				scope.DirectScopes = append(scope.DirectScopes, direct)
				scope.DeviceIDs = appendUUIDUnique(scope.DeviceIDs, *direct.ScopeID)
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	orgsByID := map[uuid.UUID]*Organization{}
	if scope.HasTenantScope {
		orgs, err := r.ListAll(ctx, tenantID)
		if err != nil {
			return nil, err
		}
		for _, org := range orgs {
			orgsByID[org.ID] = org
		}
	} else {
		for _, direct := range orgRoots {
			root, err := r.GetByID(ctx, tenantID, *direct.ScopeID)
			if err != nil {
				if errors.Is(err, ErrNotFound) {
					continue
				}
				return nil, err
			}
			scope.DirectScopes = append(scope.DirectScopes, direct)
			scope.RootOrganizationIDs = appendUUIDUnique(scope.RootOrganizationIDs, root.ID)
			orgs, err := r.ListByPathPrefix(ctx, tenantID, root.Path)
			if err != nil {
				return nil, err
			}
			for _, org := range orgs {
				orgsByID[org.ID] = org
			}
		}
	}

	scope.Organizations = make([]*Organization, 0, len(orgsByID))
	for _, org := range orgsByID {
		scope.Organizations = append(scope.Organizations, org)
	}
	sort.Slice(scope.Organizations, func(i, j int) bool {
		if scope.Organizations[i].Path == scope.Organizations[j].Path {
			return scope.Organizations[i].Name < scope.Organizations[j].Name
		}
		return scope.Organizations[i].Path < scope.Organizations[j].Path
	})
	for _, org := range scope.Organizations {
		scope.OrganizationIDs = append(scope.OrganizationIDs, org.ID)
	}
	if scope.HasTenantScope {
		scope.RootOrganizationIDs = rootOrganizationIDs(scope.Organizations)
	}
	scope.AllowUnassignedResources = scope.HasTenantScope
	scope.AllowUnknownDevices = scope.HasTenantScope

	return scope, nil
}

func (r *pgOrganizationRepository) ListManagement(ctx context.Context, tenantID uuid.UUID, filter OrganizationListFilter, scope *AccountScope) (*PagedResult[Organization], error) {
	page := filter.Page.Normalize()
	if scope == nil || (!scope.HasTenantScope && len(scope.OrganizationIDs) == 0) {
		return &PagedResult[Organization]{Items: []Organization{}, Pagination: NewPagination(page, 0)}, nil
	}

	sortExpr, err := organizationListSortExpression(filter.Sort)
	if err != nil {
		return nil, err
	}
	where, args := buildOrganizationManagementWhere(tenantID, filter, scope)
	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM organizations o`+where, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count management organizations: %w", err)
	}

	args = append(args, page.PageSize, page.Offset())
	query := `
		SELECT o.id, o.tenant_id, o.parent_id, o.name, o.code, o.type, o.status, o.path, o.depth,
		       o.sort_order, o.created_at, o.updated_at
		FROM organizations o` + where + ` ORDER BY ` + sortExpr + fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)-1, len(args))
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list management organizations: %w", err)
	}
	defer rows.Close()

	items := []Organization{}
	for rows.Next() {
		org, err := scanOrganizationRow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *org)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &PagedResult[Organization]{Items: items, Pagination: NewPagination(page, total)}, nil
}

func (r *pgOrganizationRepository) GetDetail(ctx context.Context, tenantID uuid.UUID, id uuid.UUID, scope *AccountScope) (*OrganizationDetail, error) {
	if scope == nil || (!scope.HasTenantScope && !uuidSliceContains(scope.OrganizationIDs, id)) {
		return nil, ErrNotFound
	}

	query := `
		SELECT o.id, o.tenant_id, o.parent_id, o.name, o.code, o.type, o.status, o.path, o.depth,
		       o.sort_order, o.created_at, o.updated_at,
		       COALESCE(parent.name, ''),
		       (SELECT COUNT(*) FROM organizations child
		        WHERE child.tenant_id = o.tenant_id AND child.parent_id = o.id AND child.status <> 'archived'),
		       (SELECT COUNT(*) FROM organizations descendant
		        WHERE descendant.tenant_id = o.tenant_id AND descendant.path LIKE o.path || '/%' AND descendant.status <> 'archived'),
		       (SELECT COUNT(*) FROM assets asset
		        WHERE asset.tenant_id = o.tenant_id AND asset.org_id = o.id AND asset.status <> 'archived'),
		       (SELECT COUNT(*) FROM account_roles ar
		        JOIN accounts account ON account.id = ar.account_id AND account.tenant_id = ar.tenant_id
		        WHERE ar.tenant_id = o.tenant_id AND ar.scope_type = 'organization' AND ar.scope_id = o.id
		          AND account.status = 'active')
		FROM organizations o
		LEFT JOIN organizations parent ON parent.id = o.parent_id AND parent.tenant_id = o.tenant_id
		WHERE o.tenant_id = $1 AND o.id = $2`
	args := []any{tenantID, id}
	if !scope.HasTenantScope {
		query += ` AND o.status = 'active'`
	}

	var detail OrganizationDetail
	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&detail.ID, &detail.TenantID, &detail.ParentID, &detail.Name, &detail.Code, &detail.Type,
		&detail.Status, &detail.Path, &detail.Depth, &detail.SortOrder, &detail.CreatedAt, &detail.UpdatedAt,
		&detail.ParentName, &detail.DirectChildCount, &detail.DescendantCount, &detail.DirectAssetCount,
		&detail.AccountScopeCount,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get organization detail: %w", err)
	}
	return &detail, nil
}

func (r *pgOrganizationRepository) CreateOrganization(ctx context.Context, org *Organization) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin create organization: %w", err)
	}
	defer tx.Rollback()

	parent, err := scanOrganizationRow(tx.QueryRowContext(ctx, `
		SELECT id, tenant_id, parent_id, name, code, type, status, path, depth, sort_order, created_at, updated_at
		FROM organizations
		WHERE tenant_id = $1 AND id = $2
		FOR UPDATE`, org.TenantID, org.ParentID))
	if err != nil {
		return fmt.Errorf("get parent organization: %w", err)
	}
	if parent.Status != "active" {
		return ErrOrganizationParentInactive
	}

	if org.ID == uuid.Nil {
		org.ID = uuid.New()
	}
	org.Status = "active"
	org.Path = strings.TrimRight(parent.Path, "/") + "/" + org.Code
	org.Depth = parent.Depth + 1
	err = tx.QueryRowContext(ctx, `
		INSERT INTO organizations (id, tenant_id, parent_id, name, code, type, status, path, depth, sort_order)
		VALUES ($1, $2, $3, $4, $5, $6, 'active', $7, $8, $9)
		RETURNING created_at, updated_at`,
		org.ID, org.TenantID, org.ParentID, org.Name, org.Code, org.Type, org.Path, org.Depth, org.SortOrder,
	).Scan(&org.CreatedAt, &org.UpdatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrOrganizationCodeConflict
		}
		return fmt.Errorf("insert organization: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit create organization: %w", err)
	}
	return nil
}

func (r *pgOrganizationRepository) UpdateOrganization(ctx context.Context, org *Organization) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin update organization: %w", err)
	}
	defer tx.Rollback()

	current, err := scanOrganizationRow(tx.QueryRowContext(ctx, `
		SELECT id, tenant_id, parent_id, name, code, type, status, path, depth, sort_order, created_at, updated_at
		FROM organizations
		WHERE tenant_id = $1 AND id = $2
		FOR UPDATE`, org.TenantID, org.ID))
	if err != nil {
		return fmt.Errorf("get organization for update: %w", err)
	}
	if current.ParentID == nil {
		return ErrOrganizationRootProtected
	}
	if current.Status == "archived" {
		return ErrOrganizationArchived
	}

	if current.Status == "active" && org.Status == "inactive" {
		if err := checkOrganizationDeactivationDependencies(ctx, tx, current); err != nil {
			return err
		}
	}
	if current.Status == "inactive" && org.Status == "active" {
		if err := checkOrganizationParentActive(ctx, tx, current); err != nil {
			return err
		}
	}

	err = tx.QueryRowContext(ctx, `
		UPDATE organizations
		SET name = $1, type = $2, status = $3, updated_at = NOW()
		WHERE tenant_id = $4 AND id = $5
		RETURNING updated_at`, org.Name, org.Type, org.Status, org.TenantID, org.ID).Scan(&org.UpdatedAt)
	if err != nil {
		return fmt.Errorf("update organization: %w", err)
	}
	org.ParentID = current.ParentID
	org.Code = current.Code
	org.Path = current.Path
	org.Depth = current.Depth
	org.SortOrder = current.SortOrder
	org.CreatedAt = current.CreatedAt
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit update organization: %w", err)
	}
	return nil
}

func (r *pgOrganizationRepository) ArchiveOrganization(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin archive organization: %w", err)
	}
	defer tx.Rollback()

	current, err := scanOrganizationRow(tx.QueryRowContext(ctx, `
		SELECT id, tenant_id, parent_id, name, code, type, status, path, depth, sort_order, created_at, updated_at
		FROM organizations
		WHERE tenant_id = $1 AND id = $2
		FOR UPDATE`, tenantID, id))
	if err != nil {
		return fmt.Errorf("get organization for archive: %w", err)
	}
	if current.ParentID == nil {
		return ErrOrganizationRootProtected
	}
	if current.Status == "archived" {
		return ErrOrganizationArchived
	}
	if err := checkOrganizationArchiveDependencies(ctx, tx, current); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE organizations SET status = 'archived', updated_at = NOW()
		WHERE tenant_id = $1 AND id = $2`, tenantID, id); err != nil {
		return fmt.Errorf("archive organization: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit archive organization: %w", err)
	}
	return nil
}

func buildOrganizationManagementWhere(tenantID uuid.UUID, filter OrganizationListFilter, scope *AccountScope) (string, []any) {
	args := []any{tenantID}
	where := ` WHERE o.tenant_id = $1`
	if !scope.HasTenantScope {
		where += ` AND o.status = 'active' AND ` + uuidInCondition("o.id", scope.OrganizationIDs, &args)
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		args = append(args, "%"+keyword+"%")
		where += fmt.Sprintf(` AND (o.name ILIKE $%d OR o.code ILIKE $%d)`, len(args), len(args))
	}
	if filter.Type != "" {
		args = append(args, filter.Type)
		where += fmt.Sprintf(` AND o.type = $%d`, len(args))
	}
	if filter.Status != "" {
		args = append(args, filter.Status)
		where += fmt.Sprintf(` AND o.status = $%d`, len(args))
	}
	if filter.ParentID != nil {
		args = append(args, *filter.ParentID)
		where += fmt.Sprintf(` AND o.parent_id = $%d`, len(args))
	}
	if filter.OrganizationID != nil {
		args = append(args, *filter.OrganizationID)
		where += fmt.Sprintf(` AND EXISTS (
			SELECT 1 FROM organizations selected
			WHERE selected.tenant_id = o.tenant_id AND selected.id = $%d
			  AND (o.path = selected.path OR o.path LIKE selected.path || '/%%')
		)`, len(args))
	}
	return where, args
}

func organizationListSortExpression(sortValue string) (string, error) {
	switch sortValue {
	case "", "path:asc":
		return "o.path ASC, o.sort_order ASC, o.name ASC", nil
	case "path:desc":
		return "o.path DESC, o.sort_order DESC, o.name DESC", nil
	case "name:asc":
		return "o.name ASC, o.path ASC", nil
	case "name:desc":
		return "o.name DESC, o.path ASC", nil
	case "created_at:asc":
		return "o.created_at ASC", nil
	case "created_at:desc":
		return "o.created_at DESC", nil
	case "updated_at:asc":
		return "o.updated_at ASC", nil
	case "updated_at:desc":
		return "o.updated_at DESC", nil
	case "code:asc":
		return "o.code ASC", nil
	case "code:desc":
		return "o.code DESC", nil
	default:
		return "", ErrInvalidArgument
	}
}

func checkOrganizationDeactivationDependencies(ctx context.Context, tx *sql.Tx, org *Organization) error {
	var activeChildren int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM organizations
		WHERE tenant_id = $1 AND parent_id = $2 AND status = 'active'`, org.TenantID, org.ID).Scan(&activeChildren); err != nil {
		return fmt.Errorf("count active organization children: %w", err)
	}
	if activeChildren > 0 {
		return ErrOrganizationHasActiveChildren
	}
	return checkOrganizationResourceReferences(ctx, tx, org)
}

func checkOrganizationArchiveDependencies(ctx context.Context, tx *sql.Tx, org *Organization) error {
	var children int
	if err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM organizations
		WHERE tenant_id = $1 AND parent_id = $2 AND status <> 'archived'`, org.TenantID, org.ID).Scan(&children); err != nil {
		return fmt.Errorf("count organization children: %w", err)
	}
	if children > 0 {
		return ErrOrganizationHasChildren
	}
	return checkOrganizationResourceReferences(ctx, tx, org)
}

func checkOrganizationResourceReferences(ctx context.Context, tx *sql.Tx, org *Organization) error {
	var references int
	if err := tx.QueryRowContext(ctx, `
		SELECT
			(SELECT COUNT(*) FROM assets
			 WHERE tenant_id = $1 AND org_id = $2 AND status <> 'archived') +
			(SELECT COUNT(*) FROM account_roles ar
			 JOIN accounts account ON account.id = ar.account_id AND account.tenant_id = ar.tenant_id
			 WHERE ar.tenant_id = $1 AND ar.scope_type = 'organization' AND ar.scope_id = $2
			   AND account.status = 'active')`, org.TenantID, org.ID).Scan(&references); err != nil {
		return fmt.Errorf("count organization references: %w", err)
	}
	if references > 0 {
		return ErrOrganizationInUse
	}
	return nil
}

func checkOrganizationParentActive(ctx context.Context, tx *sql.Tx, org *Organization) error {
	if org.ParentID == nil {
		return ErrOrganizationRootProtected
	}
	var status string
	if err := tx.QueryRowContext(ctx, `
		SELECT status FROM organizations
		WHERE tenant_id = $1 AND id = $2
		FOR UPDATE`, org.TenantID, *org.ParentID).Scan(&status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("get organization parent status: %w", err)
	}
	if status != "active" {
		return ErrOrganizationParentInactive
	}
	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func (r *pgOrganizationRepository) CreateFleet(ctx context.Context, org *Organization) error {
	if org.ID == uuid.Nil {
		org.ID = uuid.New()
	}
	if org.Code == "" {
		org.Code = generatedResourceCode("FLT", org.ID)
	}
	root, err := r.scanOrganization(ctx, `
		SELECT id, tenant_id, parent_id, name, code, type, status, path, depth, sort_order, created_at, updated_at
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
		&org.SortOrder,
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

func appendUUIDUnique(ids []uuid.UUID, id uuid.UUID) []uuid.UUID {
	for _, existing := range ids {
		if existing == id {
			return ids
		}
	}
	return append(ids, id)
}

func rootOrganizationIDs(orgs []*Organization) []uuid.UUID {
	ids := make([]uuid.UUID, 0)
	for _, org := range orgs {
		if org.ParentID == nil {
			ids = append(ids, org.ID)
		}
	}
	return ids
}
