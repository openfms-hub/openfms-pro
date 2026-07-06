package repository

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestAssetDeviceBindingRepositoryGetActiveByDevice(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	assetID := uuid.New()
	bindingID := uuid.New()
	slug := "binding-test-" + tenantID.String()

	seedTargetDevice(t, db, tenantID, deviceID, slug, "Binding Device", "demo-jtt808-tracker", "jtt808")
	_, err := db.ExecContext(ctx, `
		INSERT INTO assets (id, tenant_id, asset_type_id, name, code, status, lifecycle_status)
		SELECT $1, $2, id, '绑定车辆', 'binding-vehicle', 'active', 'operating'
		FROM asset_types
		WHERE code = 'vehicle'`,
		assetID, tenantID,
	)
	if err != nil {
		t.Fatalf("seed asset: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO asset_device_bindings (id, tenant_id, asset_id, device_id, binding_role, status, effective_from)
		VALUES ($1, $2, $3, $4, 'primary_tracker', 'active', NOW() - INTERVAL '1 hour')`,
		bindingID, tenantID, assetID, deviceID,
	)
	if err != nil {
		t.Fatalf("seed binding: %v", err)
	}

	repo := NewAssetDeviceBindingRepository(db)
	binding, err := repo.GetActiveByDevice(ctx, tenantID, deviceID, time.Now())
	if err != nil {
		t.Fatalf("GetActiveByDevice returned error: %v", err)
	}
	if binding.ID != bindingID {
		t.Fatalf("expected binding id %s, got %s", bindingID, binding.ID)
	}
	if binding.AssetID != assetID {
		t.Fatalf("expected asset id %s, got %s", assetID, binding.AssetID)
	}
}
