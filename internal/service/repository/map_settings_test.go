package repository

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestMapSettingsRepositoryGetFallsBackWhenConfiguredLayerIsNotRenderable(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Map Tenant', 'active')`,
		tenantID, "map-settings-"+tenantID.String(),
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO tenant_map_settings (
			tenant_id,
			default_provider_id,
			default_layer_id,
			display_coord_system,
			settings
		)
		SELECT $1, provider.id, layer.id, 'gcj02', '{"source":"test"}'::jsonb
		FROM map_providers provider
		JOIN map_layers layer ON layer.provider_id = provider.id AND layer.code = 'standard'
		WHERE provider.code = 'amap'`,
		tenantID,
	)
	if err != nil {
		t.Fatalf("seed tenant map settings: %v", err)
	}

	repo := NewMapSettingsRepository(db)
	settings, err := repo.Get(ctx, tenantID)
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if settings.Provider != "osm" {
		t.Fatalf("expected osm provider, got %s", settings.Provider)
	}
	if settings.DisplayCoordSystem != "wgs84" {
		t.Fatalf("expected wgs84 display coord system, got %s", settings.DisplayCoordSystem)
	}
	if settings.RequiresCoordinateCorrection {
		t.Fatal("expected unrenderable amap config to fall back without coordinate correction")
	}
}

func TestMapSettingsRepositoryGetTenantRenderableSettings(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	providerID := uuid.New()
	layerID := uuid.New()
	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Renderable Map Tenant', 'active')`,
		tenantID, "map-settings-renderable-"+tenantID.String(),
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO map_providers (id, code, name, default_coord_system, metadata)
		VALUES ($1, 'test-gcj', 'Test GCJ', 'gcj02', '{"requires_coord_transform":true}'::jsonb)`,
		providerID,
	)
	if err != nil {
		t.Fatalf("seed map provider: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO map_layers (id, provider_id, code, name, layer_type, url_template, metadata)
		VALUES ($1, $2, 'standard', 'Test GCJ Standard', 'tile', 'https://example.test/{z}/{x}/{y}.png', '{"attribution":"Test Maps"}'::jsonb)`,
		layerID, providerID,
	)
	if err != nil {
		t.Fatalf("seed map layer: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO tenant_map_settings (
			tenant_id,
			default_provider_id,
			default_layer_id,
			display_coord_system,
			settings
		)
		VALUES ($1, $2, $3, 'gcj02', '{"source":"test"}'::jsonb)`,
		tenantID, providerID, layerID,
	)
	if err != nil {
		t.Fatalf("seed tenant map settings: %v", err)
	}

	repo := NewMapSettingsRepository(db)
	settings, err := repo.Get(ctx, tenantID)
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if settings.Provider != "test-gcj" {
		t.Fatalf("expected test-gcj provider, got %s", settings.Provider)
	}
	if settings.DisplayCoordSystem != "gcj02" {
		t.Fatalf("expected gcj02 display coord system, got %s", settings.DisplayCoordSystem)
	}
	if settings.TileURLTemplate != "https://example.test/{z}/{x}/{y}.png" {
		t.Fatalf("unexpected tile url template: %s", settings.TileURLTemplate)
	}
	if !settings.RequiresCoordinateCorrection {
		t.Fatal("expected test-gcj to require coordinate correction")
	}
}

func TestMapSettingsRepositoryGetFallbackSettings(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Fallback Map Tenant', 'active')`,
		tenantID, "map-settings-fallback-"+tenantID.String(),
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}

	repo := NewMapSettingsRepository(db)
	settings, err := repo.Get(ctx, tenantID)
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if settings.Provider != "osm" {
		t.Fatalf("expected osm provider, got %s", settings.Provider)
	}
	if settings.DisplayCoordSystem != "wgs84" {
		t.Fatalf("expected wgs84 display coord system, got %s", settings.DisplayCoordSystem)
	}
	if settings.RequiresCoordinateCorrection {
		t.Fatal("expected OSM fallback to avoid coordinate correction")
	}
}
