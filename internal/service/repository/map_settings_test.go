package repository

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestMapSettingsRepositoryGetReturnsPlaceholderForSDKProviderWithoutTiles(t *testing.T) {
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
	// amap has a browser SDK adapter but its seed layer has no tile URL: the backend keeps
	// the provider and reports placeholder, and the client decides native vs. OSM fallback
	// once it knows whether the SDK loaded (see resolveMapRuntime).
	if settings.Provider != "amap" {
		t.Fatalf("expected amap provider, got %s", settings.Provider)
	}
	if settings.RenderMode != "placeholder" || settings.RuntimeWarning != "map_provider.placeholder_rendering" {
		t.Fatalf("expected placeholder render mode with warning, got mode=%s warning=%s", settings.RenderMode, settings.RuntimeWarning)
	}
	if settings.TileURLTemplate != defaultMapTileURLTemplate {
		t.Fatalf("expected OSM tile URL for the client fallback, got %s", settings.TileURLTemplate)
	}
	if settings.DisplayCoordSystem != "gcj02" || !settings.RequiresCoordinateCorrection {
		t.Fatalf("expected gcj02 with coordinate correction, got coord=%s correction=%v", settings.DisplayCoordSystem, settings.RequiresCoordinateCorrection)
	}
}

func TestMapSettingsRepositoryGetTenantRenderableSettings(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	providerID := uuid.New()
	layerID := uuid.New()
	providerCode := "test-gcj-" + providerID.String()
	t.Cleanup(func() {
		ctx := context.Background()
		if _, err := db.ExecContext(ctx, `DELETE FROM tenants WHERE id = $1`, tenantID); err != nil {
			t.Errorf("clean up map settings tenant: %v", err)
		}
		if _, err := db.ExecContext(ctx, `DELETE FROM map_providers WHERE id = $1`, providerID); err != nil {
			t.Errorf("clean up test map provider: %v", err)
		}
	})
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
		VALUES ($1, $2, 'Test GCJ', 'gcj02', '{"requires_coord_transform":true}'::jsonb)`,
		providerID, providerCode,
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
	if settings.Provider != providerCode {
		t.Fatalf("expected %s provider, got %s", providerCode, settings.Provider)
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

func TestMapSettingsRepositoryListProvidersShowsRuntimeView(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Map Provider Tenant', 'active')`,
		tenantID, "map-provider-list-"+tenantID.String(),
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
		SELECT $1, provider.id, layer.id, 'wgs84', '{"source":"test"}'::jsonb
		FROM map_providers provider
		JOIN map_layers layer ON layer.provider_id = provider.id AND layer.code = 'standard'
		WHERE provider.code = 'osm'`,
		tenantID,
	)
	if err != nil {
		t.Fatalf("seed tenant map settings: %v", err)
	}

	repo := NewMapSettingsRepository(db)
	providers, err := repo.ListProviders(ctx, tenantID)
	if err != nil {
		t.Fatalf("ListProviders returned error: %v", err)
	}
	if len(providers) == 0 {
		t.Fatal("expected seeded map providers")
	}

	var osm *MapProvider
	var amap *MapProvider
	for i := range providers {
		if providers[i].Code == "osm" {
			osm = &providers[i]
		}
		if providers[i].Code == "amap" {
			amap = &providers[i]
		}
	}
	if osm == nil {
		t.Fatal("expected osm provider")
	}
	if !osm.Enabled || !osm.IsDefault {
		t.Fatalf("expected osm enabled default provider, got enabled=%v default=%v", osm.Enabled, osm.IsDefault)
	}
	if osm.TileURLTemplate != defaultMapTileURLTemplate {
		t.Fatalf("unexpected osm tile url: %s", osm.TileURLTemplate)
	}
	if osm.DisplayCoordSystem != "wgs84" {
		t.Fatalf("expected osm display coord system wgs84, got %s", osm.DisplayCoordSystem)
	}
	if amap == nil {
		t.Fatal("expected amap provider shape")
	}
	if amap.Enabled {
		t.Fatal("expected amap disabled until tenant config enables it")
	}
	if !amap.RequiresCoordinateCorrection {
		t.Fatal("expected amap to require coordinate correction")
	}
}

func TestMapSettingsRepositorySetDefaultProviderRejectsMissingCredentials(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Map Switch Tenant', 'active')`,
		tenantID, "map-switch-"+tenantID.String(),
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}

	var amapID uuid.UUID
	err = db.QueryRowContext(ctx, `SELECT id FROM map_providers WHERE code = 'amap'`).Scan(&amapID)
	if err != nil {
		t.Fatalf("lookup amap: %v", err)
	}

	repo := NewMapSettingsRepository(db)
	_, err = repo.SetDefaultProvider(ctx, tenantID, amapID)
	if err == nil {
		t.Fatal("expected amap with missing credentials to be rejected")
	}
}

