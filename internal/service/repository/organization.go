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
	ListAll(ctx context.Context, tenantID uuid.UUID) ([]*Organization, error)
	ListByPathPrefix(ctx context.Context, tenantID uuid.UUID, pathPrefix string) ([]*Organization, error)
	ListFleets(ctx context.Context, tenantID uuid.UUID) ([]*Organization, error)
	GetByID(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) (*Organization, error)
	ResolveAccountScope(ctx context.Context, tenantID uuid.UUID, accountID uuid.UUID) (*AccountScope, error)
	CreateFleet(ctx context.Context, org *Organization) error
	UpdateFleet(ctx context.Context, org *Organization) error
	DeleteFleet(ctx context.Context, tenantID uuid.UUID, id uuid.UUID) error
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
		SELECT id, tenant_id, parent_id, name, code, type, status, path, depth, created_at, updated_at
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
		SELECT id, tenant_id, parent_id, name, code, type, status, path, depth, created_at, updated_at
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
		SELECT id, tenant_id, parent_id, name, code, type, status, path, depth, created_at, updated_at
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

func (r *pgOrganizationRepository) CreateFleet(ctx context.Context, org *Organization) error {
	if org.ID == uuid.Nil {
		org.ID = uuid.New()
	}
	if org.Code == "" {
		org.Code = generatedResourceCode("FLT", org.ID)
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
