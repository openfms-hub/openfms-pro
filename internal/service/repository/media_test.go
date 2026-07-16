package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMediaRepositoryGetByIDScoped(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	fixture := seedMediaRepositoryFixture(t, db)
	repo := NewMediaRepository(db)

	t.Run("tenant scope", func(t *testing.T) {
		media, err := repo.GetByIDScoped(ctx, fixture.mediaID, &AccountScope{
			TenantID:       fixture.tenantID,
			HasTenantScope: true,
		})
		if err != nil {
			t.Fatalf("GetByIDScoped tenant scope returned error: %v", err)
		}
		assertSeededMedia(t, media, fixture)
	})

	t.Run("organization scope through asset", func(t *testing.T) {
		media, err := repo.GetByIDScoped(ctx, fixture.mediaID, &AccountScope{
			TenantID:        fixture.tenantID,
			OrganizationIDs: []uuid.UUID{fixture.orgID},
		})
		if err != nil {
			t.Fatalf("GetByIDScoped organization scope returned error: %v", err)
		}
		assertSeededMedia(t, media, fixture)
	})

	t.Run("explicit device scope", func(t *testing.T) {
		media, err := repo.GetByIDScoped(ctx, fixture.mediaID, &AccountScope{
			TenantID:  fixture.tenantID,
			DeviceIDs: []uuid.UUID{fixture.deviceID},
		})
		if err != nil {
			t.Fatalf("GetByIDScoped device scope returned error: %v", err)
		}
		assertSeededMedia(t, media, fixture)
	})

	t.Run("no business scope", func(t *testing.T) {
		_, err := repo.GetByIDScoped(ctx, fixture.mediaID, &AccountScope{TenantID: fixture.tenantID})
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected ErrNotFound without business scope, got %v", err)
		}
	})

	t.Run("sibling organization", func(t *testing.T) {
		_, err := repo.GetByIDScoped(ctx, fixture.mediaID, &AccountScope{
			TenantID:        fixture.tenantID,
			OrganizationIDs: []uuid.UUID{fixture.siblingOrgID},
		})
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected ErrNotFound for sibling organization, got %v", err)
		}
	})

	t.Run("cross tenant", func(t *testing.T) {
		_, err := repo.GetByIDScoped(ctx, fixture.mediaID, &AccountScope{
			TenantID:       uuid.New(),
			HasTenantScope: true,
		})
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("expected ErrNotFound across tenants, got %v", err)
		}
	})
}

func TestMediaRepositoryGetByIDScopedThroughAlert(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	fixture := seedMediaRepositoryFixture(t, db)
	mediaID := uuid.New()

	_, err := db.ExecContext(ctx, `
		INSERT INTO media_objects (
			id, tenant_id, alert_id, media_type, storage_uri,
			started_at, ended_at, duration_seconds, metadata, created_at
		)
		VALUES ($1, $2, $3, 'snapshot', 's3://private/alert-only.jpg',
			NOW() - INTERVAL '10 seconds', NOW(), 10,
			'{"resolution":"1280x720"}'::jsonb, NOW())`,
		mediaID, fixture.tenantID, fixture.alertID,
	)
	if err != nil {
		t.Fatalf("seed alert-only media: %v", err)
	}

	repo := NewMediaRepository(db)
	media, err := repo.GetByIDScoped(ctx, mediaID, &AccountScope{
		TenantID:        fixture.tenantID,
		OrganizationIDs: []uuid.UUID{fixture.orgID},
	})
	if err != nil {
		t.Fatalf("GetByIDScoped alert inherited scope returned error: %v", err)
	}
	if media.ID != mediaID || media.AlertID == nil || *media.AlertID != fixture.alertID {
		t.Fatalf("unexpected alert-only media: %#v", media)
	}
	if media.AssetID != nil || media.DeviceID != nil || media.Channel != nil {
		t.Fatalf("expected alert-only media without direct source relationships, got %#v", media)
	}

	_, err = repo.GetByIDScoped(ctx, mediaID, &AccountScope{
		TenantID:        fixture.tenantID,
		OrganizationIDs: []uuid.UUID{fixture.siblingOrgID},
	})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for invisible linked alert, got %v", err)
	}
}

