# Product Runtime v1.3 Task 3 Map Provider Management Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a simple self-hosted map provider management foundation so tenant administrators can view configured map providers and switch the active provider without code changes.

**Architecture:** Keep the existing `map_providers`, `map_layers`, and `tenant_map_settings` schema. Add repository methods that expose a frontend-safe provider runtime view and update only tenant default provider/layer/display coordinate settings. The Web adds a small Map Settings page that consumes `/api/map-settings` plus `/api/map-providers` and switches providers; no credentials, SDK-backed providers, or external services are introduced.

**Tech Stack:** Go 1.26, chi, PostgreSQL, React 18, TypeScript, Vitest, Testing Library, Playwright.

---

## Scope Guardrails

- Do not add a new migration unless a current table/column makes the feature impossible.
- Do not store or display commercial credentials, API keys, or secrets.
- Do not integrate AMap/Tencent/Baidu/Google SDKs in v1.3.
- Do not change realtime map or track playback to call `/map-providers`; they continue to use `/map-settings`.
- Do not introduce Kafka/NATS/external queues or any service outside the current Docker app.
- Do not perform a broad sidebar redesign.

## File Structure

- Modify `internal/service/repository/map_settings.go`
  - Add provider runtime view types and methods:
    - `ListProviders(ctx, tenantID)`
    - `SetDefaultProvider(ctx, tenantID, providerID)`
    - optional `UpdateProvider(ctx, tenantID, providerID, input)` only for safe provider/layer metadata if needed by Web.
- Modify `internal/service/repository/map_settings_test.go`
  - Repository tests for provider list and default switching.
- Modify `internal/api/handler/map_settings.go`
  - Add `GET /map-providers` and `POST /map-providers/{id}/set-default`.
  - Add `PUT /map-settings` only if simpler for Web default switching is needed; prefer the explicit set-default endpoint first.
- Modify `internal/api/handler/map_settings_test.go`
  - Handler tests for list and set-default.
- Modify `internal/service/repository/repositories.go`
  - No new repository field expected; extend existing `MapSettingsRepository` interface.
- Modify `internal/api/router/router.go`
  - Wire new routes with `dictionary:read` and `dictionary:write`.
- Modify `web/src/types/index.ts`
  - Add `MapProvider`.
- Modify `web/src/api/client.ts`
  - Add `getMapProviders()` and `setDefaultMapProvider(id)`.
- Create `web/src/utils/mapProviders.ts`
  - Small validation/warning helpers for provider display.
- Create `web/src/test/utils/mapProviders.test.ts`
  - Unit tests for coordinate warning and renderability helpers.
- Create `web/src/pages/MapSettings.tsx`
  - Map provider management page.
- Create `web/src/test/pages/MapSettings.test.tsx`
  - Page tests for viewing current provider and switching default.
- Modify `web/src/App.tsx`
  - Add `/map-settings` route.
- Modify `web/src/components/Layout.tsx`
  - Add sidebar link.
- Modify `web/src/test/components/Layout.test.tsx`
  - Add navigation assertion.
- Modify `web/src/i18n/index.ts`
  - Add nav and page labels.
- Modify `web/src/App.css`
  - Add compact provider grid/status styles if existing classes are insufficient.
- Modify `web/e2e/03-realtime-map.spec.ts` or create `web/e2e/10-map-settings.spec.ts`
  - E2E smoke for listing providers and switching to OSM.

## Task 3.1: Backend Provider Listing

**Files:**
- Modify: `internal/service/repository/map_settings.go`
- Modify: `internal/service/repository/map_settings_test.go`
- Modify: `internal/service/repository/repositories.go`

- [ ] **Step 1: Write failing repository test for provider listing**

Append to `internal/service/repository/map_settings_test.go`:

```go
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
		t.Fatal("expected amap disabled until it has a renderable tile/style URL")
	}
	if !amap.RequiresCoordinateCorrection {
		t.Fatal("expected amap to require coordinate correction")
	}
}
```

- [ ] **Step 2: Run repository map tests and verify RED**

Run:

```bash
go test ./internal/service/repository -run 'MapSettingsRepository'
```

