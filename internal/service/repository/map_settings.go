package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

const (
	defaultMapProvider        = "osm"
	defaultMapTileURLTemplate = "https://tile.openstreetmap.org/{z}/{x}/{y}.png"
	defaultMapCoordSystem     = "wgs84"
	defaultMapAttribution     = "OpenStreetMap contributors"
)

var ErrMapProviderNotRenderable = errors.New("map provider is not renderable")
var ErrMapProviderDefaultLayerMissing = errors.New("map provider default layer is missing")

const defaultMapLayerCode = "standard"

// The seed defines one conventional default layer per provider; never select an arbitrary
// layer (e.g. satellite) when that convention is absent. This map is the single source of
// the convention: SetDefaultProvider reads it through mapProviderDefaultLayerCode and
// ListProviders passes it to SQL through mapProviderDefaultLayersJSON.
var mapProviderDefaultLayers = map[string]string{
	"google": "roadmap",
	"mapbox": "streets",
}

// MapProviderNativeAdapterKind returns the browser SDK adapter kind the web client can render
// natively for a provider, or "" when the client has no adapter yet (mapbox).
// Keep in step with the adapters in web/src/map/adapterFactory.ts.
func MapProviderNativeAdapterKind(code string) string {
	switch code {
	case "amap":
		return "amap_js"
	case "baidu":
		return "bmapgl"
	case "google":
		return "google_maps_js"
	default:
		return ""
	}
}

func mapProviderDefaultLayerCode(code string) string {
	if layer, ok := mapProviderDefaultLayers[code]; ok {
		return layer
	}
	return defaultMapLayerCode
}

func mapProviderDefaultLayersJSON() string {
	encoded, err := json.Marshal(mapProviderDefaultLayers)
	if err != nil {
		return "{}"
	}
	return string(encoded)
}

type MapSettings struct {
	Provider                     string  `json:"provider"`
	StyleURL                     *string `json:"style_url"`
	TileURLTemplate              string  `json:"tile_url_template"`
	DisplayCoordSystem           string  `json:"display_coord_system"`
	Attribution                  string  `json:"attribution"`
	RequiresCoordinateCorrection bool    `json:"requires_coordinate_correction"`
	AdapterKind                  string  `json:"adapter_kind"`
	RenderMode                   string  `json:"render_mode"`
	RuntimeWarning               string  `json:"runtime_warning,omitempty"`
}

type MapProvider struct {
	ID                           uuid.UUID              `json:"id"`
	Code                         string                 `json:"code"`
	Name                         string                 `json:"name"`
	ProviderType                 string                 `json:"provider_type"`
	Enabled                      bool                   `json:"enabled"`
	IsDefault                    bool                   `json:"is_default"`
	Renderable                   bool                   `json:"renderable"`
	AdapterKind                  string                 `json:"adapter_kind"`
	RenderMode                   string                 `json:"render_mode"`
	RuntimeWarning               string                 `json:"runtime_warning,omitempty"`
	CredentialRequired           bool                   `json:"credential_required"`
	CredentialStatus             string                 `json:"credential_status"`
	RequiredSecretKeys           []string               `json:"required_secret_keys"`
	MissingSecretKeys            []string               `json:"missing_secret_keys"`
	Readiness                    string                 `json:"readiness"`
	ReadinessReason              string                 `json:"readiness_reason"`
	CredentialMask               map[string]interface{} `json:"credential_mask"`
	PublicConfig                 map[string]interface{} `json:"public_config"`
	StyleURL                     *string                `json:"style_url"`
	TileURLTemplate              string                 `json:"tile_url_template"`
	DisplayCoordSystem           string                 `json:"display_coord_system"`
	Attribution                  string                 `json:"attribution"`
	RequiresCoordinateCorrection bool                   `json:"requires_coordinate_correction"`
	Metadata                     map[string]interface{} `json:"metadata"`
}