func TestMediaRepositoryListByAlertScopedOrdersAndLimits(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	fixture := seedMediaRepositoryFixture(t, db)

	newestID := uuid.New()
	_, err := db.ExecContext(ctx, `
		INSERT INTO media_objects (
			id, tenant_id, asset_id, device_id, alert_id, channel_id,
			media_type, storage_uri, metadata, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6,
			'snapshot', 's3://private/newest.jpg', '{}'::jsonb, NOW() + INTERVAL '1 second')`,
		newestID, fixture.tenantID, fixture.assetID, fixture.deviceID, fixture.alertID, fixture.channelID,
	)
	if err != nil {
		t.Fatalf("seed newest media: %v", err)
	}

	repo := NewMediaRepository(db)
	items, err := repo.ListByAlertScoped(ctx, fixture.alertID, &AccountScope{
		TenantID:        fixture.tenantID,
		OrganizationIDs: []uuid.UUID{fixture.orgID},
	}, 1)
	if err != nil {
		t.Fatalf("ListByAlertScoped returned error: %v", err)
	}
	if len(items) != 1 || items[0].ID != newestID {
		t.Fatalf("expected newest media %s, got %#v", newestID, items)
	}

	_, err = repo.ListByAlertScoped(ctx, fixture.alertID, &AccountScope{
		TenantID:        fixture.tenantID,
		OrganizationIDs: []uuid.UUID{fixture.siblingOrgID},
	}, 5)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for invisible alert list, got %v", err)
	}
}

func TestMediaRepositoryListChannelsByDevice(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	fixture := seedMediaRepositoryFixture(t, db)
	repo := NewMediaRepository(db)

	channels, err := repo.ListChannelsByDevice(ctx, fixture.tenantID, fixture.deviceID)
	if err != nil {
		t.Fatalf("ListChannelsByDevice returned error: %v", err)
	}
	if len(channels) != 1 {
		t.Fatalf("expected one media channel, got %d", len(channels))
	}
	channel := channels[0]
	if channel.ID != fixture.channelID || channel.ChannelNo != "CH1" || channel.ChannelType != "front_camera" {
		t.Fatalf("unexpected channel: %#v", channel)
	}
	if channel.ComponentID == nil || *channel.ComponentID != fixture.componentID || channel.ComponentName != "Front Camera Component" {
		t.Fatalf("expected component context, got %#v", channel)
	}

	otherTenantChannels, err := repo.ListChannelsByDevice(ctx, uuid.New(), fixture.deviceID)
	if err != nil {
		t.Fatalf("ListChannelsByDevice cross tenant returned error: %v", err)
	}
	if len(otherTenantChannels) != 0 {
		t.Fatalf("expected no cross-tenant channels, got %#v", otherTenantChannels)
	}
}

func TestMediaRepositoryCreateChannel(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	fixture := seedMediaRepositoryFixture(t, db)
	repo := NewMediaRepository(db)

	channel := &MediaChannel{
		TenantID:    fixture.tenantID,
		DeviceID:    fixture.deviceID,
		ComponentID: &fixture.componentID,
		ChannelNo:   "CH9",
		Name:        "Rear Camera",
		ChannelType: "rear_camera",
		Status:      "active",
	}
	if err := repo.CreateChannel(ctx, channel); err != nil {
		t.Fatalf("CreateChannel returned error: %v", err)
	}
	channels, err := repo.ListChannelsByDevice(ctx, fixture.tenantID, fixture.deviceID)
	if err != nil {
		t.Fatalf("ListChannelsByDevice returned error: %v", err)
	}
	found := false
	for _, item := range channels {
		if item.ID == channel.ID && item.ChannelNo == "CH9" && item.ComponentName == "Front Camera Component" {
			found = true
		}
	}
	if !found {
		t.Fatalf("created channel not found in list: %#v", channels)
	}
}

type mediaRepositoryFixture struct {
	tenantID     uuid.UUID
	orgID        uuid.UUID
	siblingOrgID uuid.UUID
	assetID      uuid.UUID
	deviceID     uuid.UUID
	componentID  uuid.UUID
	channelID    uuid.UUID
	alertID      uuid.UUID
	mediaID      uuid.UUID
}

