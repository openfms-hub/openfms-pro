package db

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestRunMigrationsDropsLegacyMVPTables(t *testing.T) {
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
	legacyNames := []string{
		"fleets",
		"vehicles",
		"telemetry",
		"users",
		"user_roles",
		"legacy_devices",
		"legacy_alerts",
		"legacy_geofences",
	}
	for _, name := range legacyNames {
		var exists bool
		if err := conn.QueryRowContext(ctx, `SELECT to_regclass('public.' || $1) IS NOT NULL`, name).Scan(&exists); err != nil {
			t.Fatalf("check legacy table %s: %v", name, err)
		}
		if exists {
			t.Fatalf("expected legacy table %s to be dropped", name)
		}
	}

	var roleTenantIDColumns int
	if err := conn.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM information_schema.columns
		WHERE table_schema = 'public'
		  AND table_name = 'roles'
		  AND column_name = 'tenant_id'`).Scan(&roleTenantIDColumns); err != nil {
		t.Fatalf("check roles.tenant_id: %v", err)
	}
	if roleTenantIDColumns != 0 {
		t.Fatalf("expected roles.tenant_id to be dropped, got %d columns", roleTenantIDColumns)
	}
}
