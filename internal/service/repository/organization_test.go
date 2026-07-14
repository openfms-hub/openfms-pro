package repository

import (
	"context"
	"database/sql"
	"errors"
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

func TestOrganizationRepositoryCreateOrganizationCalculatesHierarchy(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	tenantID := uuid.New()
	rootID := uuid.New()
	parentID := uuid.New()
	seedTenant(t, db, tenantID, "org-create-"+tenantID.String())
	seedOrganizations(t, db, []testOrganization{
		{ID: rootID, TenantID: tenantID, Name: "Root", Code: "create-root", Type: "company", Path: "/create-root", Depth: 0},
		{ID: parentID, TenantID: tenantID, ParentID: &rootID, Name: "Region", Code: "create-region", Type: "region", Path: "/create-root/create-region", Depth: 1},
	})

	org := &Organization{TenantID: tenantID, ParentID: &parentID, Name: "Operations", Code: "operations", Type: "department", SortOrder: 20}
	if err := NewOrganizationRepository(db).CreateOrganization(ctx, org); err != nil {
		t.Fatalf("CreateOrganization returned error: %v", err)
	}
	if org.ID == uuid.Nil || org.Path != "/create-root/create-region/operations" || org.Depth != 2 || org.Status != "active" {
		t.Fatalf("unexpected created organization: %#v", org)
	}

	var path, status string
	var depth, sortOrder int
	if err := db.QueryRowContext(ctx, `SELECT path, depth, status, sort_order FROM organizations WHERE id = $1`, org.ID).Scan(&path, &depth, &status, &sortOrder); err != nil {
		t.Fatalf("read created organization: %v", err)
	}
	if path != org.Path || depth != 2 || status != "active" || sortOrder != 20 {
		t.Fatalf("unexpected persisted hierarchy: path=%q depth=%d status=%q sort=%d", path, depth, status, sortOrder)
	}
}

func TestOrganizationRepositoryCreateOrganizationRejectsParentAndDuplicateCode(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	tenantID := uuid.New()
	otherTenantID := uuid.New()
	rootID := uuid.New()
	inactiveID := uuid.New()
	otherRootID := uuid.New()
	seedTenant(t, db, tenantID, "org-create-rules-"+tenantID.String())
	seedTenant(t, db, otherTenantID, "org-create-rules-other-"+otherTenantID.String())
	seedOrganizations(t, db, []testOrganization{
		{ID: rootID, TenantID: tenantID, Name: "Root", Code: "rules-root", Type: "company", Path: "/rules-root", Depth: 0},
		{ID: inactiveID, TenantID: tenantID, ParentID: &rootID, Name: "Inactive", Code: "rules-inactive", Type: "region", Status: "inactive", Path: "/rules-root/inactive", Depth: 1},
		{ID: otherRootID, TenantID: otherTenantID, Name: "Other Root", Code: "rules-other-root", Type: "company", Path: "/rules-other-root", Depth: 0},
	})
	repo := NewOrganizationRepository(db)

	err := repo.CreateOrganization(ctx, &Organization{TenantID: tenantID, ParentID: &otherRootID, Name: "Cross", Code: "cross", Type: "fleet"})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected cross-tenant parent to be not found, got %v", err)
	}
	err = repo.CreateOrganization(ctx, &Organization{TenantID: tenantID, ParentID: &inactiveID, Name: "Child", Code: "inactive-child", Type: "fleet"})
	if !errors.Is(err, ErrOrganizationParentInactive) {
		t.Fatalf("expected inactive parent error, got %v", err)
	}
	err = repo.CreateOrganization(ctx, &Organization{TenantID: tenantID, ParentID: &rootID, Name: "Duplicate", Code: "rules-inactive", Type: "fleet"})
	if !errors.Is(err, ErrOrganizationCodeConflict) {
		t.Fatalf("expected code conflict, got %v", err)
	}
}

