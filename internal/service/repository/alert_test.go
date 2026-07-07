package repository

import (
	"context"
	"encoding/json"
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

func TestAlertRepositoryRulesCRUD(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	otherTenantID := uuid.New()
	slug := "alert-rule-test-" + tenantID.String()
	otherSlug := "alert-rule-other-" + otherTenantID.String()
	seedTenant(t, db, tenantID, slug)
	seedTenant(t, db, otherTenantID, otherSlug)

	repo := NewAlertRepository(db)
	created, err := repo.CreateRule(ctx, tenantID.String(), AlertRuleInput{
		Name:      "Night Overspeed",
		Type:      "overspeed",
		Severity:  "warning",
		Condition: json.RawMessage(`{"speed_kph_gt":90}`),
	})
	if err != nil {
		t.Fatalf("CreateRule returned error: %v", err)
	}
	if created.ID == uuid.Nil || created.TenantUUID != tenantID {
		t.Fatalf("unexpected created rule ids: %#v", created)
	}
	if created.Enabled {
		t.Fatalf("expected rule to be disabled by default")
	}

	_, err = repo.CreateRule(ctx, otherTenantID.String(), AlertRuleInput{
		Name:      "Other Tenant Rule",
		Type:      "offline",
		Severity:  "critical",
		Enabled:   boolPtr(true),
		Condition: json.RawMessage(`{"offline_minutes_gt":15}`),
	})
	if err != nil {
		t.Fatalf("CreateRule other tenant returned error: %v", err)
	}

	rules, err := repo.ListRules(ctx, tenantID.String())
	if err != nil {
		t.Fatalf("ListRules returned error: %v", err)
	}
	if len(rules) != 1 {
		t.Fatalf("expected 1 tenant rule, got %d", len(rules))
	}
	if rules[0].Name != "Night Overspeed" || string(rules[0].Condition) != `{"speed_kph_gt": 90}` {
		t.Fatalf("unexpected listed rule: %#v condition=%s", rules[0], rules[0].Condition)
	}

	enabled := true
	updated, err := repo.UpdateRule(ctx, tenantID.String(), created.ID.String(), AlertRuleInput{
		Name:      "Updated Overspeed",
		Type:      "overspeed",
		Severity:  "critical",
		Enabled:   &enabled,
		Condition: json.RawMessage(`{"speed_kph_gt":110}`),
	})
	if err != nil {
		t.Fatalf("UpdateRule returned error: %v", err)
	}
	if updated.Name != "Updated Overspeed" || updated.Severity != "critical" || !updated.Enabled {
		t.Fatalf("unexpected updated rule: %#v", updated)
	}
	if string(updated.Condition) != `{"speed_kph_gt": 110}` {
		t.Fatalf("unexpected updated condition: %s", updated.Condition)
	}
}

func boolPtr(value bool) *bool {
	return &value
}