type MapProviderConfigInput struct {
	TenantID        uuid.UUID
	ProviderID      uuid.UUID
	Enabled         bool
	PublicConfig    map[string]interface{}
	SecretConfig    map[string]string
	ClearSecretKeys []string
	ActorID         uuid.UUID
}

type MapSettingsRepository interface {
	Get(ctx context.Context, tenantID uuid.UUID) (*MapSettings, error)
	ListProviders(ctx context.Context, tenantID uuid.UUID) ([]MapProvider, error)
	UpdateProviderConfig(ctx context.Context, input MapProviderConfigInput) (MapProvider, error)
	SetDefaultProvider(ctx context.Context, tenantID uuid.UUID, providerID uuid.UUID) (*MapSettings, error)
	// ResolveBrowserCredentials is the single entry point for browser-side map keys.
	ResolveBrowserCredentials(ctx context.Context, tenantID uuid.UUID, providerCode string) (BrowserCredentials, error)
}

type pgMapSettingsRepository struct {
	db *sql.DB
}

func NewMapSettingsRepository(db *sql.DB) MapSettingsRepository {
	return &pgMapSettingsRepository{db: db}
}

func (r *pgMapSettingsRepository) Get(ctx context.Context, tenantID uuid.UUID) (*MapSettings, error) {
	var settings MapSettings
	var providerCoordSystem string
	var requiresCorrection bool
	var attribution sql.NullString
	var tileURL sql.NullString
	var styleURL sql.NullString

	err := r.db.QueryRowContext(ctx, `
		SELECT
			provider.code,
			COALESCE(layer.url_template, ''),
			tenant_settings.display_coord_system,
			COALESCE(layer.metadata->>'attribution', provider.metadata->>'attribution', ''),
			COALESCE(layer.metadata->>'style_url', provider.metadata->>'style_url', ''),
			provider.default_coord_system,
			COALESCE((provider.metadata->>'requires_coord_transform')::boolean, false)
		FROM tenant_map_settings tenant_settings
		JOIN map_providers provider ON provider.id = tenant_settings.default_provider_id
		LEFT JOIN map_layers layer ON layer.id = tenant_settings.default_layer_id
		WHERE tenant_settings.tenant_id = $1`,
		tenantID,
	).Scan(
		&settings.Provider,
		&tileURL,
		&settings.DisplayCoordSystem,
		&attribution,
		&styleURL,
		&providerCoordSystem,
		&requiresCorrection,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fallbackMapSettings(), nil
		}
		return nil, fmt.Errorf("get map settings: %w", err)
	}
	if (!tileURL.Valid || tileURL.String == "") && (!styleURL.Valid || styleURL.String == "") {
		if mapProviderSupportsPlaceholder(settings.Provider) {
			settings.TileURLTemplate = defaultMapTileURLTemplate
			settings.Attribution = attributionValue(attribution)
			settings.AdapterKind = "maplibre_raster"
			settings.RenderMode = "placeholder"
			settings.RuntimeWarning = "map_provider.placeholder_rendering"
			settings.RequiresCoordinateCorrection = requiresCorrection || settings.DisplayCoordSystem != defaultMapCoordSystem
			return &settings, nil
		}
		return fallbackMapSettings(), nil
	}

	settings.TileURLTemplate = defaultMapTileURLTemplate
	if tileURL.Valid && tileURL.String != "" {
		settings.TileURLTemplate = tileURL.String
	}
	if styleURL.Valid && styleURL.String != "" {
		settings.StyleURL = &styleURL.String
	}
	settings.Attribution = defaultMapAttribution
	if attribution.Valid && attribution.String != "" {
		settings.Attribution = attribution.String
	}
	if settings.DisplayCoordSystem == "" {
		settings.DisplayCoordSystem = providerCoordSystem
	}
	settings.AdapterKind = "maplibre_raster"
	settings.RenderMode = "native"
	settings.RequiresCoordinateCorrection = requiresCorrection || settings.DisplayCoordSystem != defaultMapCoordSystem
	return &settings, nil
}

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
			COALESCE(tenant_settings.default_provider_id = provider.id, false),
			COALESCE(config.enabled, provider.code = 'osm'),
			COALESCE(config.public_config, '{}'::jsonb),
			COALESCE(config.secret_mask, '{}'::jsonb),
			COALESCE(config.status, CASE WHEN provider.code = 'osm' THEN 'configured' ELSE 'not_configured' END)
		FROM map_providers provider
		LEFT JOIN map_layers layer
		  ON layer.provider_id = provider.id
		 AND layer.code = COALESCE($2::jsonb ->> provider.code, $3::text)
		LEFT JOIN tenant_map_settings tenant_settings
		  ON tenant_settings.tenant_id = $1
		LEFT JOIN tenant_map_provider_configs config
		  ON config.tenant_id = $1
		 AND config.provider_id = provider.id
		ORDER BY provider.code ASC`,
		tenantID, mapProviderDefaultLayersJSON(), defaultMapLayerCode,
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
		var publicConfigBytes []byte
		var credentialMaskBytes []byte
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
			&provider.Enabled,
			&publicConfigBytes,
			&credentialMaskBytes,
			&provider.CredentialStatus,
		); err != nil {
			return nil, fmt.Errorf("scan map provider: %w", err)
		}
		if tileURL.Valid {
			provider.TileURLTemplate = tileURL.String
		}
		if styleURL.Valid && styleURL.String != "" {
			provider.StyleURL = &styleURL.String
		}
		if attribution.Valid && attribution.String != "" {
			provider.Attribution = attribution.String
		}
		provider.Metadata = map[string]interface{}{}
		if len(metadataBytes) > 0 {
			_ = json.Unmarshal(metadataBytes, &provider.Metadata)
		}
		provider.PublicConfig = map[string]interface{}{}
		if len(publicConfigBytes) > 0 {
			_ = json.Unmarshal(publicConfigBytes, &provider.PublicConfig)
		}
		provider.CredentialMask = map[string]interface{}{}
		if len(credentialMaskBytes) > 0 {
			_ = json.Unmarshal(credentialMaskBytes, &provider.CredentialMask)
		}
		provider.CredentialRequired = mapProviderCredentialRequired(provider.Code, provider.Metadata)
		provider.RequiredSecretKeys = mapProviderRequiredSecretKeys(provider.Code)
		provider.CredentialStatus = resolveMapProviderCredentialStatus(provider.Code, provider.CredentialStatus, provider.CredentialMask)
		provider.AdapterKind = "maplibre_raster"
		provider.RenderMode = "native"
		provider.Renderable = provider.Enabled && (provider.TileURLTemplate != "" || provider.StyleURL != nil)
		if provider.Enabled && !provider.Renderable && mapProviderSupportsPlaceholder(provider.Code) {
			provider.Renderable = true
			provider.RenderMode = "placeholder"
			provider.RuntimeWarning = "map_provider.placeholder_rendering"
		}
		if provider.CredentialRequired && provider.CredentialStatus != "configured" {
			provider.Renderable = false
		}
		// Same rule as /map-settings: a provider with a client SDK adapter and configured
		// credentials is rendered natively; the client falls back to OSM if the SDK fails to load.
		if kind := MapProviderNativeAdapterKind(provider.Code); kind != "" && provider.RenderMode == "placeholder" &&
			provider.Renderable && provider.CredentialStatus == "configured" {
			provider.RenderMode = "native"
			provider.AdapterKind = kind
			provider.RuntimeWarning = ""
		}
		provider.MissingSecretKeys = mapProviderMissingSecretKeys(provider.RequiredSecretKeys, provider.CredentialMask)
		provider.Readiness, provider.ReadinessReason = mapProviderReadiness(provider)
		providers = append(providers, provider)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate map providers: %w", err)
	}
	return providers, nil
}

func (r *pgMapSettingsRepository) UpdateProviderConfig(ctx context.Context, input MapProviderConfigInput) (MapProvider, error) {
	if input.TenantID == uuid.Nil || input.ProviderID == uuid.Nil {
		return MapProvider{}, ErrInvalidArgument
	}
	provider, existingSecrets, err := r.loadProviderConfig(ctx, input.TenantID, input.ProviderID)
	if err != nil {
		return MapProvider{}, err
	}
	nextSecrets := make(map[string]string, len(existingSecrets)+len(input.SecretConfig))
	for key, value := range existingSecrets {
		nextSecrets[key] = value
	}
	for _, key := range input.ClearSecretKeys {
		delete(nextSecrets, strings.TrimSpace(key))
	}
	for key, value := range input.SecretConfig {
		trimmedKey := strings.TrimSpace(key)
		trimmedValue := strings.TrimSpace(value)
		if trimmedKey == "" || trimmedValue == "" {
			continue
		}
		nextSecrets[trimmedKey] = trimmedValue
	}
	mask := maskMapProviderSecrets(nextSecrets)
	status := mapProviderCredentialStatus(provider.Code, mask)
	if input.Enabled && mapProviderCredentialRequired(provider.Code, provider.Metadata) && status != "configured" {
		return MapProvider{}, ErrMapProviderCredentialRequired
	}

	publicJSON, err := json.Marshal(coalesceMap(input.PublicConfig))
	if err != nil {
		return MapProvider{}, ErrInvalidArgument
	}
	secretJSON, err := json.Marshal(nextSecrets)
	if err != nil {
		return MapProvider{}, ErrInvalidArgument
	}
	maskJSON, err := json.Marshal(mask)
	if err != nil {
		return MapProvider{}, ErrInvalidArgument
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO tenant_map_provider_configs (
			tenant_id,
			provider_id,
			enabled,
			public_config,
			secret_config,
			secret_mask,
			status,
			updated_by,
			updated_at
		)
		VALUES ($1, $2, $3, $4::jsonb, $5::jsonb, $6::jsonb, $7, NULLIF($8, '00000000-0000-0000-0000-000000000000')::uuid, NOW())
		ON CONFLICT (tenant_id, provider_id) DO UPDATE
		SET
			enabled = EXCLUDED.enabled,
			public_config = EXCLUDED.public_config,
			secret_config = EXCLUDED.secret_config,
			secret_mask = EXCLUDED.secret_mask,
			status = EXCLUDED.status,
			updated_by = EXCLUDED.updated_by,
			updated_at = NOW()`,
		input.TenantID,
		input.ProviderID,
		input.Enabled,
		string(publicJSON),
		string(secretJSON),
		string(maskJSON),
		status,
		input.ActorID,
	)
	if err != nil {
		return MapProvider{}, fmt.Errorf("update map provider config: %w", err)
	}
	providers, err := r.ListProviders(ctx, input.TenantID)
	if err != nil {
		return MapProvider{}, err
	}
	for _, provider := range providers {
		if provider.ID == input.ProviderID {
			return provider, nil
		}
	}
	return MapProvider{}, ErrNotFound
}

