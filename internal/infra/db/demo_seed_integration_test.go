package db

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestRunMigrationsSeedsPlayableDemoTrack(t *testing.T) {
	dsn := os.Getenv("OPENFMS_MIGRATION_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("OPENFMS_MIGRATION_TEST_DATABASE_URL is not set")
	}

	migrationsDir := filepath.Join("..", "..", "..", "migrations")
	if err := RunMigrations(dsn, migrationsDir); err != nil {
		t.Fatalf("RunMigrations returned error: %v", err)
	}

	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open migrated db: %v", err)
	}
	defer conn.Close()

	var trackPoints int
	err = conn.QueryRowContext(context.Background(), `
		SELECT COUNT(*)
		FROM telemetry_observations
		WHERE tenant_id = (SELECT id FROM tenants WHERE slug = 'default')
		  AND asset_id = '30000000-0000-0000-0000-000000000002'::uuid
		  AND ts >= '2026-07-05 00:00:00+08'::timestamptz
		  AND ts < '2026-07-06 00:00:00+08'::timestamptz
	`).Scan(&trackPoints)
	if err != nil {
		t.Fatalf("count demo track points: %v", err)
	}
	if trackPoints < 6 {
		t.Fatalf("expected playable demo track to have at least 6 points, got %d", trackPoints)
	}
}

