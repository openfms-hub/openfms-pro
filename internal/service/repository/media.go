package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type MediaPreviewStatus string

const (
	MediaPreviewAvailable   MediaPreviewStatus = "available"
	MediaPreviewUnavailable MediaPreviewStatus = "unavailable"
	MediaPreviewUnsupported MediaPreviewStatus = "unsupported"
)

type MediaPreviewKind string

const (
	MediaPreviewKindImage MediaPreviewKind = "image"
	MediaPreviewKindVideo MediaPreviewKind = "video"
	MediaPreviewKindAudio MediaPreviewKind = "audio"
	MediaPreviewKindNone  MediaPreviewKind = "none"
)

type MediaPreviewDescriptor struct {
	Status     MediaPreviewStatus
	Kind       MediaPreviewKind
	StorageRef string
}

type MediaChannel struct {
	ID            uuid.UUID
	TenantID      uuid.UUID
	DeviceID      uuid.UUID
	ComponentID   *uuid.UUID
	ComponentName string
	ComponentType string
	ChannelNo     string
	Name          string
	ChannelType   string
	Status        string
	Metadata      map[string]any
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type MediaObject struct {
	ID              uuid.UUID
	TenantID        uuid.UUID
	AssetID         *uuid.UUID
	DeviceID        *uuid.UUID
	DriverID        *uuid.UUID
	EventID         *uuid.UUID
	AlertID         *uuid.UUID
	ChannelID       *uuid.UUID
	Channel         *MediaChannel
	MediaType       string
	StorageURI      string
	StartedAt       *time.Time
	EndedAt         *time.Time
	DurationSeconds *float64
	Metadata        map[string]any
	Preview         MediaPreviewDescriptor
	CreatedAt       time.Time
}

type MediaRepository interface {
	GetByIDScoped(ctx context.Context, id uuid.UUID, scope *AccountScope) (*MediaObject, error)
	ListByAlertScoped(ctx context.Context, alertID uuid.UUID, scope *AccountScope, limit int) ([]*MediaObject, error)
	ListChannelsByDevice(ctx context.Context, tenantID uuid.UUID, deviceID uuid.UUID) ([]*MediaChannel, error)
	CreateChannel(ctx context.Context, channel *MediaChannel) error
}

type pgMediaRepository struct {
	db *sql.DB
}

func NewMediaRepository(db *sql.DB) MediaRepository {
	return &pgMediaRepository{db: db}
}

func (r *pgMediaRepository) GetByIDScoped(ctx context.Context, id uuid.UUID, scope *AccountScope) (*MediaObject, error) {
	if !scope.HasBusinessScope() {
		return nil, ErrNotFound
	}
	media, visibility, err := r.scanMedia(ctx, mediaSelect()+`
		WHERE media.id = $1 AND media.tenant_id = $2`, id, scope.TenantID)
	if err != nil {
		return nil, err
	}
	if scope.HasTenantScope || mediaVisibleToScope(media, visibility, scope) {
		return media, nil
	}
	return nil, ErrNotFound
}

func (r *pgMediaRepository) ListByAlertScoped(ctx context.Context, alertID uuid.UUID, scope *AccountScope, limit int) ([]*MediaObject, error) {
	if !scope.HasBusinessScope() {
		return nil, ErrNotFound
	}
	visible, err := r.alertVisibleToMediaScope(ctx, alertID, scope)
	if err != nil {
		return nil, err
	}
	if !visible {
		return nil, ErrNotFound
	}
	if limit <= 0 {
		limit = 5
	}
	if limit > 20 {
		limit = 20
	}

	rows, err := r.db.QueryContext(ctx, mediaSelect()+`
		WHERE media.alert_id = $1 AND media.tenant_id = $2
		ORDER BY media.created_at DESC
		LIMIT $3`, alertID, scope.TenantID, limit)
	if err != nil {
		return nil, fmt.Errorf("list alert media: %w", err)
	}
	defer rows.Close()

	items := make([]*MediaObject, 0)
	for rows.Next() {
		media, _, err := scanMediaRow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, media)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list alert media rows: %w", err)
	}
	return items, nil
}