func (r *pgMapSettingsRepository) SetDefaultProvider(ctx context.Context, tenantID uuid.UUID, providerID uuid.UUID) (*MapSettings, error) {
	provider, _, err := r.loadProviderConfig(ctx, tenantID, providerID)
	if err != nil {
		return nil, err
	}
	if !provider.Enabled {
		return nil, ErrMapProviderDisabled
	}
	if provider.CredentialRequired && provider.CredentialStatus != "configured" {
		return nil, ErrMapProviderCredentialRequired
	}
	var layerID uuid.UUID
	var displayCoordSystem string
	var tileURL sql.NullString
	var styleURL sql.NullString

	err = r.db.QueryRowContext(ctx, `
		SELECT
			layer.id,
			provider.default_coord_system,
			COALESCE(layer.url_template, ''),
			COALESCE(layer.metadata->>'style_url', provider.metadata->>'style_url', '')
		FROM map_providers provider
		JOIN map_layers layer
		  ON layer.provider_id = provider.id
		 AND layer.code = $2
		WHERE provider.id = $1`,
		providerID, mapProviderDefaultLayerCode(provider.Code),
	).Scan(&layerID, &displayCoordSystem, &tileURL, &styleURL)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrMapProviderDefaultLayerMissing
		}
		return nil, fmt.Errorf("lookup map provider default layer: %w", err)
	}
	if (!tileURL.Valid || tileURL.String == "") && (!styleURL.Valid || styleURL.String == "") && !mapProviderSupportsPlaceholder(provider.Code) {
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

func (r *pgMapSettingsRepository) loadProviderConfig(ctx context.Context, tenantID uuid.UUID, providerID uuid.UUID) (MapProvider, map[string]string, error) {
	var provider MapProvider
	var metadataBytes []byte
	var publicConfigBytes []byte
	var secretConfigBytes []byte
	var credentialMaskBytes []byte
	err := r.db.QueryRowContext(ctx, `
		SELECT
			provider.id,
			provider.code,
			provider.name,
			COALESCE(provider.metadata, '{}'::jsonb),
			COALESCE(config.enabled, provider.code = 'osm'),
			COALESCE(config.public_config, '{}'::jsonb),
			COALESCE(config.secret_config, '{}'::jsonb),
			COALESCE(config.secret_mask, '{}'::jsonb),
			COALESCE(config.status, CASE WHEN provider.code = 'osm' THEN 'configured' ELSE 'not_configured' END)
		FROM map_providers provider
		LEFT JOIN tenant_map_provider_configs config
		  ON config.tenant_id = $1
		 AND config.provider_id = provider.id
		WHERE provider.id = $2`,
		tenantID,
		providerID,
	).Scan(
		&provider.ID,
		&provider.Code,
		&provider.Name,
		&metadataBytes,
		&provider.Enabled,
		&publicConfigBytes,
		&secretConfigBytes,
		&credentialMaskBytes,
		&provider.CredentialStatus,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return MapProvider{}, nil, ErrNotFound
		}
		return MapProvider{}, nil, fmt.Errorf("load map provider config: %w", err)
	}
	provider.Metadata = map[string]interface{}{}
	if len(metadataBytes) > 0 {
		_ = json.Unmarshal(metadataBytes, &provider.Metadata)
	}
	provider.PublicConfig = map[string]interface{}{}
	if len(publicConfigBytes) > 0 {
		_ = json.Unmarshal(publicConfigBytes, &provider.PublicConfig)
	}
	provider.CredentialMask = map[string]interface{}{}
	if len(credentialMaskBytes) > 0 {
		_ = json.Unmarshal(credentialMaskBytes, &provider.CredentialMask)
	}
	provider.CredentialRequired = mapProviderCredentialRequired(provider.Code, provider.Metadata)
	provider.RequiredSecretKeys = mapProviderRequiredSecretKeys(provider.Code)
	provider.CredentialStatus = resolveMapProviderCredentialStatus(provider.Code, provider.CredentialStatus, provider.CredentialMask)
	provider.MissingSecretKeys = mapProviderMissingSecretKeys(provider.RequiredSecretKeys, provider.CredentialMask)
	provider.Readiness, provider.ReadinessReason = mapProviderReadiness(provider)
	secrets := map[string]string{}
	if len(secretConfigBytes) > 0 {
		_ = json.Unmarshal(secretConfigBytes, &secrets)
	}
	return provider, secrets, nil
}

