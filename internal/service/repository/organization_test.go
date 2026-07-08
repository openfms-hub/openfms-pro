package repository

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestOrganizationRepositoryListFleets(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	rootID := uuid.New()
	fleetID := uuid.New()
	deptID := uuid.New()
	slug := "org-test-" + tenantID.String()

	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Organization Test Tenant', 'active')`,
		tenantID, slug,
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO organizations (id, tenant_id, name, code, type, status, path, depth)
		VALUES
			($1, $2, 'Root', 'root-test', 'company', 'active', '/root-test', 0),
			($3, $2, 'Fleet A', 'fleet-a', 'fleet', 'active', '/root-test/fleet-a', 1),
			($4, $2, 'Department A', 'dept-a', 'department', 'active', '/root-test/dept-a', 1)`,
		rootID, tenantID, fleetID, deptID,
	)
	if err != nil {
		t.Fatalf("seed organizations: %v", err)
	}

	repo := NewOrganizationRepository(db)
	fleets, err := repo.ListFleets(ctx, tenantID)
	if err != nil {
		t.Fatalf("ListFleets returned error: %v", err)
	}

	if len(fleets) != 1 {
		t.Fatalf("expected 1 fleet, got %d", len(fleets))
	}
	if fleets[0].ID != fleetID {
		t.Fatalf("expected fleet id %s, got %s", fleetID, fleets[0].ID)
	}
	if fleets[0].Type != "fleet" {
		t.Fatalf("expected type fleet, got %q", fleets[0].Type)
	}
}

func TestFleetRepositoryListUsesOrganizations(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	fleetID := uuid.New()
	slug := "fleet-wrapper-test-" + tenantID.String()

	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Fleet Wrapper Test Tenant', 'active')`,
		tenantID, slug,
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO organizations (id, tenant_id, name, code, type, status, path, depth, metadata)
		VALUES ($1, $2, 'Wrapper Fleet', 'wrapper-fleet', 'fleet', 'active', '/root/wrapper-fleet', 1, '{"description":"from organization"}')`,
		fleetID, tenantID,
	)
	if err != nil {
		t.Fatalf("seed fleet organization: %v", err)
	}

	repo := NewFleetRepository(db)
	fleets, err := repo.List(ctx, tenantID.String())
	if err != nil {
		t.Fatalf("FleetRepository.List returned error: %v", err)
	}

	if len(fleets) != 1 {
		t.Fatalf("expected 1 fleet, got %d", len(fleets))
	}
	if fleets[0].ID != fleetID {
		t.Fatalf("expected fleet id %s, got %s", fleetID, fleets[0].ID)
	}
	if fleets[0].TenantID != tenantID.String() {
		t.Fatalf("expected tenant id %s, got %s", tenantID, fleets[0].TenantID)
	}
	if fleets[0].Description != "from organization" {
		t.Fatalf("expected description from organization, got %q", fleets[0].Description)
	}
}

func TestOrganizationRepositoryListByPathPrefix(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	rootID := uuid.New()
	fleetID := uuid.New()
	childID := uuid.New()
	otherID := uuid.New()
	siblingPrefixID := uuid.New()
	slug := "org-prefix-test-" + tenantID.String()

	seedTenant(t, db, tenantID, slug)
	seedOrganizations(t, db, []testOrganization{
		{ID: rootID, TenantID: tenantID, Name: "Root", Code: "root-prefix", Type: "company", Path: "/root-prefix", Depth: 0},
		{ID: fleetID, TenantID: tenantID, ParentID: &rootID, Name: "Fleet East", Code: "fleet-east", Type: "fleet", Path: "/root-prefix/fleet-east", Depth: 1},
		{ID: childID, TenantID: tenantID, ParentID: &fleetID, Name: "Fleet East Team", Code: "fleet-east-team", Type: "department", Path: "/root-prefix/fleet-east/team", Depth: 2},
		{ID: otherID, TenantID: tenantID, ParentID: &rootID, Name: "Fleet West", Code: "fleet-west", Type: "fleet", Path: "/root-prefix/fleet-west", Depth: 1},
		{ID: siblingPrefixID, TenantID: tenantID, ParentID: &rootID, Name: "Fleet Eastern", Code: "fleet-eastern", Type: "fleet", Path: "/root-prefix/fleet-eastern", Depth: 1},
	})

	repo := NewOrganizationRepository(db)
	got, err := repo.ListByPathPrefix(ctx, tenantID, "/root-prefix/fleet-east")
	if err != nil {
		t.Fatalf("ListByPathPrefix returned error: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected scoped organization and child, got %d", len(got))
	}
	for _, org := range got {
		if !strings.HasPrefix(org.Path, "/root-prefix/fleet-east") {
			t.Fatalf("organization %s escaped scope path: %s", org.ID, org.Path)
		}
	}
}

func TestOrganizationRepositoryListByPathPrefixFiltersTenant(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	otherTenantID := uuid.New()
	rootID := uuid.New()
	fleetID := uuid.New()
	otherRootID := uuid.New()
	otherFleetID := uuid.New()

	seedTenant(t, db, tenantID, "org-prefix-tenant-"+tenantID.String())
	seedTenant(t, db, otherTenantID, "org-prefix-other-"+otherTenantID.String())
	seedOrganizations(t, db, []testOrganization{
		{ID: rootID, TenantID: tenantID, Name: "Root", Code: "tenant-root-filter", Type: "company", Path: "/tenant-root-filter", Depth: 0},
		{ID: fleetID, TenantID: tenantID, ParentID: &rootID, Name: "Fleet East", Code: "tenant-fleet-east-filter", Type: "fleet", Path: "/tenant-root-filter/fleet-east", Depth: 1},
		{ID: otherRootID, TenantID: otherTenantID, Name: "Other Root", Code: "root-filter", Type: "company", Path: "/root-filter", Depth: 0},
		{ID: otherFleetID, TenantID: otherTenantID, ParentID: &otherRootID, Name: "Other Fleet East", Code: "fleet-east-filter", Type: "fleet", Path: "/root-filter/fleet-east", Depth: 1},
	})

	repo := NewOrganizationRepository(db)
	got, err := repo.ListByPathPrefix(ctx, tenantID, "/root-filter/fleet-east")
	if err != nil {
		t.Fatalf("ListByPathPrefix returned error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("expected no organizations outside prefix, got %d", len(got))
	}
}

func TestOrganizationRepositoryResolveAccountScopeTenantScope(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	accountID := uuid.New()
	roleID := uuid.New()
	rootID := uuid.New()
	fleetID := uuid.New()

	seedTenant(t, db, tenantID, "scope-tenant-"+tenantID.String())
	seedAccount(t, db, tenantID, accountID, "scope-tenant-user")
	seedRole(t, db, tenantID, roleID, "tenant-admin")
	seedOrganizations(t, db, []testOrganization{
		{ID: rootID, TenantID: tenantID, Name: "Root", Code: "scope-root", Type: "company", Path: "/scope-root", Depth: 0},
		{ID: fleetID, TenantID: tenantID, ParentID: &rootID, Name: "Fleet", Code: "scope-fleet", Type: "fleet", Path: "/scope-root/fleet", Depth: 1},
	})
	seedAccountRole(t, db, tenantID, accountID, roleID, "tenant", nil)

	repo := NewOrganizationRepository(db)
	scope, err := repo.ResolveAccountScope(ctx, tenantID, accountID)
	if err != nil {
		t.Fatalf("ResolveAccountScope returned error: %v", err)
	}
	if !scope.HasTenantScope {
		t.Fatal("expected tenant scope")
	}
	if !scope.AllowUnassignedResources {
		t.Fatal("expected tenant scope to allow unassigned resources")
	}
	if !scope.AllowUnknownDevices {
		t.Fatal("expected tenant scope to allow unknown devices")
	}
	if len(scope.Organizations) != 2 {
		t.Fatalf("expected all organizations, got %d", len(scope.Organizations))
	}
	if len(scope.DirectScopes) != 1 || scope.DirectScopes[0].ScopeType != "tenant" {
		t.Fatalf("expected tenant direct scope, got %#v", scope.DirectScopes)
	}
}

func TestOrganizationRepositoryResolveAccountScopeOrganizationDescendants(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	accountID := uuid.New()
	roleID := uuid.New()
	rootID := uuid.New()
	fleetID := uuid.New()
	childID := uuid.New()
	otherID := uuid.New()

	seedTenant(t, db, tenantID, "scope-org-"+tenantID.String())
	seedAccount(t, db, tenantID, accountID, "scope-org-user")
	seedRole(t, db, tenantID, roleID, "fleet-manager")
	seedOrganizations(t, db, []testOrganization{
		{ID: rootID, TenantID: tenantID, Name: "Root", Code: "scope-org-root", Type: "company", Path: "/scope-org-root", Depth: 0},
		{ID: fleetID, TenantID: tenantID, ParentID: &rootID, Name: "Fleet", Code: "scope-org-fleet", Type: "fleet", Path: "/scope-org-root/fleet", Depth: 1},
		{ID: childID, TenantID: tenantID, ParentID: &fleetID, Name: "Team", Code: "scope-org-team", Type: "department", Path: "/scope-org-root/fleet/team", Depth: 2},
		{ID: otherID, TenantID: tenantID, ParentID: &rootID, Name: "Other", Code: "scope-org-other", Type: "fleet", Path: "/scope-org-root/other", Depth: 1},
	})
	seedAccountRole(t, db, tenantID, accountID, roleID, "organization", &fleetID)

	repo := NewOrganizationRepository(db)
	scope, err := repo.ResolveAccountScope(ctx, tenantID, accountID)
	if err != nil {
		t.Fatalf("ResolveAccountScope returned error: %v", err)
	}
	if scope.HasTenantScope {
		t.Fatal("did not expect tenant scope")
	}
	if scope.AllowUnassignedResources {
		t.Fatal("did not expect organization scope to allow unassigned resources")
	}
	if scope.AllowUnknownDevices {
		t.Fatal("did not expect organization scope to allow unknown devices")
	}
	assertUUIDs(t, scope.OrganizationIDs, []uuid.UUID{fleetID, childID})
	assertUUIDs(t, scope.RootOrganizationIDs, []uuid.UUID{fleetID})
}

func TestOrganizationRepositoryResolveAccountScopeUnionsOrganizations(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	accountID := uuid.New()
	roleID := uuid.New()
	rootID := uuid.New()
	eastID := uuid.New()
	eastChildID := uuid.New()
	westID := uuid.New()

	seedTenant(t, db, tenantID, "scope-union-"+tenantID.String())
	seedAccount(t, db, tenantID, accountID, "scope-union-user")
	seedRole(t, db, tenantID, roleID, "regional-manager")
	seedOrganizations(t, db, []testOrganization{
		{ID: rootID, TenantID: tenantID, Name: "Root", Code: "scope-union-root", Type: "company", Path: "/scope-union-root", Depth: 0},
		{ID: eastID, TenantID: tenantID, ParentID: &rootID, Name: "East", Code: "scope-union-east", Type: "fleet", Path: "/scope-union-root/east", Depth: 1},
		{ID: eastChildID, TenantID: tenantID, ParentID: &eastID, Name: "East Team", Code: "scope-union-east-team", Type: "department", Path: "/scope-union-root/east/team", Depth: 2},
		{ID: westID, TenantID: tenantID, ParentID: &rootID, Name: "West", Code: "scope-union-west", Type: "fleet", Path: "/scope-union-root/west", Depth: 1},
	})
	seedAccountRole(t, db, tenantID, accountID, roleID, "organization", &eastID)
	seedAccountRole(t, db, tenantID, accountID, roleID, "organization", &eastChildID)
	seedAccountRole(t, db, tenantID, accountID, roleID, "organization", &westID)

	repo := NewOrganizationRepository(db)
	scope, err := repo.ResolveAccountScope(ctx, tenantID, accountID)
	if err != nil {
		t.Fatalf("ResolveAccountScope returned error: %v", err)
	}
	assertUUIDs(t, scope.OrganizationIDs, []uuid.UUID{eastID, eastChildID, westID})
	assertUUIDs(t, scope.RootOrganizationIDs, []uuid.UUID{eastID, eastChildID, westID})
}

func TestOrganizationRepositoryResolveAccountScopeEmptyWithoutValidScope(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	accountID := uuid.New()

	seedTenant(t, db, tenantID, "scope-empty-"+tenantID.String())
	seedAccount(t, db, tenantID, accountID, "scope-empty-user")

	repo := NewOrganizationRepository(db)
	scope, err := repo.ResolveAccountScope(ctx, tenantID, accountID)
	if err != nil {
		t.Fatalf("ResolveAccountScope returned error: %v", err)
	}
	if scope.HasTenantScope || len(scope.DirectScopes) != 0 || len(scope.Organizations) != 0 {
		t.Fatalf("expected empty scope, got %#v", scope)
	}
	if scope.AllowUnassignedResources || scope.AllowUnknownDevices {
		t.Fatalf("expected empty scope to deny tenant-wide allowances, got %#v", scope)
	}
}

func TestOrganizationRepositoryResolveAccountScopeIgnoresCrossTenantScope(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	otherTenantID := uuid.New()
	accountID := uuid.New()
	roleID := uuid.New()
	otherRootID := uuid.New()
	otherOrgID := uuid.New()

	seedTenant(t, db, tenantID, "scope-cross-"+tenantID.String())
	seedTenant(t, db, otherTenantID, "scope-cross-other-"+otherTenantID.String())
	seedAccount(t, db, tenantID, accountID, "scope-cross-user")
	seedRole(t, db, tenantID, roleID, "cross-role")
	seedOrganizations(t, db, []testOrganization{
		{ID: otherRootID, TenantID: otherTenantID, Name: "Other Root", Code: "scope-cross-root", Type: "company", Path: "/scope-cross-root", Depth: 0},
		{ID: otherOrgID, TenantID: otherTenantID, ParentID: &otherRootID, Name: "Other Fleet", Code: "scope-cross-fleet", Type: "fleet", Path: "/scope-cross-root/fleet", Depth: 1},
	})
	seedAccountRole(t, db, tenantID, accountID, roleID, "organization", &otherOrgID)

	repo := NewOrganizationRepository(db)
	scope, err := repo.ResolveAccountScope(ctx, tenantID, accountID)
	if err != nil {
		t.Fatalf("ResolveAccountScope returned error: %v", err)
	}
	if len(scope.Organizations) != 0 || len(scope.OrganizationIDs) != 0 {
		t.Fatalf("expected cross-tenant scope to be ignored, got %#v", scope)
	}
	if len(scope.DirectScopes) != 0 {
		t.Fatalf("expected cross-tenant direct scope to be ignored, got %#v", scope.DirectScopes)
	}
}

type testOrganization struct {
	ID       uuid.UUID
	TenantID uuid.UUID
	ParentID *uuid.UUID
	Name     string
	Code     string
	Type     string
	Path     string
	Depth    int
}

func seedTenant(t *testing.T, db interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, tenantID uuid.UUID, slug string) {
	t.Helper()
	_, err := db.ExecContext(context.Background(), `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, $3, 'active')`,
		tenantID, slug, slug,
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
}

func seedOrganizations(t *testing.T, db interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, orgs []testOrganization) {
	t.Helper()
	for _, org := range orgs {
		_, err := db.ExecContext(context.Background(), `
			INSERT INTO organizations (id, tenant_id, parent_id, name, code, type, status, path, depth)
			VALUES ($1, $2, $3, $4, $5, $6, 'active', $7, $8)`,
			org.ID, org.TenantID, org.ParentID, org.Name, org.Code, org.Type, org.Path, org.Depth,
		)
		if err != nil {
			t.Fatalf("seed organization %s: %v", org.Code, err)
		}
	}
}

func seedAccount(t *testing.T, db interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, tenantID uuid.UUID, accountID uuid.UUID, username string) {
	t.Helper()
	_, err := db.ExecContext(context.Background(), `
		INSERT INTO accounts (id, tenant_id, username, password_hash, status)
		VALUES ($1, $2, $3, 'hash', 'active')`,
		accountID, tenantID, username,
	)
	if err != nil {
		t.Fatalf("seed account: %v", err)
	}
}

func seedRole(t *testing.T, db interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, tenantID uuid.UUID, roleID uuid.UUID, code string) {
	t.Helper()
	_, err := db.ExecContext(context.Background(), `
		INSERT INTO roles (id, name, code, tenant_uuid, created_at, updated_at)
		VALUES ($1, $2, $2, $3, NOW(), NOW())`,
		roleID, code, tenantID,
	)
	if err != nil {
		t.Fatalf("seed role: %v", err)
	}
}

func seedAccountRole(t *testing.T, db interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, tenantID uuid.UUID, accountID uuid.UUID, roleID uuid.UUID, scopeType string, scopeID *uuid.UUID) {
	t.Helper()
	_, err := db.ExecContext(context.Background(), `
		INSERT INTO account_roles (tenant_id, account_id, role_id, scope_type, scope_id)
		VALUES ($1, $2, $3, $4, $5)`,
		tenantID, accountID, roleID, scopeType, scopeID,
	)
	if err != nil {
		t.Fatalf("seed account role: %v", err)
	}
}

func assertUUIDs(t *testing.T, got []uuid.UUID, want []uuid.UUID) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("expected ids %v, got %v", want, got)
	}
	seen := map[uuid.UUID]bool{}
	for _, id := range got {
		seen[id] = true
	}
	for _, id := range want {
		if !seen[id] {
			t.Fatalf("expected id %s in %v", id, got)
		}
	}
}
