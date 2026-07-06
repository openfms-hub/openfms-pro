package repository

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestAlertRepositoryAcknowledgeCreatesAlertEvent(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	eventID := uuid.New()
	alertID := uuid.New()
	accountID := uuid.New()
	slug := "alert-ack-test-" + tenantID.String()

	seedTargetDevice(t, db, tenantID, deviceID, slug, "Alert Device", "demo-jtt808-tracker", "jtt808")
	_, err := db.ExecContext(ctx, `
		INSERT INTO accounts (id, tenant_id, username, password_hash, display_name, status)
		VALUES ($1, $2, $3, 'hash', 'Acknowledger', 'active')`,
		accountID, tenantID, "ack-"+tenantID.String(),
	)
	if err != nil {
		t.Fatalf("seed account: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO events (id, tenant_id, device_id, event_type, severity, ts, source, payload)
		VALUES ($1, $2, $3, 'overspeed', 'warning', $4, 'telemetry', '{}'::jsonb)`,
		eventID, tenantID, deviceID, time.Now().UTC(),
	)
	if err != nil {
		t.Fatalf("seed event: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO alerts (
			id, tenant_id, device_id, event_id, type, severity, status, fingerprint,
			title, description, triggered_at, last_seen_at
		)
		VALUES ($1, $2, $3, $4, 'overspeed', 'warning', 'active', $5, 'Overspeed', 'Speed alert', $6, $6)`,
		alertID, tenantID, deviceID, eventID, "fp-"+alertID.String(), time.Now().UTC(),
	)
	if err != nil {
		t.Fatalf("seed alert: %v", err)
	}

	repo := NewAlertRepository(db)
	if err := repo.Acknowledge(ctx, alertID, accountID); err != nil {
		t.Fatalf("Acknowledge returned error: %v", err)
	}

	var status string
	var acknowledgedBy uuid.UUID
	var acknowledgedAt time.Time
	err = db.QueryRowContext(ctx, `
		SELECT status, acknowledged_by, acknowledged_at
		FROM alerts
		WHERE id = $1`,
		alertID,
	).Scan(&status, &acknowledgedBy, &acknowledgedAt)
	if err != nil {
		t.Fatalf("query alert: %v", err)
	}
	if status != "acknowledged" || acknowledgedBy != accountID || acknowledgedAt.IsZero() {
		t.Fatalf("unexpected acknowledged alert status=%s by=%s at=%s", status, acknowledgedBy, acknowledgedAt)
	}

	var eventCount int
	err = db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM alert_events
		WHERE tenant_id = $1 AND alert_id = $2 AND event_type = 'acknowledged'`,
		tenantID, alertID,
	).Scan(&eventCount)
	if err != nil {
		t.Fatalf("query alert events: %v", err)
	}
	if eventCount != 1 {
		t.Fatalf("expected 1 acknowledged alert event, got %d", eventCount)
	}
}