func TestOrganizationRepositoryUpdateOrganizationLifecycleRules(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	tenantID := uuid.New()
	rootID := uuid.New()
	parentID := uuid.New()
	childID := uuid.New()
	seedTenant(t, db, tenantID, "org-update-"+tenantID.String())
	seedOrganizations(t, db, []testOrganization{
		{ID: rootID, TenantID: tenantID, Name: "Root", Code: "update-root", Type: "company", Path: "/update-root", Depth: 0},
		{ID: parentID, TenantID: tenantID, ParentID: &rootID, Name: "Parent", Code: "update-parent", Type: "region", Path: "/update-root/parent", Depth: 1},
		{ID: childID, TenantID: tenantID, ParentID: &parentID, Name: "Child", Code: "update-child", Type: "fleet", Path: "/update-root/parent/child", Depth: 2},
	})
	repo := NewOrganizationRepository(db)

	err := repo.UpdateOrganization(ctx, &Organization{ID: rootID, TenantID: tenantID, Name: "Changed", Type: "company", Status: "active"})
	if !errors.Is(err, ErrOrganizationRootProtected) {
		t.Fatalf("expected root protection, got %v", err)
	}
	err = repo.UpdateOrganization(ctx, &Organization{ID: parentID, TenantID: tenantID, Name: "Parent", Type: "region", Status: "inactive"})
	if !errors.Is(err, ErrOrganizationHasActiveChildren) {
		t.Fatalf("expected active child protection, got %v", err)
	}

	if _, err := db.ExecContext(ctx, `UPDATE organizations SET status = 'inactive' WHERE id IN ($1, $2)`, parentID, childID); err != nil {
		t.Fatalf("set inactive hierarchy: %v", err)
	}
	err = repo.UpdateOrganization(ctx, &Organization{ID: childID, TenantID: tenantID, Name: "Child", Type: "department", Status: "active"})
	if !errors.Is(err, ErrOrganizationParentInactive) {
		t.Fatalf("expected inactive parent protection, got %v", err)
	}

	if _, err := db.ExecContext(ctx, `UPDATE organizations SET status = 'active' WHERE id = $1`, parentID); err != nil {
		t.Fatalf("reactivate parent: %v", err)
	}
	updated := &Organization{ID: childID, TenantID: tenantID, Name: "Updated Child", Type: "department", Status: "active", Code: "client-code", Path: "/client/path", Depth: 99}
	if err := repo.UpdateOrganization(ctx, updated); err != nil {
		t.Fatalf("UpdateOrganization returned error: %v", err)
	}
	if updated.Code != "update-child" || updated.Path != "/update-root/parent/child" || updated.Depth != 2 {
		t.Fatalf("immutable fields were not restored: %#v", updated)
	}
}

func TestOrganizationRepositoryUpdateOrganizationRejectsActiveReferences(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	tenantID := uuid.New()
	rootID := uuid.New()
	orgID := uuid.New()
	accountID := uuid.New()
	roleID := uuid.New()
	seedTenant(t, db, tenantID, "org-reference-"+tenantID.String())
	seedOrganizations(t, db, []testOrganization{
		{ID: rootID, TenantID: tenantID, Name: "Root", Code: "reference-root", Type: "company", Path: "/reference-root", Depth: 0},
		{ID: orgID, TenantID: tenantID, ParentID: &rootID, Name: "Scoped", Code: "reference-scoped", Type: "fleet", Path: "/reference-root/scoped", Depth: 1},
	})
	seedAccount(t, db, tenantID, accountID, "org-reference-user")
	seedRole(t, db, tenantID, roleID, "org-reference-role")
	seedAccountRole(t, db, tenantID, accountID, roleID, "organization", &orgID)

	err := NewOrganizationRepository(db).UpdateOrganization(ctx, &Organization{ID: orgID, TenantID: tenantID, Name: "Scoped", Type: "fleet", Status: "inactive"})
	if !errors.Is(err, ErrOrganizationInUse) {
		t.Fatalf("expected in-use protection, got %v", err)
	}
}

func TestOrganizationRepositoryArchiveOrganizationRules(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	tenantID := uuid.New()
	rootID := uuid.New()
	parentID := uuid.New()
	childID := uuid.New()
	leafID := uuid.New()
	assetOrgID := uuid.New()
	seedTenant(t, db, tenantID, "org-archive-"+tenantID.String())
	seedOrganizations(t, db, []testOrganization{
		{ID: rootID, TenantID: tenantID, Name: "Root", Code: "archive-root", Type: "company", Path: "/archive-root", Depth: 0},
		{ID: parentID, TenantID: tenantID, ParentID: &rootID, Name: "Parent", Code: "archive-parent", Type: "region", Path: "/archive-root/parent", Depth: 1},
		{ID: childID, TenantID: tenantID, ParentID: &parentID, Name: "Child", Code: "archive-child", Type: "department", Status: "inactive", Path: "/archive-root/parent/child", Depth: 2},
		{ID: leafID, TenantID: tenantID, ParentID: &rootID, Name: "Leaf", Code: "archive-leaf", Type: "fleet", Path: "/archive-root/leaf", Depth: 1},
		{ID: assetOrgID, TenantID: tenantID, ParentID: &rootID, Name: "Asset Org", Code: "archive-asset", Type: "fleet", Path: "/archive-root/asset", Depth: 1},
	})
	if _, err := db.ExecContext(ctx, `
		INSERT INTO assets (id, tenant_id, org_id, asset_type_id, name, code, status, lifecycle_status)
		SELECT $1, $2, $3, id, 'Archive Test Asset', $4, 'active', 'operating'
		FROM asset_types WHERE code = 'vehicle'`, uuid.New(), tenantID, assetOrgID, "archive-asset-"+uuid.NewString()); err != nil {
		t.Fatalf("seed organization asset: %v", err)
	}
	repo := NewOrganizationRepository(db)

	if err := repo.ArchiveOrganization(ctx, tenantID, rootID); !errors.Is(err, ErrOrganizationRootProtected) {
		t.Fatalf("expected root protection, got %v", err)
	}
	if err := repo.ArchiveOrganization(ctx, tenantID, parentID); !errors.Is(err, ErrOrganizationHasChildren) {
		t.Fatalf("expected child protection, got %v", err)
	}
	if err := repo.ArchiveOrganization(ctx, tenantID, assetOrgID); !errors.Is(err, ErrOrganizationInUse) {
		t.Fatalf("expected asset reference protection, got %v", err)
	}
	if err := repo.ArchiveOrganization(ctx, tenantID, leafID); err != nil {
		t.Fatalf("ArchiveOrganization returned error: %v", err)
	}
	var status string
	if err := db.QueryRowContext(ctx, `SELECT status FROM organizations WHERE id = $1`, leafID).Scan(&status); err != nil || status != "archived" {
		t.Fatalf("expected archived row to remain, status=%q err=%v", status, err)
	}
}