func fallbackMapSettings() *MapSettings {
	return &MapSettings{
		Provider:                     defaultMapProvider,
		TileURLTemplate:              defaultMapTileURLTemplate,
		DisplayCoordSystem:           defaultMapCoordSystem,
		Attribution:                  defaultMapAttribution,
		RequiresCoordinateCorrection: false,
		AdapterKind:                  "maplibre_raster",
		RenderMode:                   "fallback",
	}
}

func attributionValue(value sql.NullString) string {
	if value.Valid && value.String != "" {
		return value.String
	}
	return defaultMapAttribution
}

func coalesceMap(value map[string]interface{}) map[string]interface{} {
	if value == nil {
		return map[string]interface{}{}
	}
	return value
}

func mapProviderCredentialRequired(code string, metadata map[string]interface{}) bool {
	if code == "osm" {
		return false
	}
	if value, ok := metadata["credential_required"].(bool); ok {
		return value
	}
	switch code {
	case "amap", "baidu", "google", "mapbox":
		return true
	default:
		return false
	}
}

func mapProviderRequiredSecretKeys(code string) []string {
	switch code {
	case "amap":
		return []string{"api_key", "security_js_code"}
	case "baidu":
		return []string{"ak"}
	case "google":
		return []string{"api_key"}
	case "mapbox":
		return []string{"access_token"}
	default:
		return nil
	}
}

