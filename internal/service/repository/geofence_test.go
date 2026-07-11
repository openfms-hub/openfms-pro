package repository

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestGeofenceRepositoryListTargetGeofences(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	orgID := uuid.New()
	geofenceID := uuid.New()
	scopeID := uuid.New()
	slug := "geofence-test-" + tenantID.String()

	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Geofence Tenant', 'active')`,
		tenantID, slug,
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO organizations (id, tenant_id, code, name, type, path, status)
		VALUES ($1, $2, 'fleet-gf', '围栏车队', 'fleet', 'fleet-gf', 'active')`,
		orgID, tenantID,
	)
	if err != nil {
		t.Fatalf("seed organization: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO geofences (id, tenant_id, org_id, name, type, geometry, status)
		VALUES ($1, $2, $3, '上海区域', 'polygon', ST_GeomFromText('POLYGON((121.0 31.0,121.1 31.0,121.1 31.1,121.0 31.1,121.0 31.0))', 4326), 'active')`,
		geofenceID, tenantID, orgID,
	)
	if err != nil {
		t.Fatalf("seed geofence: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO geofence_scopes (id, tenant_id, geofence_id, scope_type, scope_id, include_descendants)
		VALUES ($1, $2, $3, 'organization', $4, true)`,
		scopeID, tenantID, geofenceID, orgID,
	)
	if err != nil {
		t.Fatalf("seed geofence scope: %v", err)
	}

	repo := NewGeofenceRepository(db)
	geofences, err := repo.List(ctx, tenantID.String())
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if len(geofences) != 1 {
		t.Fatalf("expected 1 geofence, got %d", len(geofences))
	}
	got := geofences[0]
	if got.ID != geofenceID || got.Type != "polygon" || got.Status != "active" {
		t.Fatalf("unexpected geofence: %#v", got)
	}
	if got.CoordSystem != "wgs84" || got.DisplayCoordSystem != "gcj02" {
		t.Fatalf("unexpected coord systems: %#v", got)
	}
	if len(got.Scopes) != 1 || got.Scopes[0].ID != scopeID || got.Scopes[0].ScopeID != orgID {
		t.Fatalf("unexpected scopes: %#v", got.Scopes)
	}
}

func TestGeofenceRepositoryListWorkspacePaginatesAndFilters(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	slug := "geofence-workspace-test-" + tenantID.String()
	mustExec(t, db, `INSERT INTO tenants (id, slug, name, status) VALUES ($1, $2, 'Geofence Workspace Tenant', 'active')`, tenantID, slug)
	mustExec(t, db, `
		INSERT INTO geofences (id, tenant_id, name, type, geometry, status)
		VALUES
			($1, $3, 'Workspace Depot', 'polygon', ST_GeomFromText('POLYGON((121.0 31.0,121.1 31.0,121.1 31.1,121.0 31.1,121.0 31.0))', 4326), 'active'),
			($2, $3, 'Workspace Yard', 'circle', ST_GeomFromText('POINT(121.2 31.2)', 4326), 'disabled')`,
		uuid.New(), uuid.New(), tenantID)

	repo := NewGeofenceRepository(db)
	result, err := repo.ListGeofencesWorkspace(ctx, tenantID.String(), GeofenceListFilter{
		Keyword: "Workspace",
		Page:    PageRequest{Page: 1, PageSize: 1},
	})
	if err != nil {
		t.Fatalf("ListGeofencesWorkspace returned error: %v", err)
	}
	if result.Pagination.Page != 1 || result.Pagination.PageSize != 1 || result.Pagination.Total != 2 {
		t.Fatalf("unexpected pagination: %#v", result.Pagination)
	}
	if len(result.Items) != 1 {
		t.Fatalf("expected one paged geofence, got %d", len(result.Items))
	}

	filtered, err := repo.ListGeofencesWorkspace(ctx, tenantID.String(), GeofenceListFilter{
		Status: "disabled",
		Page:   PageRequest{Page: 1, PageSize: 20},
	})
	if err != nil {
		t.Fatalf("ListGeofencesWorkspace filtered returned error: %v", err)
	}
	if filtered.Pagination.Total != 1 || len(filtered.Items) != 1 || filtered.Items[0].Status != "disabled" {
		t.Fatalf("unexpected filtered result pagination=%#v items=%#v", filtered.Pagination, filtered.Items)
	}
}
