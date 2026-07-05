package repository

import (
	"context"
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
