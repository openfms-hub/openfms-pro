package repository

import (
	"context"
	"database/sql"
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

type MapSettings struct {
	Provider                     string  `json:"provider"`
	StyleURL                     *string `json:"style_url"`
	TileURLTemplate              string  `json:"tile_url_template"`
	DisplayCoordSystem           string  `json:"display_coord_system"`
	Attribution                  string  `json:"attribution"`
	RequiresCoordinateCorrection bool    `json:"requires_coordinate_correction"`
}

type MapSettingsRepository interface {
	Get(ctx context.Context, tenantID uuid.UUID) (*MapSettings, error)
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

func fallbackMapSettings() *MapSettings {
	return &MapSettings{
		Provider:                     defaultMapProvider,
		TileURLTemplate:              defaultMapTileURLTemplate,
		DisplayCoordSystem:           defaultMapCoordSystem,
		Attribution:                  defaultMapAttribution,
		RequiresCoordinateCorrection: false,
	}
}