func mapProviderSupportsPlaceholder(code string) bool {
	switch code {
	case "amap", "baidu", "google", "mapbox":
		return true
	default:
		return false
	}
}

func maskMapProviderSecrets(secrets map[string]string) map[string]interface{} {
	mask := map[string]interface{}{}
	for key, value := range secrets {
		if strings.TrimSpace(value) == "" {
			continue
		}
		mask[key] = map[string]interface{}{
			"configured": true,
			"last4":      lastN(value, 4),
		}
	}
	return mask
}

func mapProviderCredentialStatus(code string, mask map[string]interface{}) string {
	keys := mapProviderRequiredSecretKeys(code)
	if len(keys) == 0 {
		return "configured"
	}
	for _, key := range keys {
		if !credentialMaskConfigured(mask, key) {
			return "not_configured"
		}
	}
	return "configured"
}

// resolveMapProviderCredentialStatus derives the credential status from the secret mask so a
// stale stored status (for example keys written without going through UpdateProviderConfig)
// cannot disagree with missing_secret_keys. Only an explicit "invalid" mark is kept, because
// the mask cannot tell whether a configured key was rejected.
func resolveMapProviderCredentialStatus(code, stored string, mask map[string]interface{}) string {
	if stored == "invalid" {
		return stored
	}
	return mapProviderCredentialStatus(code, mask)
}