func TestOrganizationRepositoryListManagementAndDetail(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	tenantID := uuid.New()
	rootID := uuid.New()
	activeID := uuid.New()
	inactiveID := uuid.New()
	archivedID := uuid.New()
	seedTenant(t, db, tenantID, "org-management-"+tenantID.String())
	seedOrganizations(t, db, []testOrganization{
		{ID: rootID, TenantID: tenantID, Name: "Root", Code: "management-root", Type: "company", Path: "/management-root", Depth: 0},
		{ID: activeID, TenantID: tenantID, ParentID: &rootID, Name: "Active Fleet", Code: "management-active", Type: "fleet", Path: "/management-root/active", Depth: 1},
		{ID: inactiveID, TenantID: tenantID, ParentID: &rootID, Name: "Inactive Fleet", Code: "management-inactive", Type: "fleet", Status: "inactive", Path: "/management-root/inactive", Depth: 1},
		{ID: archivedID, TenantID: tenantID, ParentID: &rootID, Name: "Archived Fleet", Code: "management-archived", Type: "fleet", Status: "archived", Path: "/management-root/archived", Depth: 1},
	})
	repo := NewOrganizationRepository(db)
	tenantScope := &AccountScope{TenantID: tenantID, HasTenantScope: true}

	result, err := repo.ListManagement(ctx, tenantID, OrganizationListFilter{Page: PageRequest{Page: 1, PageSize: 1}, Type: "fleet", Sort: "name:asc"}, tenantScope)
	if err != nil {
		t.Fatalf("ListManagement returned error: %v", err)
	}
	if len(result.Items) != 1 || result.Pagination.Total != 3 || result.Pagination.TotalPages != 3 {
		t.Fatalf("unexpected management page: %#v", result)
	}
	archived, err := repo.ListManagement(ctx, tenantID, OrganizationListFilter{Page: PageRequest{Page: 1, PageSize: 20}, Status: "archived"}, tenantScope)
	if err != nil || len(archived.Items) != 1 || archived.Items[0].ID != archivedID {
		t.Fatalf("expected archived organization, result=%#v err=%v", archived, err)
	}

	limited, err := repo.ListManagement(ctx, tenantID, OrganizationListFilter{Page: PageRequest{Page: 1, PageSize: 20}}, &AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{activeID}})
	if err != nil || len(limited.Items) != 1 || limited.Items[0].ID != activeID {
		t.Fatalf("unexpected organization-scoped result: %#v err=%v", limited, err)
	}
	if _, err := repo.GetDetail(ctx, tenantID, inactiveID, &AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{inactiveID}}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected inactive detail hidden from organization scope, got %v", err)
	}
	detail, err := repo.GetDetail(ctx, tenantID, activeID, tenantScope)
	if err != nil {
		t.Fatalf("GetDetail returned error: %v", err)
	}
	if detail.ParentName != "Root" || detail.DirectChildCount != 0 || detail.DescendantCount != 0 {
		t.Fatalf("unexpected detail: %#v", detail)
	}
}

type testOrganization struct {
	ID       uuid.UUID
	TenantID uuid.UUID
	ParentID *uuid.UUID
	Name     string
	Code     string
	Type     string
	Status   string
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
		status := org.Status
		if status == "" {
			status = "active"
		}
		_, err := db.ExecContext(context.Background(), `
			INSERT INTO organizations (id, tenant_id, parent_id, name, code, type, status, path, depth)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			org.ID, org.TenantID, org.ParentID, org.Name, org.Code, org.Type, status, org.Path, org.Depth,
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
