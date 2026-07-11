package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestUnknownDeviceRepositoryUpsertIncrementsSeenCount(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	slug := "unknown-device-test-" + tenantID.String()
	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Unknown Device Tenant', 'active')`,
		tenantID, slug,
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}

	repo := NewUnknownDeviceRepository(db)
	firstSeen := time.Now().UTC().Add(-time.Minute)
	secondSeen := firstSeen.Add(time.Minute)
	first, err := repo.UpsertSeen(ctx, UnknownDeviceSeen{
		TenantHint:      &tenantID,
		Protocol:        "jtt808",
		IdentityType:    "terminal_id",
		RawValue:        " 013812345678 ",
		NormalizedValue: "013812345678",
		ReceivedAt:      firstSeen,
		GatewayID:       "gw-shanghai-01",
		SamplePayload: map[string]any{
			"lat": 31.2304,
			"lng": 121.4737,
		},
	})
	if err != nil {
		t.Fatalf("first UpsertSeen returned error: %v", err)
	}
	second, err := repo.UpsertSeen(ctx, UnknownDeviceSeen{
		TenantHint:      &tenantID,
		Protocol:        "jtt808",
		IdentityType:    "terminal_id",
		RawValue:        "013812345678",
		NormalizedValue: "013812345678",
		ReceivedAt:      secondSeen,
		GatewayID:       "gw-shanghai-01",
		SamplePayload: map[string]any{
			"lat": 31.2400,
			"lng": 121.4800,
		},
	})
	if err != nil {
		t.Fatalf("second UpsertSeen returned error: %v", err)
	}

	if first.ID != second.ID {
		t.Fatalf("expected same unknown device row, got %s and %s", first.ID, second.ID)
	}
	if second.SeenCount != 2 {
		t.Fatalf("expected seen_count 2, got %d", second.SeenCount)
	}
	if second.Status != "new" {
		t.Fatalf("expected status new, got %q", second.Status)
	}
	if second.LastSeenAt.Before(second.FirstSeenAt) {
		t.Fatalf("expected last seen after first seen, got first=%s last=%s", second.FirstSeenAt, second.LastSeenAt)
	}

	var observationCount int
	err = db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM unknown_device_observations
		WHERE unknown_device_id = $1`,
		first.ID,
	).Scan(&observationCount)
	if err != nil {
		t.Fatalf("query observations: %v", err)
	}
	if observationCount != 2 {
		t.Fatalf("expected 2 observations, got %d", observationCount)
	}
}

func TestUnknownDeviceRepositoryListWorkspacePaginatesAndFilters(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	slug := "unknown-workspace-test-" + tenantID.String()
	mustExec(t, db, `INSERT INTO tenants (id, slug, name, status) VALUES ($1, $2, 'Unknown Workspace Tenant', 'active')`, tenantID, slug)
	mustExec(t, db, `
		INSERT INTO unknown_devices (id, tenant_hint, protocol, identity_type, raw_value, normalized_value, first_seen_at, last_seen_at, seen_count, status)
		VALUES
			($1, $3, 'jtt808', 'terminal_id', '013800000001', '013800000001', NOW() - INTERVAL '10 minutes', NOW() - INTERVAL '5 minutes', 2, 'new'),
			($2, $3, 'teltonika_fmb', 'imei', '861234567890001', '861234567890001', NOW() - INTERVAL '20 minutes', NOW() - INTERVAL '1 minute', 4, 'blocked')`,
		uuid.New(), uuid.New(), tenantID)

	repo := NewUnknownDeviceRepository(db)
	result, err := repo.ListUnknownDevicesWorkspace(ctx, tenantID, UnknownDeviceListFilter{
		Keyword: "0138",
		Page:    PageRequest{Page: 1, PageSize: 1},
	})
	if err != nil {
		t.Fatalf("ListUnknownDevicesWorkspace returned error: %v", err)
	}
	if result.Pagination.Page != 1 || result.Pagination.PageSize != 1 || result.Pagination.Total != 1 {
		t.Fatalf("unexpected pagination: %#v", result.Pagination)
	}
	if len(result.Items) != 1 {
		t.Fatalf("expected one paged unknown device, got %d", len(result.Items))
	}

	filtered, err := repo.ListUnknownDevicesWorkspace(ctx, tenantID, UnknownDeviceListFilter{
		Status: "blocked",
		Page:   PageRequest{Page: 1, PageSize: 20},
	})
	if err != nil {
		t.Fatalf("ListUnknownDevicesWorkspace filtered returned error: %v", err)
	}
	if filtered.Pagination.Total != 1 || len(filtered.Items) != 1 || filtered.Items[0].Status != "blocked" {
		t.Fatalf("unexpected filtered result pagination=%#v items=%#v", filtered.Pagination, filtered.Items)
	}
}

func TestUnknownDeviceRepositoryClaimNewDevice(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	tenantID := uuid.New()
	accountID := uuid.New()
	unknownID := uuid.New()

	mustExec(t, db, `INSERT INTO tenants (id, slug, name, status) VALUES ($1, $2, 'Claim Tenant', 'active')`, tenantID, "claim-new-"+tenantID.String())
	mustExec(t, db, `INSERT INTO accounts (id, tenant_id, username, password_hash, display_name, status) VALUES ($1, $2, 'claim-admin', 'hash', 'Claim Admin', 'active')`, accountID, tenantID)
	mustExec(t, db, `
		INSERT INTO unknown_devices (id, tenant_hint, protocol, identity_type, raw_value, normalized_value, first_seen_at, last_seen_at, seen_count, status)
		VALUES ($1, $2, 'jtt808', 'terminal_id', '013800009999', '013800009999', NOW(), NOW(), 3, 'new')`, unknownID, tenantID)

	repo := NewUnknownDeviceRepository(db)
	result, err := repo.ClaimNewDevice(ctx, UnknownDeviceClaimNewDevice{
		UnknownDeviceID: unknownID,
		TenantID:        tenantID,
		ActorID:         accountID,
		DeviceName:      "Claimed MDVR",
		IdentityStatus:  "verified",
	})
	if err != nil {
		t.Fatalf("ClaimNewDevice() error = %v", err)
	}
	if result.DeviceID == uuid.Nil || result.IdentityID == uuid.Nil {
		t.Fatalf("expected claimed device and identity ids, got %+v", result)
	}

	var status string
	var claimedDeviceID uuid.UUID
	var claimedIdentityID uuid.UUID
	err = db.QueryRowContext(ctx, `
		SELECT status, claimed_device_id, claimed_identity_id
		FROM unknown_devices
		WHERE id = $1`, unknownID).Scan(&status, &claimedDeviceID, &claimedIdentityID)
	if err != nil {
		t.Fatalf("query claimed unknown: %v", err)
	}
	if status != "claimed" || claimedDeviceID != result.DeviceID || claimedIdentityID != result.IdentityID {
		t.Fatalf("unexpected claim state status=%s device=%s identity=%s result=%+v", status, claimedDeviceID, claimedIdentityID, result)
	}
}

func TestUnknownDeviceRepositoryGetDetailIncludesRecentObservations(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	tenantID := uuid.New()
	unknownID := uuid.New()

	mustExec(t, db, `INSERT INTO tenants (id, slug, name, status) VALUES ($1, $2, 'Unknown Detail Tenant', 'active')`, tenantID, "unknown-detail-"+tenantID.String())
	mustExec(t, db, `
		INSERT INTO unknown_devices (id, tenant_hint, protocol, identity_type, raw_value, normalized_value, first_seen_at, last_seen_at, seen_count, status)
		VALUES ($1, $2, 'jtt808', 'terminal_id', '013800007777', '013800007777', NOW() - INTERVAL '2 minutes', NOW(), 2, 'new')`, unknownID, tenantID)
	mustExec(t, db, `
		INSERT INTO unknown_device_observations (unknown_device_id, received_at, remote_addr, gateway_id, sample_payload)
		VALUES ($1, NOW() - INTERVAL '1 minute', '10.0.0.77'::inet, 'gateway-a', '{"speed":12.5}'::jsonb)`, unknownID)
	mustExec(t, db, `
		INSERT INTO unknown_device_observations (unknown_device_id, received_at, remote_addr, gateway_id, sample_payload)
		VALUES ($1, NOW(), '10.0.0.78'::inet, 'gateway-b', '{"speed":18.5}'::jsonb)`, unknownID)

	repo := NewUnknownDeviceRepository(db)
	detail, err := repo.GetDetail(ctx, unknownID, 10)
	if err != nil {
		t.Fatalf("GetDetail() error = %v", err)
	}
	if detail.UnknownDevice.ID != unknownID {
		t.Fatalf("expected unknown device %s, got %s", unknownID, detail.UnknownDevice.ID)
	}
	if len(detail.Observations) != 2 {
		t.Fatalf("expected 2 observations, got %d", len(detail.Observations))
	}
	if detail.Observations[0].GatewayID != "gateway-b" {
		t.Fatalf("expected newest observation first, got %+v", detail.Observations[0])
	}
	if speed, ok := detail.Observations[0].SamplePayload["speed"].(float64); !ok || speed != 18.5 {
		t.Fatalf("expected observation sample payload speed 18.5, got %#v", detail.Observations[0].SamplePayload)
	}
}

func TestUnknownDeviceRepositoryClaimExistingDevice(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	tenantID := uuid.New()
	accountID := uuid.New()
	unknownID := uuid.New()
	existingDeviceID := uuid.New()

	mustExec(t, db, `INSERT INTO tenants (id, slug, name, status) VALUES ($1, $2, 'Claim Existing Tenant', 'active')`, tenantID, "claim-existing-"+tenantID.String())
	mustExec(t, db, `INSERT INTO accounts (id, tenant_id, username, password_hash, display_name, status) VALUES ($1, $2, 'claim-existing-admin', 'hash', 'Claim Existing Admin', 'active')`, accountID, tenantID)
	mustExec(t, db, `
		INSERT INTO devices (id, tenant_id, name, protocol_hint, status, lifecycle_status)
		VALUES ($1, $2, 'Existing MDVR', 'jtt808', 'active', 'installed')`, existingDeviceID, tenantID)
	mustExec(t, db, `
		INSERT INTO unknown_devices (id, tenant_hint, protocol, identity_type, raw_value, normalized_value, first_seen_at, last_seen_at, seen_count, status)
		VALUES ($1, $2, 'jtt808', 'terminal_id', '013800008888', '013800008888', NOW(), NOW(), 2, 'new')`, unknownID, tenantID)

	repo := NewUnknownDeviceRepository(db)
	result, err := repo.ClaimExistingDevice(ctx, UnknownDeviceClaimExistingDevice{
		UnknownDeviceID: unknownID,
		TenantID:        tenantID,
		ActorID:         accountID,
		DeviceID:        existingDeviceID,
		IdentityStatus:  "verified",
	})
	if err != nil {
		t.Fatalf("ClaimExistingDevice() error = %v", err)
	}
	if result.DeviceID != existingDeviceID {
		t.Fatalf("expected existing device %s, got %s", existingDeviceID, result.DeviceID)
	}

	var identityStatus string
	err = db.QueryRowContext(ctx, `
		SELECT status
		FROM device_identities
		WHERE id = $1
		  AND tenant_id = $2
		  AND device_id = $3
		  AND protocol = 'jtt808'
		  AND identity_type = 'terminal_id'
		  AND normalized_value = '013800008888'`,
		result.IdentityID, tenantID, existingDeviceID,
	).Scan(&identityStatus)
	if err != nil {
		t.Fatalf("query claimed identity: %v", err)
	}
	if identityStatus != "verified" {
		t.Fatalf("expected identity status verified, got %s", identityStatus)
	}
}

func TestUnknownDeviceRepositoryClaimNewDeviceRejectsCrossTenantAssetBinding(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	tenantID := uuid.New()
	otherTenantID := uuid.New()
	accountID := uuid.New()
	unknownID := uuid.New()
	otherAssetID := uuid.New()

	mustExec(t, db, `INSERT INTO tenants (id, slug, name, status) VALUES ($1, $2, 'Claim Asset Tenant', 'active')`, tenantID, "claim-asset-"+tenantID.String())
	mustExec(t, db, `INSERT INTO tenants (id, slug, name, status) VALUES ($1, $2, 'Other Claim Asset Tenant', 'active')`, otherTenantID, "claim-asset-other-"+otherTenantID.String())
	mustExec(t, db, `INSERT INTO accounts (id, tenant_id, username, password_hash, display_name, status) VALUES ($1, $2, 'claim-asset-admin', 'hash', 'Claim Asset Admin', 'active')`, accountID, tenantID)
	mustExec(t, db, `
		INSERT INTO assets (id, tenant_id, asset_type_id, name, code, status, lifecycle_status)
		SELECT $1, $2, id, 'Other Tenant Vehicle', 'other-tenant-vehicle', 'active', 'operating'
		FROM asset_types
		WHERE code = 'vehicle'`,
		otherAssetID, otherTenantID,
	)
	mustExec(t, db, `
		INSERT INTO unknown_devices (id, tenant_hint, protocol, identity_type, raw_value, normalized_value, first_seen_at, last_seen_at, seen_count, status)
		VALUES ($1, $2, 'jtt808', 'terminal_id', '013800006666', '013800006666', NOW(), NOW(), 1, 'new')`, unknownID, tenantID)

	repo := NewUnknownDeviceRepository(db)
	_, err := repo.ClaimNewDevice(ctx, UnknownDeviceClaimNewDevice{
		UnknownDeviceID: unknownID,
		TenantID:        tenantID,
		ActorID:         accountID,
		DeviceName:      "Cross Tenant Claim",
		IdentityStatus:  "verified",
		AssetID:         &otherAssetID,
	})
	if err == nil {
		t.Fatal("expected cross-tenant asset binding to be rejected")
	}

	var status string
	err = db.QueryRowContext(ctx, `SELECT status FROM unknown_devices WHERE id = $1`, unknownID).Scan(&status)
	if err != nil {
		t.Fatalf("query unknown status: %v", err)
	}
	if status != "new" {
		t.Fatalf("expected failed claim to leave unknown status new, got %s", status)
	}
}

func mustExec(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.ExecContext(context.Background(), query, args...); err != nil {
		t.Fatalf("exec test SQL: %v", err)
	}
}