func TestRunMigrationsUsesReadableDemoResourceCodes(t *testing.T) {
	dsn := os.Getenv("OPENFMS_MIGRATION_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("OPENFMS_MIGRATION_TEST_DATABASE_URL is not set")
	}

	migrationsDir := filepath.Join("..", "..", "..", "migrations")
	if err := RunMigrations(dsn, migrationsDir); err != nil {
		t.Fatalf("RunMigrations returned error: %v", err)
	}

	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open migrated db: %v", err)
	}
	defer conn.Close()

	ctx := context.Background()
	assertCode := func(table string, id string, expected string) {
		t.Helper()
		var code string
		query := "SELECT code FROM " + table + " WHERE id = $1"
		if err := conn.QueryRowContext(ctx, query, id).Scan(&code); err != nil {
			t.Fatalf("query %s code for %s: %v", table, id, err)
		}
		if code != expected {
			t.Fatalf("expected %s code %q, got %q", table, expected, code)
		}
	}

	assertCode("assets", "30000000-0000-0000-0000-000000000001", "A1001")
	assertCode("assets", "30000000-0000-0000-0000-000000000002", "A1002")
	assertCode("assets", "30000000-0000-0000-0000-000000000003", "B2001")
	assertCode("organizations", "10000000-0000-0000-0000-000000000001", "FLEET-SH")
	assertCode("organizations", "10000000-0000-0000-0000-000000000002", "FLEET-BJ")

	var invalidPaths int
	if err := conn.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM organizations
		WHERE tenant_id = (SELECT id FROM tenants WHERE slug = 'default')
		  AND path LIKE '%/fleet-1000000000000000000000000000000%'
	`).Scan(&invalidPaths); err != nil {
		t.Fatalf("check legacy organization paths: %v", err)
	}
	if invalidPaths != 0 {
		t.Fatalf("expected demo organization paths to be rewritten, got %d legacy paths", invalidPaths)
	}
}

func TestRunMigrationsSeedsOrganizationManagementHierarchy(t *testing.T) {
	dsn := os.Getenv("OPENFMS_MIGRATION_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("OPENFMS_MIGRATION_TEST_DATABASE_URL is not set")
	}

	migrationsDir := filepath.Join("..", "..", "..", "migrations")
	if err := RunMigrations(dsn, migrationsDir); err != nil {
		t.Fatalf("RunMigrations returned error: %v", err)
	}
	if err := RunMigrations(dsn, migrationsDir); err != nil {
		t.Fatalf("repeated RunMigrations returned error: %v", err)
	}

	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open migrated db: %v", err)
	}
	defer conn.Close()

	type expectedOrganization struct {
		id       string
		parentID string
		code     string
		depth    int
	}
	expected := []expectedOrganization{
		{
			id:       "71000000-0000-0000-0000-000000000001",
			parentID: "10000000-0000-0000-0000-000000000001",
			code:     "PD-OPS",
			depth:    2,
		},
		{
			id:       "71000000-0000-0000-0000-000000000002",
			parentID: "10000000-0000-0000-0000-000000000002",
			code:     "SY-OPS",
			depth:    2,
		},
	}

	ctx := context.Background()
	for _, want := range expected {
		var parentID, code, path, parentPath string
		var depth, parentDepth int
		err := conn.QueryRowContext(ctx, `
			SELECT organization.parent_id::text,
			       organization.code,
			       organization.path,
			       organization.depth,
			       parent.path,
			       parent.depth
			FROM organizations organization
			JOIN organizations parent ON parent.id = organization.parent_id
			WHERE organization.id = $1
		`, want.id).Scan(&parentID, &code, &path, &depth, &parentPath, &parentDepth)
		if err != nil {
			t.Fatalf("query demo organization %s: %v", want.id, err)
		}
		if parentID != want.parentID || code != want.code || depth != want.depth {
			t.Fatalf(
				"unexpected demo organization %s: parent=%s code=%s depth=%d",
				want.id,
				parentID,
				code,
				depth,
			)
		}
		if path != parentPath+"/"+code || depth != parentDepth+1 {
			t.Fatalf("organization %s path/depth is inconsistent with its parent", want.id)
		}
	}

	var lifecycleCount int
	if err := conn.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM organizations organization
		JOIN organizations parent ON parent.id = organization.parent_id
		JOIN tenants tenant ON tenant.id = organization.tenant_id
		WHERE organization.id = '71000000-0000-0000-0000-000000000003'::uuid
		  AND tenant.slug = 'default'
		  AND parent.code = 'root'
		  AND organization.code = 'LIFECYCLE-TEST'
		  AND organization.status = 'active'
		  AND organization.path = parent.path || '/LIFECYCLE-TEST'
		  AND organization.depth = parent.depth + 1
	`).Scan(&lifecycleCount); err != nil {
		t.Fatalf("query lifecycle acceptance organization: %v", err)
	}
	if lifecycleCount != 1 {
		t.Fatalf("expected one lifecycle acceptance organization, got %d", lifecycleCount)
	}

	assetOrganizations := map[string]string{
		"30000000-0000-0000-0000-000000000001": "10000000-0000-0000-0000-000000000001",
		"30000000-0000-0000-0000-000000000002": "10000000-0000-0000-0000-000000000001",
		"30000000-0000-0000-0000-000000000003": "10000000-0000-0000-0000-000000000002",
	}
	for assetID, wantOrganizationID := range assetOrganizations {
		var organizationID string
		if err := conn.QueryRowContext(ctx, `SELECT org_id::text FROM assets WHERE id = $1`, assetID).Scan(&organizationID); err != nil {
			t.Fatalf("query asset %s organization: %v", assetID, err)
		}
		if organizationID != wantOrganizationID {
			t.Fatalf("asset %s organization changed to %s", assetID, organizationID)
		}
	}

	var organizationReadPermissions, organizationWritePermissions int
	if err := conn.QueryRowContext(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE permission.code = 'organization:read'),
			COUNT(*) FILTER (WHERE permission.code = 'organization:write')
		FROM accounts account
		JOIN account_roles account_role ON account_role.account_id = account.id
		JOIN role_permissions role_permission ON role_permission.role_id = account_role.role_id
		JOIN permissions permission ON permission.id = role_permission.permission_id
		JOIN tenants tenant ON tenant.id = account.tenant_id
		WHERE tenant.slug = 'default'
		  AND account.username = 'east_ops'
		  AND account_role.scope_type = 'organization'
	`).Scan(&organizationReadPermissions, &organizationWritePermissions); err != nil {
		t.Fatalf("query east_ops organization permissions: %v", err)
	}
	if organizationReadPermissions != 1 {
		t.Fatalf("expected east_ops to have organization:read once, got %d", organizationReadPermissions)
	}
	if organizationWritePermissions != 0 {
		t.Fatalf("expected east_ops not to have organization:write, got %d", organizationWritePermissions)
	}
}

func TestRunMigrationsSeedsAccountAccessManagementSchema(t *testing.T) {
	dsn := os.Getenv("OPENFMS_MIGRATION_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("OPENFMS_MIGRATION_TEST_DATABASE_URL is not set")
	}

	migrationsDir := filepath.Join("..", "..", "..", "migrations")
	if err := RunMigrations(dsn, migrationsDir); err != nil {
		t.Fatalf("RunMigrations returned error: %v", err)
	}
	if err := RunMigrations(dsn, migrationsDir); err != nil {
		t.Fatalf("repeated RunMigrations returned error: %v", err)
	}

	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open migrated db: %v", err)
	}
	defer conn.Close()

	ctx := context.Background()
	const expectedPasswordHash = "$2a$10$R2yWYk2lc9nI1Pl931qKTe0IR3nClLdF66x7Z6c9Ng/LTzJpmhfyG"
	var accountID, passwordHash, status string
	var authVersion int
	if err := conn.QueryRowContext(ctx, `
		SELECT id::text, password_hash, status, auth_version
		FROM accounts
		WHERE username = 'east_ops'
		  AND tenant_id = (SELECT id FROM tenants WHERE slug = 'default')
	`).Scan(&accountID, &passwordHash, &status, &authVersion); err != nil {
		t.Fatalf("query east_ops account baseline: %v", err)
	}
	if accountID != "70000000-0000-0000-0000-000000000001" {
		t.Fatalf("expected east_ops identity to remain stable, got %s", accountID)
	}
	if passwordHash != expectedPasswordHash {
		t.Fatal("expected east_ops password hash to remain unchanged")
	}
	if status != "active" || authVersion != 1 {
		t.Fatalf("expected active account with auth_version 1, got status=%s auth_version=%d", status, authVersion)
	}

	var systemRoles int
	if err := conn.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM roles role
		JOIN tenants tenant ON tenant.id = role.tenant_uuid
		WHERE tenant.slug = 'default'
		  AND role.code IN ('admin', 'operator', 'viewer')
		  AND role.is_system
		  AND role.status = 'active'
		  AND NULLIF(role.description, '') IS NOT NULL
	`).Scan(&systemRoles); err != nil {
		t.Fatalf("count normalized system roles: %v", err)
	}
	if systemRoles != 3 {
		t.Fatalf("expected three normalized system roles, got %d", systemRoles)
	}

	var eastBindingCount int
	if err := conn.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM account_roles binding
		JOIN accounts account ON account.id = binding.account_id
		JOIN roles role ON role.id = binding.role_id
		WHERE account.username = 'east_ops'
		  AND role.code = 'operator'
		  AND binding.scope_type = 'organization'
		  AND binding.scope_id = '10000000-0000-0000-0000-000000000001'::uuid
	`).Scan(&eastBindingCount); err != nil {
		t.Fatalf("count east_ops role binding: %v", err)
	}
	if eastBindingCount != 1 {
		t.Fatalf("expected east_ops organization binding to remain unchanged, got %d", eastBindingCount)
	}

	var operatorDriverRead, operatorDriverWrite int
	if err := conn.QueryRowContext(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE permission.code = 'person:read'),
			COUNT(*) FILTER (WHERE permission.code = 'person:write')
		FROM role_permissions role_permission
		JOIN roles role ON role.id = role_permission.role_id
		JOIN tenants tenant ON tenant.id = role.tenant_uuid
		JOIN permissions permission ON permission.id = role_permission.permission_id
		WHERE tenant.slug = 'default' AND role.code = 'operator'
	`).Scan(&operatorDriverRead, &operatorDriverWrite); err != nil {
		t.Fatalf("query operator driver permissions: %v", err)
	}
	if operatorDriverRead != 1 || operatorDriverWrite != 0 {
		t.Fatalf("expected operator person:read only, got read=%d write=%d", operatorDriverRead, operatorDriverWrite)
	}

	var driverSeedCount, assignmentSeedCount int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM drivers WHERE id::text LIKE '61000000-0000-0000-0000-00000000000_'`).Scan(&driverSeedCount); err != nil {
		t.Fatalf("count demo drivers: %v", err)
	}
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM driver_asset_assignments WHERE id::text LIKE '62000000-0000-0000-0000-00000000000_'`).Scan(&assignmentSeedCount); err != nil {
		t.Fatalf("count demo driver assignments: %v", err)
	}
	if driverSeedCount != 3 || assignmentSeedCount != 3 {
		t.Fatalf("expected three demo drivers and assignments, got drivers=%d assignments=%d", driverSeedCount, assignmentSeedCount)
	}

	var assignmentIntervalConstraints int
	if err := conn.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM pg_constraint
		WHERE conrelid = 'driver_asset_assignments'::regclass
		  AND conname IN (
		      'driver_assignments_no_driver_overlap',
		      'driver_assignments_no_asset_overlap'
		  )
		  AND contype = 'x'
	`).Scan(&assignmentIntervalConstraints); err != nil {
		t.Fatalf("query driver assignment interval constraints: %v", err)
	}
	if assignmentIntervalConstraints != 2 {
		t.Fatalf("expected two assignment interval exclusion constraints, got %d", assignmentIntervalConstraints)
	}

	var btreeGISTExtensions int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM pg_extension WHERE extname = 'btree_gist'`).Scan(&btreeGISTExtensions); err != nil {
		t.Fatalf("query btree_gist extension: %v", err)
	}
	if btreeGISTExtensions != 1 {
		t.Fatalf("expected btree_gist extension, got %d", btreeGISTExtensions)
	}

	var uniqueRoleCodeIndexes int
	if err := conn.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM pg_indexes
		WHERE schemaname = 'public' AND indexname = 'uq_roles_tenant_uuid_code'
		  AND indexdef LIKE 'CREATE UNIQUE INDEX%'
	`).Scan(&uniqueRoleCodeIndexes); err != nil {
		t.Fatalf("query role code unique index: %v", err)
	}
	if uniqueRoleCodeIndexes != 1 {
		t.Fatalf("expected one unique role code index, got %d", uniqueRoleCodeIndexes)
	}

	var migrationVersion int
	if err := conn.QueryRowContext(ctx, `SELECT MAX(version) FROM schema_migrations`).Scan(&migrationVersion); err != nil {
		t.Fatalf("query schema migration version: %v", err)
	}
	if migrationVersion != 29 {
		t.Fatalf("expected schema version 29, got %d", migrationVersion)
	}
}