func seedMediaRepositoryFixture(t *testing.T, db *sql.DB) mediaRepositoryFixture {
	t.Helper()
	ctx := context.Background()
	fixture := mediaRepositoryFixture{
		tenantID:     uuid.New(),
		orgID:        uuid.New(),
		siblingOrgID: uuid.New(),
		assetID:      uuid.New(),
		deviceID:     uuid.New(),
		componentID:  uuid.New(),
		channelID:    uuid.New(),
		alertID:      uuid.New(),
		mediaID:      uuid.New(),
	}
	slug := "media-repository-" + fixture.tenantID.String()

	seedDeviceScopeTenant(t, db, fixture.tenantID, slug, fixture.orgID, fixture.siblingOrgID)
	seedDeviceScopeVehicleAsset(t, db, fixture.tenantID, fixture.assetID, &fixture.orgID, "media-repository-asset-"+fixture.assetID.String())
	seedDeviceScopeDevice(t, db, fixture.tenantID, fixture.deviceID, "Media Repository MDVR")
	seedDeviceScopeBinding(t, db, fixture.tenantID, fixture.assetID, fixture.deviceID)

	_, err := db.ExecContext(ctx, `
		INSERT INTO device_components (
			id, tenant_id, device_id, component_type, channel_no, name,
			semantic_type, bus_type, direction, status
		)
		VALUES ($1, $2, $3, 'media_channel', 'CH1', 'Front Camera Component',
			'front_camera', 'internal', 'input', 'active')`,
		fixture.componentID, fixture.tenantID, fixture.deviceID,
	)
	if err != nil {
		t.Fatalf("seed media component: %v", err)
	}

	_, err = db.ExecContext(ctx, `
		INSERT INTO media_channels (
			id, tenant_id, device_id, component_id, channel_no, name,
			channel_type, status, metadata
		)
		VALUES ($1, $2, $3, $4, 'CH1', 'Front Camera',
			'front_camera', 'active', '{"resolution":"1080p"}'::jsonb)`,
		fixture.channelID, fixture.tenantID, fixture.deviceID, fixture.componentID,
	)
	if err != nil {
		t.Fatalf("seed media channel: %v", err)
	}

	seedAlert(t, db, fixture.tenantID, fixture.alertID, &fixture.assetID, &fixture.deviceID, "Media Repository Alert")

	startedAt := time.Now().UTC().Add(-30 * time.Second).Truncate(time.Microsecond)
	endedAt := startedAt.Add(30 * time.Second)
	_, err = db.ExecContext(ctx, `
		INSERT INTO media_objects (
			id, tenant_id, asset_id, device_id, alert_id, channel_id,
			media_type, storage_uri, started_at, ended_at, duration_seconds,
			metadata, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6,
			'clip', 's3://private/media-repository.mp4', $7, $8, 30,
			'{"codec":"h264","resolution":"1080p","preview_uri":"demo://front-camera.jpg"}'::jsonb,
			NOW() - INTERVAL '1 second')`,
		fixture.mediaID, fixture.tenantID, fixture.assetID, fixture.deviceID,
		fixture.alertID, fixture.channelID, startedAt, endedAt,
	)
	if err != nil {
		t.Fatalf("seed media object: %v", err)
	}
	return fixture
}

func assertSeededMedia(t *testing.T, media *MediaObject, fixture mediaRepositoryFixture) {
	t.Helper()
	if media.ID != fixture.mediaID || media.TenantID != fixture.tenantID {
		t.Fatalf("unexpected media identity: %#v", media)
	}
	if media.AssetID == nil || *media.AssetID != fixture.assetID || media.DeviceID == nil || *media.DeviceID != fixture.deviceID {
		t.Fatalf("unexpected media source context: %#v", media)
	}
	if media.Channel == nil || media.Channel.ID != fixture.channelID || media.Channel.ChannelNo != "CH1" {
		t.Fatalf("unexpected media channel: %#v", media.Channel)
	}
	if media.MediaType != "clip" || media.DurationSeconds == nil || *media.DurationSeconds != 30 {
		t.Fatalf("unexpected media details: %#v", media)
	}
	if media.Preview.Status != MediaPreviewAvailable || media.Preview.Kind != MediaPreviewKindImage {
		t.Fatalf("unexpected preview descriptor: %#v", media.Preview)
	}
	if got := fmt.Sprint(media.Metadata["codec"]); got != "h264" {
		t.Fatalf("expected codec h264, got %q", got)
	}
}