func (r *pgMediaRepository) ListChannelsByDevice(ctx context.Context, tenantID uuid.UUID, deviceID uuid.UUID) ([]*MediaChannel, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			channel.id,
			channel.tenant_id,
			channel.device_id,
			channel.component_id,
			COALESCE(component.name, ''),
			COALESCE(component.component_type, ''),
			channel.channel_no,
			COALESCE(channel.name, ''),
			channel.channel_type,
			channel.status,
			channel.metadata,
			channel.created_at,
			channel.updated_at
		FROM media_channels channel
		LEFT JOIN device_components component
		  ON component.id = channel.component_id
		 AND component.tenant_id = channel.tenant_id
		 AND component.device_id = channel.device_id
		WHERE channel.tenant_id = $1 AND channel.device_id = $2
		ORDER BY channel.channel_no ASC, channel.created_at ASC`, tenantID, deviceID)
	if err != nil {
		return nil, fmt.Errorf("list device media channels: %w", err)
	}
	defer rows.Close()

	channels := make([]*MediaChannel, 0)
	for rows.Next() {
		channel, err := scanMediaChannelRow(rows)
		if err != nil {
			return nil, err
		}
		channels = append(channels, channel)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list device media channel rows: %w", err)
	}
	return channels, nil
}

func (r *pgMediaRepository) CreateChannel(ctx context.Context, channel *MediaChannel) error {
	if channel == nil || channel.TenantID == uuid.Nil || channel.DeviceID == uuid.Nil {
		return ErrInvalidArgument
	}
	channel.ChannelNo = strings.TrimSpace(channel.ChannelNo)
	channel.Name = strings.TrimSpace(channel.Name)
	channel.ChannelType = strings.TrimSpace(channel.ChannelType)
	channel.Status = strings.TrimSpace(channel.Status)
	if channel.ChannelNo == "" || channel.ChannelType == "" {
		return ErrInvalidArgument
	}
	if channel.Status == "" {
		channel.Status = "active"
	}
	if channel.ID == uuid.Nil {
		channel.ID = uuid.New()
	}
	metadata := channel.Metadata
	if metadata == nil {
		metadata = map[string]any{}
	}
	metadataBytes, err := json.Marshal(metadata)
	if err != nil {
		return fmt.Errorf("marshal media channel metadata: %w", err)
	}
	_, err = r.db.ExecContext(ctx, `
		INSERT INTO media_channels (
			id, tenant_id, device_id, component_id, channel_no, name, channel_type, status, metadata
		)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7, $8, $9)`,
		channel.ID,
		channel.TenantID,
		channel.DeviceID,
		channel.ComponentID,
		channel.ChannelNo,
		channel.Name,
		channel.ChannelType,
		channel.Status,
		metadataBytes,
	)
	if err != nil {
		return fmt.Errorf("create media channel: %w", err)
	}
	return nil
}

type mediaVisibilityContext struct {
	AssetOrgID            *uuid.UUID
	DeviceBoundAssetOrgID *uuid.UUID
	AlertAssetID          *uuid.UUID
	AlertAssetOrgID       *uuid.UUID
	AlertDeviceID         *uuid.UUID
	AlertDeviceBoundOrgID *uuid.UUID
}

func mediaSelect() string {
	return `
		SELECT
			media.id,
			media.tenant_id,
			media.asset_id,
			media.device_id,
			media.driver_id,
			media.event_id,
			media.alert_id,
			media.channel_id,
			media.media_type,
			media.storage_uri,
			media.started_at,
			media.ended_at,
			media.duration_seconds,
			media.metadata,
			media.created_at,
			channel.id,
			channel.tenant_id,
			channel.device_id,
			channel.component_id,
			COALESCE(component.name, ''),
			COALESCE(component.component_type, ''),
			COALESCE(channel.channel_no, ''),
			COALESCE(channel.name, ''),
			COALESCE(channel.channel_type, ''),
			COALESCE(channel.status, ''),
			channel.metadata,
			channel.created_at,
			channel.updated_at,
			media_asset.org_id,
			(
				SELECT bound_asset.org_id
				FROM asset_device_bindings binding
				JOIN assets bound_asset
				  ON bound_asset.id = binding.asset_id
				 AND bound_asset.tenant_id = binding.tenant_id
				WHERE binding.tenant_id = media.tenant_id
				  AND binding.device_id = COALESCE(media.device_id, channel.device_id)
				  AND binding.status = 'active'
				  AND binding.effective_from <= NOW()
				  AND (binding.effective_to IS NULL OR binding.effective_to > NOW())
				ORDER BY binding.effective_from DESC
				LIMIT 1
			),
			linked_alert.asset_id,
			alert_asset.org_id,
			linked_alert.device_id,
			(
				SELECT bound_asset.org_id
				FROM asset_device_bindings binding
				JOIN assets bound_asset
				  ON bound_asset.id = binding.asset_id
				 AND bound_asset.tenant_id = binding.tenant_id
				WHERE binding.tenant_id = linked_alert.tenant_id
				  AND binding.device_id = linked_alert.device_id
				  AND binding.status = 'active'
				  AND binding.effective_from <= NOW()
				  AND (binding.effective_to IS NULL OR binding.effective_to > NOW())
				ORDER BY binding.effective_from DESC
				LIMIT 1
			)
		FROM media_objects media
		LEFT JOIN media_channels channel
		  ON channel.id = media.channel_id
		 AND channel.tenant_id = media.tenant_id
		LEFT JOIN device_components component
		  ON component.id = channel.component_id
		 AND component.tenant_id = channel.tenant_id
		 AND component.device_id = channel.device_id
		LEFT JOIN assets media_asset
		  ON media_asset.id = media.asset_id
		 AND media_asset.tenant_id = media.tenant_id
		LEFT JOIN alerts linked_alert
		  ON linked_alert.id = media.alert_id
		 AND linked_alert.tenant_id = media.tenant_id
		LEFT JOIN assets alert_asset
		  ON alert_asset.id = linked_alert.asset_id
		 AND alert_asset.tenant_id = linked_alert.tenant_id
	`
}

func (r *pgMediaRepository) scanMedia(ctx context.Context, query string, args ...any) (*MediaObject, mediaVisibilityContext, error) {
	media, visibility, err := scanMediaRow(r.db.QueryRowContext(ctx, query, args...))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, mediaVisibilityContext{}, ErrNotFound
		}
		return nil, mediaVisibilityContext{}, fmt.Errorf("scan media: %w", err)
	}
	return media, visibility, nil
}

type mediaScanner interface {
	Scan(dest ...any) error
}

func scanMediaRow(row mediaScanner) (*MediaObject, mediaVisibilityContext, error) {
	media := &MediaObject{}
	visibility := mediaVisibilityContext{}
	var mediaMetadata []byte
	var channelID uuid.NullUUID
	var channelTenantID uuid.NullUUID
	var channelDeviceID uuid.NullUUID
	var componentID uuid.NullUUID
	var channelMetadata []byte
	var channelCreatedAt sql.NullTime
	var channelUpdatedAt sql.NullTime
	var channel MediaChannel

	err := row.Scan(
		&media.ID,
		&media.TenantID,
		&media.AssetID,
		&media.DeviceID,
		&media.DriverID,
		&media.EventID,
		&media.AlertID,
		&media.ChannelID,
		&media.MediaType,
		&media.StorageURI,
		&media.StartedAt,
		&media.EndedAt,
		&media.DurationSeconds,
		&mediaMetadata,
		&media.CreatedAt,
		&channelID,
		&channelTenantID,
		&channelDeviceID,
		&componentID,
		&channel.ComponentName,
		&channel.ComponentType,
		&channel.ChannelNo,
		&channel.Name,
		&channel.ChannelType,
		&channel.Status,
		&channelMetadata,
		&channelCreatedAt,
		&channelUpdatedAt,
		&visibility.AssetOrgID,
		&visibility.DeviceBoundAssetOrgID,
		&visibility.AlertAssetID,
		&visibility.AlertAssetOrgID,
		&visibility.AlertDeviceID,
		&visibility.AlertDeviceBoundOrgID,
	)
	if err != nil {
		return nil, mediaVisibilityContext{}, err
	}
	if err := json.Unmarshal(mediaMetadata, &media.Metadata); err != nil {
		return nil, mediaVisibilityContext{}, fmt.Errorf("decode media metadata: %w", err)
	}
	media.Preview = buildMediaPreviewDescriptor(media.MediaType, media.Metadata)

	if channelID.Valid {
		channel.ID = channelID.UUID
		channel.TenantID = channelTenantID.UUID
		channel.DeviceID = channelDeviceID.UUID
		if componentID.Valid {
			value := componentID.UUID
			channel.ComponentID = &value
		}
		if len(channelMetadata) > 0 {
			if err := json.Unmarshal(channelMetadata, &channel.Metadata); err != nil {
				return nil, mediaVisibilityContext{}, fmt.Errorf("decode media channel metadata: %w", err)
			}
		} else {
			channel.Metadata = map[string]any{}
		}
		if channelCreatedAt.Valid {
			channel.CreatedAt = channelCreatedAt.Time
		}
		if channelUpdatedAt.Valid {
			channel.UpdatedAt = channelUpdatedAt.Time
		}
		media.Channel = &channel
	}
	return media, visibility, nil
}

func scanMediaChannelRow(row mediaScanner) (*MediaChannel, error) {
	channel := &MediaChannel{}
	var metadata []byte
	err := row.Scan(
		&channel.ID,
		&channel.TenantID,
		&channel.DeviceID,
		&channel.ComponentID,
		&channel.ComponentName,
		&channel.ComponentType,
		&channel.ChannelNo,
		&channel.Name,
		&channel.ChannelType,
		&channel.Status,
		&metadata,
		&channel.CreatedAt,
		&channel.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(metadata, &channel.Metadata); err != nil {
		return nil, fmt.Errorf("decode media channel metadata: %w", err)
	}
	return channel, nil
}

func buildMediaPreviewDescriptor(mediaType string, metadata map[string]any) MediaPreviewDescriptor {
	ref, _ := metadata["preview_uri"].(string)
	if ref == "" {
		return MediaPreviewDescriptor{Status: MediaPreviewUnavailable, Kind: MediaPreviewKindNone}
	}
	kind := MediaPreviewKindImage
	if value, ok := metadata["preview_kind"].(string); ok {
		switch MediaPreviewKind(value) {
		case MediaPreviewKindImage, MediaPreviewKindVideo, MediaPreviewKindAudio:
			kind = MediaPreviewKind(value)
		default:
			return MediaPreviewDescriptor{Status: MediaPreviewUnsupported, Kind: MediaPreviewKindNone}
		}
	} else if strings.HasPrefix(mediaType, "audio") {
		kind = MediaPreviewKindAudio
	}
	return MediaPreviewDescriptor{Status: MediaPreviewAvailable, Kind: kind, StorageRef: ref}
}

func mediaVisibleToScope(media *MediaObject, visibility mediaVisibilityContext, scope *AccountScope) bool {
	if media == nil || scope == nil {
		return false
	}
	if media.AssetID != nil && scope.CanSeeAsset(media.AssetID, visibility.AssetOrgID) {
		return true
	}
	deviceID := media.DeviceID
	if deviceID == nil && media.Channel != nil {
		deviceID = &media.Channel.DeviceID
	}
	if deviceID != nil && scope.CanSeeDevice(deviceID, visibility.DeviceBoundAssetOrgID) {
		return true
	}
	if visibility.AlertAssetID != nil && scope.CanSeeAsset(visibility.AlertAssetID, visibility.AlertAssetOrgID) {
		return true
	}
	return visibility.AlertDeviceID != nil && scope.CanSeeDevice(visibility.AlertDeviceID, visibility.AlertDeviceBoundOrgID)
}

func (r *pgMediaRepository) alertVisibleToMediaScope(ctx context.Context, alertID uuid.UUID, scope *AccountScope) (bool, error) {
	if scope.HasTenantScope {
		var exists bool
		err := r.db.QueryRowContext(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM alerts WHERE id = $1 AND tenant_id = $2
			)`, alertID, scope.TenantID).Scan(&exists)
		if err != nil {
			return false, fmt.Errorf("check tenant alert visibility: %w", err)
		}
		return exists, nil
	}

	var assetID *uuid.UUID
	var assetOrgID *uuid.UUID
	var deviceID *uuid.UUID
	var deviceBoundOrgID *uuid.UUID
	err := r.db.QueryRowContext(ctx, `
		SELECT
			alert.asset_id,
			asset.org_id,
			alert.device_id,
			(
				SELECT bound_asset.org_id
				FROM asset_device_bindings binding
				JOIN assets bound_asset
				  ON bound_asset.id = binding.asset_id
				 AND bound_asset.tenant_id = binding.tenant_id
				WHERE binding.tenant_id = alert.tenant_id
				  AND binding.device_id = alert.device_id
				  AND binding.status = 'active'
				  AND binding.effective_from <= NOW()
				  AND (binding.effective_to IS NULL OR binding.effective_to > NOW())
				ORDER BY binding.effective_from DESC
				LIMIT 1
			)
		FROM alerts alert
		LEFT JOIN assets asset
		  ON asset.id = alert.asset_id
		 AND asset.tenant_id = alert.tenant_id
		WHERE alert.id = $1 AND alert.tenant_id = $2`, alertID, scope.TenantID).Scan(
		&assetID, &assetOrgID, &deviceID, &deviceBoundOrgID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("load alert media scope: %w", err)
	}
	return scope.CanSeeAsset(assetID, assetOrgID) || scope.CanSeeDevice(deviceID, deviceBoundOrgID), nil
}
