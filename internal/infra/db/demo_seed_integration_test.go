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