func TestMapSettingsRepositoryConfiguredPlaceholderProviderCanBecomeDefault(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	accountID := uuid.New()
	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Map Placeholder Tenant', 'active')`,
		tenantID, "map-placeholder-"+tenantID.String(),
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO accounts (id, tenant_id, username, password_hash, display_name, status)
		VALUES ($1, $2, $3, 'hash', 'Map Admin', 'active')`,
		accountID, tenantID, "map-admin-"+accountID.String(),
	)
	if err != nil {
		t.Fatalf("seed account: %v", err)
	}

	var amapID uuid.UUID
	err = db.QueryRowContext(ctx, `SELECT id FROM map_providers WHERE code = 'amap'`).Scan(&amapID)
	if err != nil {
		t.Fatalf("lookup amap: %v", err)
	}

	repo := NewMapSettingsRepository(db)
	provider, err := repo.UpdateProviderConfig(ctx, MapProviderConfigInput{
		TenantID:   tenantID,
		ProviderID: amapID,
		Enabled:    true,
		SecretConfig: map[string]string{
			"api_key":          "amap-test-key",
			"security_js_code": "amap-test-security",
		},
		ActorID: accountID,
	})
	if err != nil {
		t.Fatalf("UpdateProviderConfig returned error: %v", err)
	}
	// amap has a client SDK adapter and configured credentials, so it is listed as native.
	if !provider.Renderable || provider.RenderMode != "native" || provider.AdapterKind != "amap_js" || provider.RuntimeWarning != "" || provider.Readiness != "ready" {
		t.Fatalf("expected native amap provider, got renderable=%v mode=%s adapter=%s warning=%q readiness=%s", provider.Renderable, provider.RenderMode, provider.AdapterKind, provider.RuntimeWarning, provider.Readiness)
	}

	settings, err := repo.SetDefaultProvider(ctx, tenantID, amapID)
	if err != nil {
		t.Fatalf("SetDefaultProvider returned error: %v", err)
	}
	if settings.Provider != "amap" {
		t.Fatalf("expected amap provider, got %s", settings.Provider)
	}
	if settings.RenderMode != "placeholder" {
		t.Fatalf("expected placeholder render mode, got %s", settings.RenderMode)
	}
	if settings.TileURLTemplate != defaultMapTileURLTemplate {
		t.Fatalf("expected fallback tile URL for placeholder mode, got %s", settings.TileURLTemplate)
	}
	if !settings.RequiresCoordinateCorrection || settings.DisplayCoordSystem != "gcj02" {
		t.Fatalf("expected amap display coordinate behavior, got coord=%s correction=%v", settings.DisplayCoordSystem, settings.RequiresCoordinateCorrection)
	}
}

func TestMapSettingsRepositorySetDefaultProviderSwitchesRenderableProvider(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Map Switch Renderable Tenant', 'active')`,
		tenantID, "map-switch-renderable-"+tenantID.String(),
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}

	var osmID uuid.UUID
	err = db.QueryRowContext(ctx, `SELECT id FROM map_providers WHERE code = 'osm'`).Scan(&osmID)
	if err != nil {
		t.Fatalf("lookup osm: %v", err)
	}

	repo := NewMapSettingsRepository(db)
	settings, err := repo.SetDefaultProvider(ctx, tenantID, osmID)
	if err != nil {
		t.Fatalf("SetDefaultProvider returned error: %v", err)
	}
	if settings.Provider != "osm" {
		t.Fatalf("expected osm settings, got %s", settings.Provider)
	}

	providers, err := repo.ListProviders(ctx, tenantID)
	if err != nil {
		t.Fatalf("ListProviders returned error: %v", err)
	}
	for _, provider := range providers {
		if provider.Code == "osm" && !provider.IsDefault {
			t.Fatal("expected osm to be default")
		}
	}
}