Expected: FAIL because `ListProviders` and `MapProvider` do not exist.

- [ ] **Step 3: Add repository types and interface methods**

Modify `internal/service/repository/map_settings.go`:

```go
type MapProvider struct {
	ID                           uuid.UUID              `json:"id"`
	Code                         string                 `json:"code"`
	Name                         string                 `json:"name"`
	ProviderType                 string                 `json:"provider_type"`
	Enabled                      bool                   `json:"enabled"`
	IsDefault                    bool                   `json:"is_default"`
	StyleURL                     *string                `json:"style_url"`
	TileURLTemplate              string                 `json:"tile_url_template"`
	DisplayCoordSystem           string                 `json:"display_coord_system"`
	Attribution                  string                 `json:"attribution"`
	RequiresCoordinateCorrection bool                   `json:"requires_coordinate_correction"`
	Metadata                     map[string]interface{} `json:"metadata"`
}

type MapSettingsRepository interface {
	Get(ctx context.Context, tenantID uuid.UUID) (*MapSettings, error)
	ListProviders(ctx context.Context, tenantID uuid.UUID) ([]MapProvider, error)
	SetDefaultProvider(ctx context.Context, tenantID uuid.UUID, providerID uuid.UUID) (*MapSettings, error)
}
```

Add JSON scan helper imports if needed:

```go
import "encoding/json"
```

- [ ] **Step 4: Implement `ListProviders`**

Add method in `internal/service/repository/map_settings.go`:

