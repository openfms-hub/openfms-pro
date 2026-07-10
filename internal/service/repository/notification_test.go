package repository

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestNotificationRepositoryCreateListCountAndMarkRead(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	accountID := uuid.New()
	alertID := uuid.New()
	ruleID := uuid.New()
	deviceID := uuid.New()
	slug := "notification-repo-" + tenantID.String()
	seedTargetDevice(t, db, tenantID, deviceID, slug, "Notification Device", "demo-jtt808-tracker", "jtt808")
	_, err := db.ExecContext(ctx, `
		INSERT INTO accounts (id, tenant_id, username, password_hash, display_name, status)
		VALUES ($1, $2, $3, 'hash', 'Notify User', 'active')`,
		accountID, tenantID, "notify-"+tenantID.String(),
	)
	if err != nil {
		t.Fatalf("seed account: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO alert_rules (id, tenant_id, code, name, type, severity, enabled, condition, metadata)
		VALUES ($1, $2, 'notify_rule', 'Notify Rule', 'overspeed', 'warning', true, '{}'::jsonb, '{"notifications":{"web_sound":true}}'::jsonb)`,
		ruleID, tenantID,
	)
	if err != nil {
		t.Fatalf("seed alert rule: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO alerts (
			id, tenant_id, device_id, rule_id, type, severity, status, fingerprint,
			title, description, triggered_at, last_seen_at
		)
		VALUES ($1, $2, $3, $4, 'overspeed', 'warning', 'active', $5, 'Overspeed', 'Speed alert', $6, $6)`,
		alertID, tenantID, deviceID, ruleID, "fp-"+alertID.String(), time.Now().UTC(),
	)
	if err != nil {
		t.Fatalf("seed alert: %v", err)
	}

	repo := NewNotificationRepository(db)
	record := &NotificationRecord{
		TenantID:  tenantID,
		AccountID: &accountID,
		AlertID:   &alertID,
		RuleID:    &ruleID,
		Channel:   NotificationChannelWeb,
		Status:    NotificationStatusPending,
		Title:     "Overspeed",
		Body:      "Speed alert",
		Payload: map[string]any{
			"web_sound": true,
			"severity":  "warning",
		},
	}
	if err := repo.Create(ctx, record); err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if record.ID == uuid.Nil || record.CreatedAt.IsZero() {
		t.Fatalf("expected created notification ids, got %#v", record)
	}

	scope := &AccountScope{TenantID: tenantID, HasTenantScope: true}
	records, err := repo.ListVisible(ctx, tenantID, accountID, scope, NotificationListFilter{Limit: 20})
	if err != nil {
		t.Fatalf("ListVisible returned error: %v", err)
	}
	if len(records) != 1 || records[0].ID != record.ID {
		t.Fatalf("unexpected records: %#v", records)
	}

	count, err := repo.UnreadCountVisible(ctx, tenantID, accountID, scope)
	if err != nil {
		t.Fatalf("UnreadCountVisible returned error: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected unread count 1, got %d", count)
	}

	updated, err := repo.MarkReadVisible(ctx, tenantID, accountID, scope, record.ID)
	if err != nil {
		t.Fatalf("MarkReadVisible returned error: %v", err)
	}
	if updated.Status != NotificationStatusRead || updated.ReadAt == nil {
		t.Fatalf("expected read notification, got %#v", updated)
	}

	count, err = repo.UnreadCountVisible(ctx, tenantID, accountID, scope)
	if err != nil {
		t.Fatalf("UnreadCountVisible after read returned error: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected unread count 0, got %d", count)
	}

	anotherRecord := &NotificationRecord{
		TenantID:  tenantID,
		AccountID: &accountID,
		AlertID:   &alertID,
		RuleID:    &ruleID,
		Channel:   NotificationChannelWeb,
		Title:     "Second Overspeed",
	}
	if err := repo.Create(ctx, anotherRecord); err != nil {
		t.Fatalf("Create second notification returned error: %v", err)
	}
	updatedCount, err := repo.MarkAllReadVisible(ctx, tenantID, accountID, scope)
	if err != nil {
		t.Fatalf("MarkAllReadVisible returned error: %v", err)
	}
	if updatedCount != 1 {
		t.Fatalf("expected 1 notification marked read, got %d", updatedCount)
	}
	count, err = repo.UnreadCountVisible(ctx, tenantID, accountID, scope)
	if err != nil {
		t.Fatalf("UnreadCountVisible after mark all returned error: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected unread count 0 after mark all, got %d", count)
	}
}

func TestNotificationRepositoryListVisibleHonorsAlertScope(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	orgID := uuid.New()
	siblingOrgID := uuid.New()
	orgAssetID := uuid.New()
	siblingAssetID := uuid.New()
	orgAlertID := uuid.New()
	siblingAlertID := uuid.New()
	accountID := uuid.New()
	slug := "notification-scope-" + tenantID.String()

	seedDeviceScopeTenant(t, db, tenantID, slug, orgID, siblingOrgID)
	seedDeviceScopeVehicleAsset(t, db, tenantID, orgAssetID, &orgID, "notification-org-asset")
	seedDeviceScopeVehicleAsset(t, db, tenantID, siblingAssetID, &siblingOrgID, "notification-sibling-asset")
	seedAlert(t, db, tenantID, orgAlertID, &orgAssetID, nil, "Org Visible Alert")
	seedAlert(t, db, tenantID, siblingAlertID, &siblingAssetID, nil, "Sibling Hidden Alert")
	_, err := db.ExecContext(ctx, `
		INSERT INTO accounts (id, tenant_id, username, password_hash, display_name, status)
		VALUES ($1, $2, $3, 'hash', 'Scoped Notify User', 'active')`,
		accountID, tenantID, "notify-scope-"+tenantID.String(),
	)
	if err != nil {
		t.Fatalf("seed account: %v", err)
	}

	repo := NewNotificationRepository(db)
	for _, seed := range []struct {
		alertID uuid.UUID
		title   string
	}{
		{orgAlertID, "Org Visible Alert"},
		{siblingAlertID, "Sibling Hidden Alert"},
	} {
		alertID := seed.alertID
		if err := repo.Create(ctx, &NotificationRecord{
			TenantID: tenantID,
			AlertID:  &alertID,
			Channel:  NotificationChannelWeb,
			Status:   NotificationStatusPending,
			Title:    seed.title,
		}); err != nil {
			t.Fatalf("create notification %s: %v", seed.title, err)
		}
	}

	records, err := repo.ListVisible(ctx, tenantID, accountID, &AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{orgID}}, NotificationListFilter{Limit: 20})
	if err != nil {
		t.Fatalf("ListVisible returned error: %v", err)
	}
	if len(records) != 1 || records[0].AlertID == nil || *records[0].AlertID != orgAlertID {
		t.Fatalf("expected only org visible notification, got %#v", records)
	}
}
