package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

const (
	defaultMapProvider        = "osm"
	defaultMapTileURLTemplate = "https://tile.openstreetmap.org/{z}/{x}/{y}.png"
	defaultMapCoordSystem     = "wgs84"
	defaultMapAttribution     = "OpenStreetMap contributors"
)

var ErrMapProviderNotRenderable = errors.New("map provider is not renderable")

type MapSettings struct {
	Provider                     string  `json:"provider"`
	StyleURL                     *string `json:"style_url"`
	TileURLTemplate              string  `json:"tile_url_template"`
	DisplayCoordSystem           string  `json:"display_coord_system"`
	Attribution                  string  `json:"attribution"`
	RequiresCoordinateCorrection bool    `json:"requires_coordinate_correction"`
}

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
			COALESCE(tenant_settings.default_provider_id = provider.id, false)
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

func fallbackMapSettings() *MapSettings {
	return &MapSettings{
		Provider:                     defaultMapProvider,
		TileURLTemplate:              defaultMapTileURLTemplate,
		DisplayCoordSystem:           defaultMapCoordSystem,
		Attribution:                  defaultMapAttribution,
		RequiresCoordinateCorrection: false,
	}
}
