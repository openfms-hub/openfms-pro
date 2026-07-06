package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestDeviceRepositoryResolveIdentity(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	identityID := uuid.New()
	slug := "device-identity-test-" + tenantID.String()

	seedTargetDevice(t, db, tenantID, deviceID, slug, "Identity Device", "demo-jtt808-tracker", "jtt808")
	_, err := db.ExecContext(ctx, `
		INSERT INTO device_identities (id, tenant_id, device_id, protocol, identity_type, raw_value, normalized_value, status)
		VALUES ($1, $2, $3, 'jtt808', 'terminal_id', ' 013800001001 ', '013800001001', 'verified')`,
		identityID, tenantID, deviceID,
	)
	if err != nil {
		t.Fatalf("seed identity: %v", err)
	}

	repo := NewDeviceRepository(db)
	resolved, err := repo.ResolveIdentity(ctx, tenantID, "jtt808", "terminal_id", "013800001001")
	if err != nil {
		t.Fatalf("ResolveIdentity returned error: %v", err)
	}
	if resolved.Device.ID != deviceID {
		t.Fatalf("expected device id %s, got %s", deviceID, resolved.Device.ID)
	}
	if resolved.Identity.ID != identityID {
		t.Fatalf("expected identity id %s, got %s", identityID, resolved.Identity.ID)
	}
}

func TestDeviceRepositoryListIdentities(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	identityID := uuid.New()
	slug := "device-identities-test-" + tenantID.String()

	seedTargetDevice(t, db, tenantID, deviceID, slug, "Identity List Device", "demo-jtt808-tracker", "jtt808")
	_, err := db.ExecContext(ctx, `
		INSERT INTO device_identities (id, tenant_id, device_id, protocol, identity_type, raw_value, normalized_value, status)
		VALUES ($1, $2, $3, 'jtt808', 'imei', '867725001122334', '867725001122334', 'verified')`,
		identityID, tenantID, deviceID,
	)
	if err != nil {
		t.Fatalf("seed identity: %v", err)
	}

	repo := NewDeviceRepository(db)
	identities, err := repo.ListIdentities(ctx, tenantID, deviceID)
	if err != nil {
		t.Fatalf("ListIdentities returned error: %v", err)
	}
	if len(identities) != 1 {
		t.Fatalf("expected 1 identity, got %d", len(identities))
	}
	if identities[0].ID != identityID || identities[0].IdentityType != "imei" {
		t.Fatalf("unexpected identity: %#v", identities[0])
	}
}

func TestDeviceRepositoryListComponents(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	componentID := uuid.New()
	slug := "device-component-test-" + tenantID.String()

	seedTargetDevice(t, db, tenantID, deviceID, slug, "MDVR Device", "demo-mdvr", "jtt808")
	_, err := db.ExecContext(ctx, `
		INSERT INTO device_components (id, tenant_id, device_id, component_type, channel_no, name, semantic_type, bus_type, direction, status)
		VALUES ($1, $2, $3, 'media_channel', 'CH1', '前向摄像头', 'front_camera', 'internal', 'input', 'active')`,
		componentID, tenantID, deviceID,
	)
	if err != nil {
		t.Fatalf("seed component: %v", err)
	}

	repo := NewDeviceRepository(db)
	components, err := repo.ListComponents(ctx, tenantID, deviceID)
	if err != nil {
		t.Fatalf("ListComponents returned error: %v", err)
	}
	if len(components) != 1 {
		t.Fatalf("expected 1 component, got %d", len(components))
	}
	if components[0].ID != componentID {
		t.Fatalf("expected component id %s, got %s", componentID, components[0].ID)
	}
	if components[0].ChannelNo != "CH1" || components[0].SemanticType != "front_camera" {
		t.Fatalf("unexpected component: %#v", components[0])
	}
}

func TestDeviceRepositoryGetBoundAsset(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	assetID := uuid.New()
	slug := "device-bound-asset-test-" + tenantID.String()

	seedTargetDevice(t, db, tenantID, deviceID, slug, "Bound Asset Device", "demo-jtt808-tracker", "jtt808")
	_, err := db.ExecContext(ctx, `
		INSERT INTO assets (id, tenant_id, asset_type_id, name, code, status, lifecycle_status)
		SELECT $1, $2, id, '沪A1002', 'vehicle-bound-asset', 'active', 'operating'
		FROM asset_types
		WHERE code = 'vehicle'`,
		assetID, tenantID,
	)
	if err != nil {
		t.Fatalf("seed asset: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO asset_device_bindings (tenant_id, asset_id, device_id, binding_role, status, effective_from)
		VALUES ($1, $2, $3, 'primary_tracker', 'active', NOW() - INTERVAL '1 minute')`,
		tenantID, assetID, deviceID,
	)
	if err != nil {
		t.Fatalf("seed binding: %v", err)
	}

	repo := NewDeviceRepository(db)
	asset, err := repo.GetBoundAsset(ctx, tenantID, deviceID, time.Now())
	if err != nil {
		t.Fatalf("GetBoundAsset returned error: %v", err)
	}
	if asset.ID != assetID || asset.AssetType != "vehicle" || asset.Name != "沪A1002" {
		t.Fatalf("unexpected asset: %#v", asset)
	}
}

func seedTargetDevice(t *testing.T, db execer, tenantID uuid.UUID, deviceID uuid.UUID, slug string, name string, modelCode string, protocol string) {
	t.Helper()
	ctx := context.Background()

	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Device Test Tenant', 'active')`,
		tenantID, slug,
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO devices (id, tenant_id, model_id, vendor_id, name, serial_no, protocol_hint, status, lifecycle_status)
		SELECT $1, $2, model.id, model.vendor_id, $3, $4, $5, 'active', 'installed'
		FROM device_models model
		WHERE model.model_code = $6`,
		deviceID, tenantID, name, "SN-"+deviceID.String(), protocol, modelCode,
	)
	if err != nil {
		t.Fatalf("seed device: %v", err)
	}
}

type execer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}