func mapProviderMissingSecretKeys(required []string, mask map[string]interface{}) []string {
	missing := make([]string, 0)
	for _, key := range required {
		if strings.TrimSpace(key) == "" {
			continue
		}
		if !credentialMaskConfigured(mask, key) {
			missing = append(missing, key)
		}
	}
	return missing
}

func mapProviderReadiness(provider MapProvider) (string, string) {
	if !provider.Enabled {
		return "disabled", "map_provider.readiness_disabled"
	}
	if provider.CredentialRequired && len(provider.MissingSecretKeys) > 0 {
		return "missing_credentials", "map_provider.readiness_missing_credentials"
	}
	if !provider.Renderable {
		return "not_renderable", "map_provider.readiness_not_renderable"
	}
	if provider.RenderMode == "placeholder" {
		return "placeholder", "map_provider.readiness_placeholder"
	}
	return "ready", "map_provider.readiness_ready"
}

func credentialMaskConfigured(mask map[string]interface{}, key string) bool {
	value, ok := mask[key]
	if !ok {
		return false
	}
	if configured, ok := value.(bool); ok {
		return configured
	}
	if item, ok := value.(map[string]interface{}); ok {
		configured, _ := item["configured"].(bool)
		return configured
	}
	return false
}

func lastN(value string, n int) string {
	if len(value) <= n {
		return value
	}
	return value[len(value)-n:]
}
