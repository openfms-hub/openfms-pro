package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

// Runs against the actual migration seed, not a mocked provider/layer catalog.
func TestMapDefaultLayerSeedAndTenantIsolation(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	repo := NewMapSettingsRepository(db)
	tenantA, tenantB := uuid.New(), uuid.New()
	for _, id := range []uuid.UUID{tenantA, tenantB} {
		if _, err := db.ExecContext(ctx, `INSERT INTO tenants (id, slug, name, status) VALUES ($1, $2, 'Layer Test', 'active')`, id, "layer-test-"+id.String()); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if _, err := db.ExecContext(context.Background(), `DELETE FROM tenants WHERE id=$1`, id); err != nil {
				t.Errorf("cleanup tenant: %v", err)
			}
		})
	}
	for _, tc := range []struct {
		code, layer, coord, layerType string
		secrets                       map[string]string
	}{
		{"google", "roadmap", "wgs84", "tile", map[string]string{"api_key": "test-only"}},
		{"mapbox", "streets", "wgs84", "vector", map[string]string{"access_token": "test-only"}},
		{"amap", "standard", "gcj02", "tile", map[string]string{"api_key": "test-only", "security_js_code": "test-only"}},
		{"baidu", "standard", "bd09", "tile", map[string]string{"ak": "test-only"}},
	} {
		t.Run(tc.code, func(t *testing.T) {
			var providerID, expectedLayer uuid.UUID
			if err := db.QueryRowContext(ctx, `SELECT p.id, l.id FROM map_providers p JOIN map_layers l ON l.provider_id=p.id AND l.code=$2 WHERE p.code=$1`, tc.code, tc.layer).Scan(&providerID, &expectedLayer); err != nil {
				t.Fatalf("migration seed: %v", err)
			}
			updated, err := repo.UpdateProviderConfig(ctx, MapProviderConfigInput{TenantID: tenantA, ProviderID: providerID, Enabled: true, SecretConfig: tc.secrets})
			if err != nil {
				t.Fatal(err)
			}
			if !updated.Renderable {
				t.Fatalf("expected provider to be renderable: %+v", updated)
			}
			providers, err := repo.ListProviders(ctx, tenantA)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, p := range providers {
				if p.Code == tc.code {
					found = true
					if p.ProviderType != tc.layerType {
						t.Errorf("listed layer type = %s, want %s", p.ProviderType, tc.layerType)
					}
				}
			}
			if !found {
				t.Fatal("missing listed provider")
			}
			settings, err := repo.SetDefaultProvider(ctx, tenantA, providerID)
			if err != nil {
				t.Fatal(err)
			}
			if settings.Provider != tc.code || settings.DisplayCoordSystem != tc.coord {
				t.Fatalf("settings: %+v", settings)
			}
			var layerID uuid.UUID
			if err := db.QueryRowContext(ctx, `SELECT default_layer_id FROM tenant_map_settings WHERE tenant_id=$1`, tenantA).Scan(&layerID); err != nil {
				t.Fatal(err)
			}
			if layerID != expectedLayer {
				t.Fatalf("layer = %s, want %s", layerID, expectedLayer)
			}
			other, err := repo.Get(ctx, tenantB)
			if err != nil || other.Provider != "osm" {
				t.Fatalf("other tenant settings = %+v, %v", other, err)
			}
			otherProviders, err := repo.ListProviders(ctx, tenantB)
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range otherProviders {
				if p.ID == providerID && (p.Enabled || p.IsDefault || p.CredentialStatus == "configured") {
					t.Fatalf("other tenant leaked configuration: %+v", p)
				}
			}
		})
	}
}

func TestMapDefaultLayerErrors(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	repo := NewMapSettingsRepository(db)
	tenantID, providerID := uuid.New(), uuid.New()
	if _, err := db.ExecContext(ctx, `INSERT INTO tenants (id, slug, name, status) VALUES ($1, $2, 'Missing Layer Test', 'active')`, tenantID, "missing-layer-"+tenantID.String()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := db.ExecContext(context.Background(), `DELETE FROM tenants WHERE id=$1`, tenantID); err != nil {
			t.Error(err)
		}
		if _, err := db.ExecContext(context.Background(), `DELETE FROM map_providers WHERE id=$1`, providerID); err != nil {
			t.Error(err)
		}
	})
	if _, err := db.ExecContext(ctx, `INSERT INTO map_providers (id, code, name, default_coord_system) VALUES ($1, $2, 'Missing Layer', 'wgs84')`, providerID, "missing-layer-"+providerID.String()); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetDefaultProvider(ctx, tenantID, providerID); !errors.Is(err, ErrMapProviderDisabled) {
		t.Fatalf("disabled: %v", err)
	}
	if _, err := repo.UpdateProviderConfig(ctx, MapProviderConfigInput{TenantID: tenantID, ProviderID: providerID, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetDefaultProvider(ctx, tenantID, providerID); !errors.Is(err, ErrMapProviderDefaultLayerMissing) {
		t.Fatalf("no layers: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO map_layers (provider_id, code, name, layer_type) VALUES ($1, 'satellite', 'Satellite', 'tile')`, providerID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetDefaultProvider(ctx, tenantID, providerID); !errors.Is(err, ErrMapProviderDefaultLayerMissing) {
		t.Fatalf("must not choose arbitrary layer: %v", err)
	}
	var googleID uuid.UUID
	if err := db.QueryRowContext(ctx, `SELECT id FROM map_providers WHERE code='google'`).Scan(&googleID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetDefaultProvider(ctx, tenantID, googleID); !errors.Is(err, ErrMapProviderDisabled) {
		t.Fatalf("disabled google: %v", err)
	}
	// Enabled legacy config without credentials must still reject switching.
	if _, err := db.ExecContext(ctx, `INSERT INTO tenant_map_provider_configs (tenant_id, provider_id, enabled) VALUES ($1, $2, true)`, tenantID, googleID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SetDefaultProvider(ctx, tenantID, googleID); !errors.Is(err, ErrMapProviderCredentialRequired) {
		t.Fatalf("missing credential: %v", err)
	}
	if _, err := repo.SetDefaultProvider(ctx, tenantID, uuid.New()); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown provider: %v", err)
	}
}
