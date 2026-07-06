package repository

import (
	"context"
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