```go
func (r *pgMapSettingsRepository) ListProviders(ctx context.Context, tenantID uuid.UUID) ([]MapProvider, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			provider.id,
			provider.code,
			provider.name,
			COALESCE(layer.layer_type, 'tile'),
			COALESCE(layer.url_template, ''),
			COALESCE(layer.metadata->>'style_url', provider.metadata->>'style_url', ''),
			provider.default_coord_system,
			COALESCE(layer.metadata->>'attribution', provider.metadata->>'attribution', ''),
			COALESCE((provider.metadata->>'requires_coord_transform')::boolean, false),
			COALESCE(provider.metadata, '{}'::jsonb),
			tenant_settings.default_provider_id = provider.id
		FROM map_providers provider
		LEFT JOIN map_layers layer
		  ON layer.provider_id = provider.id
		 AND layer.code = 'standard'
		LEFT JOIN tenant_map_settings tenant_settings
		  ON tenant_settings.tenant_id = $1
		ORDER BY provider.code ASC`,
		tenantID,
	)
	if err != nil {
		return nil, fmt.Errorf("list map providers: %w", err)
	}
	defer rows.Close()

	providers := make([]MapProvider, 0)
	for rows.Next() {
		var provider MapProvider
		var tileURL sql.NullString
		var styleURL sql.NullString
		var attribution sql.NullString
		var metadataBytes []byte
		if err := rows.Scan(
			&provider.ID,
			&provider.Code,
			&provider.Name,
			&provider.ProviderType,
			&tileURL,
			&styleURL,
			&provider.DisplayCoordSystem,
			&attribution,
			&provider.RequiresCoordinateCorrection,
			&metadataBytes,
			&provider.IsDefault,
		); err != nil {
			return nil, fmt.Errorf("scan map provider: %w", err)
		}
		provider.TileURLTemplate = ""
		if tileURL.Valid {
			provider.TileURLTemplate = tileURL.String
		}
		if styleURL.Valid && styleURL.String != "" {
			provider.StyleURL = &styleURL.String
		}
		if attribution.Valid && attribution.String != "" {
			provider.Attribution = attribution.String
		}
		provider.Enabled = provider.TileURLTemplate != "" || provider.StyleURL != nil
		provider.Metadata = map[string]interface{}{}
		if len(metadataBytes) > 0 {
			_ = json.Unmarshal(metadataBytes, &provider.Metadata)
		}
		providers = append(providers, provider)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate map providers: %w", err)
	}
	return providers, nil
}
```

- [ ] **Step 5: Run repository map tests and verify GREEN for listing**

Run:

```bash
go test ./internal/service/repository -run 'MapSettingsRepository'
```

Expected: PASS for existing map settings tests and new listing test.

## Task 3.2: Backend Default Provider Switching API

**Files:**
- Modify: `internal/service/repository/map_settings.go`
- Modify: `internal/service/repository/map_settings_test.go`
- Modify: `internal/api/handler/map_settings.go`
- Modify: `internal/api/handler/map_settings_test.go`
- Modify: `internal/api/router/router.go`

- [ ] **Step 1: Write failing repository test for default switching**

Append to `internal/service/repository/map_settings_test.go`:

```go
func TestMapSettingsRepositorySetDefaultProviderRejectsUnrenderableProvider(t *testing.T) {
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
		t.Fatal("expected unrenderable amap to be rejected")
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
```

- [ ] **Step 2: Run repository map tests and verify RED**

Run:

```bash
go test ./internal/service/repository -run 'MapSettingsRepository'
```

Expected: FAIL because `SetDefaultProvider` is not implemented.

- [ ] **Step 3: Implement `SetDefaultProvider`**

Add errors:

```go
var ErrMapProviderNotRenderable = errors.New("map provider is not renderable")
```

Add method:

```go
func (r *pgMapSettingsRepository) SetDefaultProvider(ctx context.Context, tenantID uuid.UUID, providerID uuid.UUID) (*MapSettings, error) {
	var layerID uuid.UUID
	var displayCoordSystem string
	var tileURL sql.NullString
	var styleURL sql.NullString

	err := r.db.QueryRowContext(ctx, `
		SELECT
			layer.id,
			provider.default_coord_system,
			COALESCE(layer.url_template, ''),
			COALESCE(layer.metadata->>'style_url', provider.metadata->>'style_url', '')
		FROM map_providers provider
		JOIN map_layers layer
		  ON layer.provider_id = provider.id
		 AND layer.code = 'standard'
		WHERE provider.id = $1`,
		providerID,
	).Scan(&layerID, &displayCoordSystem, &tileURL, &styleURL)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("lookup map provider default layer: %w", err)
	}
	if (!tileURL.Valid || tileURL.String == "") && (!styleURL.Valid || styleURL.String == "") {
		return nil, ErrMapProviderNotRenderable
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO tenant_map_settings (
			tenant_id,
			default_provider_id,
			default_layer_id,
			display_coord_system,
			settings,
			updated_at
		)
		VALUES ($1, $2, $3, $4, '{"source":"map_provider_management"}'::jsonb, NOW())
		ON CONFLICT (tenant_id) DO UPDATE
		SET
			default_provider_id = EXCLUDED.default_provider_id,
			default_layer_id = EXCLUDED.default_layer_id,
			display_coord_system = EXCLUDED.display_coord_system,
			settings = tenant_map_settings.settings || EXCLUDED.settings,
			updated_at = NOW()`,
		tenantID, providerID, layerID, displayCoordSystem,
	)
	if err != nil {
		return nil, fmt.Errorf("set default map provider: %w", err)
	}
	return r.Get(ctx, tenantID)
}
```

- [ ] **Step 4: Write failing handler tests**

Extend `internal/api/handler/map_settings_test.go` fake repository with new interface methods.

Add tests:

```go
func TestMapSettingsHandlerListProviders(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	providerID := uuid.New()
	repo := &fakeMapSettingsRepository{
		providers: []repository.MapProvider{{
			ID:                 providerID,
			Code:               "osm",
			Name:               "OpenStreetMap",
			ProviderType:       "tile",
			Enabled:            true,
			IsDefault:          true,
			TileURLTemplate:    "https://tile.openstreetmap.org/{z}/{x}/{y}.png",
			DisplayCoordSystem: "wgs84",
			Attribution:        "OpenStreetMap contributors",
			Metadata:           map[string]interface{}{},
		}},
	}

	rec := serveMapProviderRequest(t, repo, tenantID, accountID, http.MethodGet, "/api/map-providers", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "OpenStreetMap") {
		t.Fatalf("expected provider body, got %s", rec.Body.String())
	}
}

func TestMapSettingsHandlerSetDefaultProvider(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	providerID := uuid.New()
	repo := &fakeMapSettingsRepository{
		settings: &repository.MapSettings{
			Provider:                     "osm",
			TileURLTemplate:              "https://tile.openstreetmap.org/{z}/{x}/{y}.png",
			DisplayCoordSystem:           "wgs84",
			Attribution:                  "OpenStreetMap contributors",
			RequiresCoordinateCorrection: false,
		},
	}

	rec := serveMapProviderRequest(t, repo, tenantID, accountID, http.MethodPost, "/api/map-providers/"+providerID.String()+"/set-default", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if repo.defaultProviderID != providerID {
		t.Fatalf("expected provider %s to be set, got %s", providerID, repo.defaultProviderID)
	}
}
```

Add this helper and extend the fake repository:

```go
func serveMapProviderRequest(
	t *testing.T,
	maps repository.MapSettingsRepository,
	tenantID uuid.UUID,
	accountID uuid.UUID,
	method string,
	target string,
	body io.Reader,
) *httptest.ResponseRecorder {
	t.Helper()
	jwtSvc := auth.NewJWTService("test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "map-admin", tenantID.String(), []string{"admin"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	h := NewMapSettingsHandler(&repository.Repositories{MapSettings: maps}, nil)
	req := httptest.NewRequest(method, target, body)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	router := chi.NewRouter()
	router.Get("/api/map-providers", h.ListProviders)
	router.Post("/api/map-providers/{id}/set-default", h.SetDefaultProvider)
	handler := apimiddleware.RequestID(auth.AuthMiddleware(jwtSvc)(router))
	handler.ServeHTTP(rec, req)
	return rec
}
```

Extend `fakeMapSettingsRepository`:

```go
type fakeMapSettingsRepository struct {
	settings          *repository.MapSettings
	providers         []repository.MapProvider
	gotTenantID       uuid.UUID
	defaultProviderID uuid.UUID
	err               error
}

func (r *fakeMapSettingsRepository) ListProviders(ctx context.Context, tenantID uuid.UUID) ([]repository.MapProvider, error) {
	r.gotTenantID = tenantID
	if r.err != nil {
		return nil, r.err
	}
	return r.providers, nil
}

func (r *fakeMapSettingsRepository) SetDefaultProvider(ctx context.Context, tenantID uuid.UUID, providerID uuid.UUID) (*repository.MapSettings, error) {
	r.gotTenantID = tenantID
	r.defaultProviderID = providerID
	if r.err != nil {
		return nil, r.err
	}
	return r.settings, nil
}
```

- [ ] **Step 5: Implement handler methods and routes**

In `internal/api/handler/map_settings.go`, add concrete handler methods with these rules:
- `ListProviders` parses tenant ID from auth claims, calls `h.repos.MapSettings.ListProviders`, and returns `middleware.JSON(w, http.StatusOK, providers)`.
- `SetDefaultProvider` parses tenant ID from auth claims and provider ID from `chi.URLParam(r, "id")`, calls `h.repos.MapSettings.SetDefaultProvider`, and returns the resulting settings.
- Invalid tenant/provider UUID returns HTTP 400 with `common.bad_request`.
- `repository.ErrMapProviderNotRenderable` returns HTTP 400.
- `repository.ErrNotFound` returns HTTP 404.
- Any other repository error returns HTTP 500.

In `internal/api/router/router.go`, add:

```go
r.With(auth.RequirePermission("dictionary:read")).
	Get("/map-providers", mapSettingsH.ListProviders)
r.With(auth.RequirePermission("dictionary:write")).
	Post("/map-providers/{id}/set-default", mapSettingsH.SetDefaultProvider)
```

- [ ] **Step 6: Run backend map tests and verify GREEN**

Run:

```bash
go test ./internal/service/repository ./internal/api/handler -run 'MapSettings|MapProvider'
```

Expected: PASS.

## Task 3.3: Web Map Settings Page

**Files:**
- Modify: `web/src/types/index.ts`
- Modify: `web/src/api/client.ts`
- Create: `web/src/utils/mapProviders.ts`
- Create: `web/src/test/utils/mapProviders.test.ts`
- Create: `web/src/pages/MapSettings.tsx`
- Create: `web/src/test/pages/MapSettings.test.tsx`
- Modify: `web/src/App.tsx`
- Modify: `web/src/components/Layout.tsx`
- Modify: `web/src/test/components/Layout.test.tsx`
- Modify: `web/src/i18n/index.ts`
- Modify: `web/src/App.css`

- [ ] **Step 1: Write failing utility tests**

Create `web/src/test/utils/mapProviders.test.ts`:

```ts
import { describe, expect, it } from 'vitest'
import { canSelectMapProvider, getCoordinateWarning } from '../../utils/mapProviders'
import type { MapProvider } from '../../types'

const osm: MapProvider = {
  id: 'provider-osm',
  code: 'osm',
  name: 'OpenStreetMap',
  provider_type: 'tile',
  enabled: true,
  is_default: true,
  style_url: null,
  tile_url_template: 'https://tile.openstreetmap.org/{z}/{x}/{y}.png',
  display_coord_system: 'wgs84',
  attribution: 'OpenStreetMap contributors',
  requires_coordinate_correction: false,
  metadata: {},
}

describe('mapProviders', () => {
  it('allows renderable enabled providers to be selected', () => {
    expect(canSelectMapProvider(osm)).toBe(true)
  })

  it('blocks disabled or unrenderable providers', () => {
    expect(canSelectMapProvider({ ...osm, enabled: false })).toBe(false)
    expect(canSelectMapProvider({ ...osm, tile_url_template: '', style_url: null })).toBe(false)
  })

  it('warns when provider needs corrected coordinates', () => {
    expect(getCoordinateWarning({ ...osm, code: 'amap', display_coord_system: 'gcj02', requires_coordinate_correction: true })).toBe('map_settings.coordinate_warning')
    expect(getCoordinateWarning(osm)).toBe('')
  })
})
```

- [ ] **Step 2: Run utility tests and verify RED**

Run:

```bash
cd web && npm run test:unit -- src/test/utils/mapProviders.test.ts
```

Expected: FAIL because utility does not exist.

- [ ] **Step 3: Add types/API/utilities**

Modify `web/src/types/index.ts`:

```ts
export interface MapProvider {
  id: string
  code: string
  name: string
  provider_type: string
  enabled: boolean
  is_default: boolean
  style_url?: string | null
  tile_url_template: string
  display_coord_system: string
  attribution: string
  requires_coordinate_correction: boolean
  metadata: Record<string, any>
}
```

Modify `web/src/api/client.ts`:

```ts
export function getMapProviders() {
  return api.get<any, { data: { data: MapProvider[] } }>('/map-providers').then(r => r.data.data)
}
export function setDefaultMapProvider(id: string) {
  return api.post<any, { data: { data: MapSettings } }>(`/map-providers/${id}/set-default`).then(r => r.data.data)
}
```

Create `web/src/utils/mapProviders.ts`:

```ts
import type { MapProvider } from '../types'

export function canSelectMapProvider(provider: MapProvider) {
  return provider.enabled && Boolean(provider.tile_url_template || provider.style_url)
}

export function getCoordinateWarning(provider?: MapProvider | null) {
  if (!provider) return ''
  return provider.requires_coordinate_correction ? 'map_settings.coordinate_warning' : ''
}
```

- [ ] **Step 4: Run utility tests and verify GREEN**

Run:

```bash
cd web && npm run test:unit -- src/test/utils/mapProviders.test.ts
```

Expected: PASS.

- [ ] **Step 5: Write failing page tests**

Create `web/src/test/pages/MapSettings.test.tsx` with mocked API and i18n. Cover:
- loads current settings and providers.
- displays default provider.
- disables unrenderable provider switch.
- clicking set default calls `setDefaultMapProvider`.

- [ ] **Step 6: Implement `MapSettings` page**

Create `web/src/pages/MapSettings.tsx`:
- Load `getMapSettings()` and `getMapProviders()` on mount.
- Show current provider, coord system, tile/style availability, attribution.
- Render provider table/cards.
- For each provider, show enabled/default/coord system/attribution/warning.
- “Set Default” button disabled when provider is default or `!canSelectMapProvider(provider)`.
- On click, call `setDefaultMapProvider(provider.id)`, refresh current settings/providers.

- [ ] **Step 7: Add route, nav, i18n, styles**

Modify:
- `web/src/App.tsx`: import and route `/map-settings`.
- `web/src/components/Layout.tsx`: add nav item `nav.map_settings`.
- `web/src/test/components/Layout.test.tsx`: assert `nav.map_settings`.
- `web/src/i18n/index.ts`: add `nav.map_settings` and `map_settings.*` labels.
- `web/src/App.css`: add `.provider-grid`, `.provider-card`, `.provider-status`, `.warning-banner` if needed.

- [ ] **Step 8: Run Web tests and verify GREEN**

Run:

```bash
cd web && npm run test:unit -- src/test/utils/mapProviders.test.ts src/test/pages/MapSettings.test.tsx src/test/components/Layout.test.tsx
```

Expected: PASS.

## Task 3.4: E2E And Final Verification

**Files:**
- Create: `web/e2e/10-map-settings.spec.ts`

- [ ] **Step 1: Add E2E smoke**

Create `web/e2e/10-map-settings.spec.ts`:

```ts
import { test, expect } from '@playwright/test'

test.beforeEach(async ({ page }) => {
  await page.goto('/login')
  await page.fill('input[type="text"]', 'admin')
  await page.fill('input[type="password"]', 'admin123')
  await page.click('button[type="submit"]')
  await page.waitForURL('/')
})

test('admin can view map provider settings', async ({ page }) => {
  await page.click('a[href="/map-settings"]')
  await expect(page).toHaveURL('/map-settings')
  await expect(page.getByRole('heading', { name: /Map Settings|地图设置/ })).toBeVisible()
  await expect(page.getByText(/OpenStreetMap|osm|Amap|amap/)).toBeVisible()
  await expect(page.getByText(/Coordinate|坐标/)).toBeVisible()
})
```

- [ ] **Step 2: Run backend tests**

Run:

```bash
go test ./internal/service/repository ./internal/api/handler -run 'MapSettings|MapProvider'
```

Expected: PASS.

- [ ] **Step 3: Run Web targeted tests**

Run:

```bash
cd web && npm run test:unit -- src/test/utils/mapProviders.test.ts src/test/pages/MapSettings.test.tsx src/test/components/Layout.test.tsx
```

Expected: PASS.

- [ ] **Step 4: Run Web build**

Run:

```bash
cd web && npm run build
```

Expected: PASS.

- [ ] **Step 5: Rebuild Docker demo and run E2E**

Run:

```bash
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
cd web && npm run test:e2e -- 10-map-settings.spec.ts
```

Expected: PASS.

- [ ] **Step 6: Check diff and commit**

Run:

```bash
git diff --check
git status --short
git add internal/service/repository/map_settings.go internal/service/repository/map_settings_test.go internal/service/repository/repositories.go internal/api/handler/map_settings.go internal/api/handler/map_settings_test.go internal/api/router/router.go web/src/types/index.ts web/src/api/client.ts web/src/utils/mapProviders.ts web/src/test/utils/mapProviders.test.ts web/src/pages/MapSettings.tsx web/src/test/pages/MapSettings.test.tsx web/src/App.tsx web/src/components/Layout.tsx web/src/test/components/Layout.test.tsx web/src/i18n/index.ts web/src/App.css web/e2e/10-map-settings.spec.ts
git commit -m "feat: add map provider management foundation"
```

Expected: local commit on `codex/product-runtime-v1.3`; do not push.

## Self-Review

- Backend plan covers provider listing, default switching, permissions, and renderability guardrails.
- Web plan covers provider visibility, active provider status, coordinate warning, disabled provider behavior, and navigation.
- E2E plan covers the new page smoke path without relying on paid credentials.
- No tasks add credentials, commercial SDKs, new infrastructure, migrations, notification runtime, or broad UI redesign.