func TestResolveMapProviderCredentialStatusFollowsMask(t *testing.T) {
	configured := map[string]interface{}{"api_key": map[string]interface{}{"configured": true, "last4": "abcd"}}
	cases := []struct {
		name   string
		code   string
		stored string
		mask   map[string]interface{}
		want   string
	}{
		{"stale not_configured with configured mask", "google", "not_configured", configured, "configured"},
		{"stale configured with empty mask", "google", "configured", map[string]interface{}{}, "not_configured"},
		{"empty stored value", "google", "", configured, "configured"},
		{"explicit invalid is kept", "google", "invalid", configured, "invalid"},
		{"provider without required keys", "osm", "not_configured", map[string]interface{}{}, "configured"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveMapProviderCredentialStatus(tc.code, tc.stored, tc.mask); got != tc.want {
				t.Fatalf("expected %s, got %s", tc.want, got)
			}
		})
	}
}

func TestMapSettingsRepositoryStaleStoredStatusDoesNotBlockDefault(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Map Stale Status Tenant', 'active')`,
		tenantID, "map-stale-status-"+tenantID.String(),
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}

	var googleID uuid.UUID
	if err := db.QueryRowContext(ctx, `SELECT id FROM map_providers WHERE code = 'google'`).Scan(&googleID); err != nil {
		t.Fatalf("lookup google: %v", err)
	}
	// Keys written outside UpdateProviderConfig: the mask says configured, the stored status is stale.
	_, err = db.ExecContext(ctx, `
		INSERT INTO tenant_map_provider_configs (tenant_id, provider_id, enabled, secret_config, secret_mask, status)
		VALUES ($1, $2, true, '{"api_key":"test-key"}'::jsonb, '{"api_key":{"configured":true,"last4":"-key"}}'::jsonb, 'not_configured')
		ON CONFLICT (tenant_id, provider_id) DO UPDATE
		SET enabled = true, secret_config = EXCLUDED.secret_config, secret_mask = EXCLUDED.secret_mask, status = 'not_configured'`,
		tenantID, googleID,
	)
	if err != nil {
		t.Fatalf("seed stale google config: %v", err)
	}

	repo := NewMapSettingsRepository(db)
	providers, err := repo.ListProviders(ctx, tenantID)
	if err != nil {
		t.Fatalf("ListProviders returned error: %v", err)
	}
	found := false
	for _, provider := range providers {
		if provider.Code != "google" {
			continue
		}
		found = true
		if provider.CredentialStatus != "configured" || len(provider.MissingSecretKeys) != 0 {
			t.Fatalf("expected configured google with no missing keys, got status=%s missing=%v", provider.CredentialStatus, provider.MissingSecretKeys)
		}
	}
	if !found {
		t.Fatal("google provider not listed")
	}

	settings, err := repo.SetDefaultProvider(ctx, tenantID, googleID)
	if err != nil {
		t.Fatalf("SetDefaultProvider returned error: %v", err)
	}
	if settings.Provider != "google" {
		t.Fatalf("expected google provider, got %s", settings.Provider)
	}
}
