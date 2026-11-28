package repository

import (
	"context"
	"encoding/json"
	"errors"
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

func TestAlertRepositoryListRulesWorkspacePaginatesAndFilters(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	slug := "alert-rule-workspace-test-" + tenantID.String()
	seedTenant(t, db, tenantID, slug)
	repo := NewAlertRepository(db)

	_, err := repo.CreateRule(ctx, tenantID.String(), AlertRuleInput{
		Name:      "Workspace Overspeed",
		Type:      "overspeed",
		Severity:  "warning",
		Condition: json.RawMessage(`{"speed_kph_gt":90}`),
	})
	if err != nil {
		t.Fatalf("CreateRule overspeed returned error: %v", err)
	}
	_, err = repo.CreateRule(ctx, tenantID.String(), AlertRuleInput{
		Name:      "Workspace Offline",
		Type:      "offline",
		Severity:  "critical",
		Condition: json.RawMessage(`{"offline_minutes_gt":15}`),
	})
	if err != nil {
		t.Fatalf("CreateRule offline returned error: %v", err)
	}

	result, err := repo.ListRulesWorkspace(ctx, tenantID.String(), AlertRuleListFilter{
		Keyword: "Workspace",
		Page:    PageRequest{Page: 1, PageSize: 1},
	})
	if err != nil {
		t.Fatalf("ListRulesWorkspace returned error: %v", err)
	}
	if result.Pagination.Page != 1 || result.Pagination.PageSize != 1 || result.Pagination.Total != 2 {
		t.Fatalf("unexpected pagination: %#v", result.Pagination)
	}
	if len(result.Items) != 1 {
		t.Fatalf("expected one paged rule, got %d", len(result.Items))
	}

	filtered, err := repo.ListRulesWorkspace(ctx, tenantID.String(), AlertRuleListFilter{
		Type: "offline",
		Page: PageRequest{Page: 1, PageSize: 20},
	})
	if err != nil {
		t.Fatalf("ListRulesWorkspace filtered returned error: %v", err)
	}
	if filtered.Pagination.Total != 1 || len(filtered.Items) != 1 || filtered.Items[0].Type != "offline" {
		t.Fatalf("unexpected filtered result pagination=%#v items=%#v", filtered.Pagination, filtered.Items)
	}
}

func TestAlertRepositoryListScoped(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	orgID := uuid.New()
	siblingOrgID := uuid.New()
	orgAssetID := uuid.New()
	siblingAssetID := uuid.New()
	orgDeviceID := uuid.New()
	siblingDeviceID := uuid.New()
	tenantOnlyAlertID := uuid.New()
	orgAssetAlertID := uuid.New()
	orgDeviceAlertID := uuid.New()
	siblingAssetAlertID := uuid.New()
	siblingDeviceAlertID := uuid.New()
	tenantOnlyDeviceID := uuid.New()
	slug := "alert-scope-test-" + tenantID.String()

	seedDeviceScopeTenant(t, db, tenantID, slug, orgID, siblingOrgID)
	seedDeviceScopeVehicleAsset(t, db, tenantID, orgAssetID, &orgID, "alert-scope-org-asset")
	seedDeviceScopeVehicleAsset(t, db, tenantID, siblingAssetID, &siblingOrgID, "alert-scope-sibling-asset")
	seedDeviceScopeDevice(t, db, tenantID, orgDeviceID, "Alert Scoped Device")
	seedDeviceScopeDevice(t, db, tenantID, siblingDeviceID, "Alert Sibling Device")
	seedDeviceScopeBinding(t, db, tenantID, orgAssetID, orgDeviceID)
	seedDeviceScopeBinding(t, db, tenantID, siblingAssetID, siblingDeviceID)
	seedAlert(t, db, tenantID, tenantOnlyAlertID, nil, nil, "Tenant Only Alert")
	seedAlert(t, db, tenantID, orgAssetAlertID, &orgAssetID, nil, "Org Asset Alert")
	seedAlert(t, db, tenantID, orgDeviceAlertID, nil, &orgDeviceID, "Org Device Alert")
	seedAlert(t, db, tenantID, siblingAssetAlertID, &siblingAssetID, nil, "Sibling Asset Alert")
	seedAlert(t, db, tenantID, siblingDeviceAlertID, nil, &siblingDeviceID, "Sibling Device Alert")
	seedAlert(t, db, tenantID, tenantOnlyDeviceID, nil, nil, "Tenant Only Device Filter Alert")

	repo := NewAlertRepository(db)

	tenantAlerts, err := repo.ListScoped(ctx, tenantID.String(), nil, nil, &AccountScope{TenantID: tenantID, HasTenantScope: true})
	if err != nil {
		t.Fatalf("ListScoped tenant scope returned error: %v", err)
	}
	assertAlertIDs(t, tenantAlerts, tenantOnlyAlertID, orgAssetAlertID, orgDeviceAlertID, siblingAssetAlertID, siblingDeviceAlertID, tenantOnlyDeviceID)

	orgAlerts, err := repo.ListScoped(ctx, tenantID.String(), nil, nil, &AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{orgID}})
	if err != nil {
		t.Fatalf("ListScoped organization scope returned error: %v", err)
	}
	assertAlertIDs(t, orgAlerts, orgAssetAlertID, orgDeviceAlertID)

	deviceFilter := orgDeviceID.String()
	filteredAlerts, err := repo.ListScoped(ctx, tenantID.String(), &deviceFilter, nil, &AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{orgID}})
	if err != nil {
		t.Fatalf("ListScoped device filter returned error: %v", err)
	}
	assertAlertIDs(t, filteredAlerts, orgDeviceAlertID)

	noScopeAlerts, err := repo.ListScoped(ctx, tenantID.String(), nil, nil, &AccountScope{TenantID: tenantID})
	if err != nil {
		t.Fatalf("ListScoped no scope returned error: %v", err)
	}
	if len(noScopeAlerts) != 0 {
		t.Fatalf("expected no-scope alerts to be empty, got %#v", noScopeAlerts)
	}
}

func TestAlertRepositoryListWorkspacePaginatesAndFilters(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	orgID := uuid.New()
	siblingOrgID := uuid.New()
	assetID := uuid.New()
	deviceID := uuid.New()
	slug := "alert-workspace-test-" + tenantID.String()

	seedDeviceScopeTenant(t, db, tenantID, slug, orgID, siblingOrgID)
	seedDeviceScopeVehicleAsset(t, db, tenantID, assetID, &orgID, "alert-workspace-asset")
	seedDeviceScopeDevice(t, db, tenantID, deviceID, "Alert Workspace Device")
	seedDeviceScopeBinding(t, db, tenantID, assetID, deviceID)
	seedAlert(t, db, tenantID, uuid.New(), &assetID, &deviceID, "Critical ADAS Alert")
	seedAlert(t, db, tenantID, uuid.New(), &assetID, &deviceID, "Warning Overspeed Alert")

	repo := NewAlertRepository(db)
	result, err := repo.ListWorkspace(ctx, tenantID.String(), AlertListFilter{
		Keyword:        "Alert",
		Status:         "active",
		Severity:       "warning",
		OrganizationID: &orgID,
		Sort:           "last_seen_at:desc",
		Page:           PageRequest{Page: 1, PageSize: 1},
	}, &AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{orgID}})
	if err != nil {
		t.Fatalf("ListWorkspace returned error: %v", err)
	}
	if result.Pagination.Page != 1 || result.Pagination.PageSize != 1 || result.Pagination.Total != 2 {
		t.Fatalf("unexpected pagination: %#v", result.Pagination)
	}
	if len(result.Items) != 1 {
		t.Fatalf("expected one alert page item, got %d", len(result.Items))
	}
	if result.Items[0].AssetID == nil || *result.Items[0].AssetID != assetID {
		t.Fatalf("expected alert asset context, got %#v", result.Items[0])
	}
}

func TestAlertRepositoryListWorkspaceOrganizationFilterIncludesDescendantAssets(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	rootOrgID := uuid.New()
	childOrgID := uuid.New()
	siblingOrgID := uuid.New()
	childAssetID := uuid.New()
	siblingAssetID := uuid.New()
	childAssetAlertID := uuid.New()
	childDeviceAlertID := uuid.New()
	siblingAlertID := uuid.New()
	childDeviceID := uuid.New()
	siblingDeviceID := uuid.New()
	slug := "alert-workspace-descendants-" + tenantID.String()

	_, err := db.ExecContext(ctx, `
		INSERT INTO tenants (id, slug, name, status)
		VALUES ($1, $2, 'Alert Descendant Test Tenant', 'active')`,
		tenantID, slug,
	)
	if err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO organizations (id, tenant_id, name, code, type, status, path, depth)
		VALUES
			($1, $2, 'Root Fleet', 'alert-root-fleet', 'fleet', 'active', '/alert-root-fleet', 0),
			($3, $2, 'Child Team', 'alert-child-team', 'department', 'active', '/alert-root-fleet/child-team', 1),
			($4, $2, 'Sibling Fleet', 'alert-sibling-fleet', 'fleet', 'active', '/alert-sibling-fleet', 0)`,
		rootOrgID, tenantID, childOrgID, siblingOrgID,
	)
	if err != nil {
		t.Fatalf("seed organizations: %v", err)
	}
	seedDeviceScopeVehicleAsset(t, db, tenantID, childAssetID, &childOrgID, "alert-child-asset")
	seedDeviceScopeVehicleAsset(t, db, tenantID, siblingAssetID, &siblingOrgID, "alert-sibling-asset")
	seedDeviceScopeDevice(t, db, tenantID, childDeviceID, "Child Alert Device")
	seedDeviceScopeDevice(t, db, tenantID, siblingDeviceID, "Sibling Alert Device")
	seedDeviceScopeBinding(t, db, tenantID, childAssetID, childDeviceID)
	seedDeviceScopeBinding(t, db, tenantID, siblingAssetID, siblingDeviceID)
	seedAlert(t, db, tenantID, childAssetAlertID, &childAssetID, nil, "Child Asset Alert")
	seedAlert(t, db, tenantID, childDeviceAlertID, nil, &childDeviceID, "Child Device Alert")
	seedAlert(t, db, tenantID, siblingAlertID, &siblingAssetID, &siblingDeviceID, "Sibling Alert")

	repo := NewAlertRepository(db)
	result, err := repo.ListWorkspace(ctx, tenantID.String(), AlertListFilter{
		OrganizationID: &rootOrgID,
		Sort:           "last_seen_at:desc",
		Page:           PageRequest{Page: 1, PageSize: 20},
	}, &AccountScope{TenantID: tenantID, HasTenantScope: true})
	if err != nil {
		t.Fatalf("ListWorkspace returned error: %v", err)
	}
	if result.Pagination.Total != 2 || len(result.Items) != 2 {
		t.Fatalf("expected two descendant alerts, pagination=%#v items=%#v", result.Pagination, result.Items)
	}
	ids := map[uuid.UUID]bool{}
	for _, item := range result.Items {
		ids[item.ID] = true
	}
	if !ids[childAssetAlertID] || !ids[childDeviceAlertID] || ids[siblingAlertID] {
		t.Fatalf("unexpected alert set: %#v", ids)
	}
}

func TestAlertRepositoryDetailAndEvents(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	orgID := uuid.New()
	siblingOrgID := uuid.New()
	assetID := uuid.New()
	deviceID := uuid.New()
	alertID := uuid.New()
	eventID := uuid.New()
	channelID := uuid.New()
	mediaID := uuid.New()
	slug := "alert-detail-test-" + tenantID.String()

	seedDeviceScopeTenant(t, db, tenantID, slug, orgID, siblingOrgID)
	seedDeviceScopeVehicleAsset(t, db, tenantID, assetID, &orgID, "alert-detail-asset")
	seedDeviceScopeDevice(t, db, tenantID, deviceID, "Alert Detail Device")
	seedDeviceScopeBinding(t, db, tenantID, assetID, deviceID)
	_, err := db.ExecContext(ctx, `
		INSERT INTO events (id, tenant_id, asset_id, device_id, event_type, severity, ts, source, payload)
		VALUES ($1, $2, $3, $4, 'adas_warning', 'warning', NOW(), 'device', '{}'::jsonb)`,
		eventID, tenantID, assetID, deviceID,
	)
	if err != nil {
		t.Fatalf("seed event: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO alerts (
			id, tenant_id, asset_id, device_id, event_id, type, severity, status,
			fingerprint, title, description, triggered_at, last_seen_at
		)
		VALUES ($1, $2, $3, $4, $5, 'adas_warning', 'warning', 'active', $6, 'ADAS Alert', 'Forward collision', NOW(), NOW())`,
		alertID, tenantID, assetID, deviceID, eventID, "fp-"+alertID.String(),
	)
	if err != nil {
		t.Fatalf("seed alert: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO alert_events (tenant_id, alert_id, event_type, occurred_at, payload)
		VALUES ($1, $2, 'triggered', NOW(), '{"source":"test"}'::jsonb)`,
		tenantID, alertID,
	)
	if err != nil {
		t.Fatalf("seed alert event: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO media_channels (
			id, tenant_id, device_id, channel_no, name, channel_type, status, metadata
		)
		VALUES ($1, $2, $3, 'CH1', 'Front Camera', 'front_camera', 'active', '{}'::jsonb)`,
		channelID, tenantID, deviceID,
	)
	if err != nil {
		t.Fatalf("seed alert media channel: %v", err)
	}
	_, err = db.ExecContext(ctx, `
		INSERT INTO media_objects (
			id, tenant_id, asset_id, device_id, event_id, alert_id, channel_id,
			media_type, storage_uri, started_at, ended_at, duration_seconds, metadata
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7,
			'clip', 's3://private/alert-evidence.mp4', NOW() - INTERVAL '30 seconds', NOW(), 30,
			'{"codec":"h264","resolution":"1080p","preview_uri":"demo://alert-preview.jpg"}'::jsonb)`,
		mediaID, tenantID, assetID, deviceID, eventID, alertID, channelID,
	)
	if err != nil {
		t.Fatalf("seed alert media object: %v", err)
	}

	repo := NewAlertRepository(db)
	detail, err := repo.GetDetailScoped(ctx, alertID, &AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{orgID}})
	if err != nil {
		t.Fatalf("GetDetailScoped returned error: %v", err)
	}
	if detail.Alert.ID != alertID || detail.Asset == nil || detail.Device == nil || detail.Event == nil {
		t.Fatalf("unexpected detail: %#v", detail)
	}
	if len(detail.MediaEvidence) != 1 || detail.MediaEvidence[0].ID != mediaID {
		t.Fatalf("expected alert media evidence %s, got %#v", mediaID, detail.MediaEvidence)
	}
	if detail.MediaEvidence[0].Channel == nil || detail.MediaEvidence[0].Channel.ChannelNo != "CH1" {
		t.Fatalf("unexpected alert media channel: %#v", detail.MediaEvidence[0].Channel)
	}
	if len(detail.MediaHints) != 1 || detail.MediaHints[0].MediaType != "clip" || detail.MediaHints[0].Status != "available" {
		t.Fatalf("unexpected compatibility media hints: %#v", detail.MediaHints)
	}
	events, err := repo.ListEventsScoped(ctx, alertID, &AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{orgID}})
	if err != nil {
		t.Fatalf("ListEventsScoped returned error: %v", err)
	}
	if len(events) != 1 || events[0].EventType != "triggered" {
		t.Fatalf("unexpected events: %#v", events)
	}
}

func TestAlertRepositoryCommentAndClose(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	alertID := uuid.New()
	accountID := uuid.New()
	slug := "alert-disposition-test-" + tenantID.String()

	seedTenant(t, db, tenantID, slug)
	_, err := db.ExecContext(ctx, `
		INSERT INTO accounts (id, tenant_id, username, password_hash, display_name, status)
		VALUES ($1, $2, $3, 'hash', 'Operator', 'active')`,
		accountID, tenantID, "operator-"+tenantID.String(),
	)
	if err != nil {
		t.Fatalf("seed account: %v", err)
	}
	seedAlert(t, db, tenantID, alertID, nil, nil, "Disposition Alert")
	repo := NewAlertRepository(db)

	if _, err := repo.Comment(ctx, alertID, accountID, "checked camera placeholder"); err != nil {
		t.Fatalf("Comment returned error: %v", err)
	}
	closed, err := repo.Close(ctx, alertID, accountID, "handled")
	if err != nil {
		t.Fatalf("Close returned error: %v", err)
	}
	if closed.Status != "closed" {
		t.Fatalf("expected closed status, got %#v", closed)
	}
	if _, err := repo.Close(ctx, alertID, accountID, "duplicate close"); err != nil {
		t.Fatalf("Close idempotent returned error: %v", err)
	}
	var closedEvents int
	if err := db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM alert_events
		WHERE tenant_id = $1 AND alert_id = $2 AND event_type = 'closed'`,
		tenantID, alertID,
	).Scan(&closedEvents); err != nil {
		t.Fatalf("count close events: %v", err)
	}
	if closedEvents != 1 {
		t.Fatalf("expected exactly one closed event, got %d", closedEvents)
	}
}

func TestAlertRepositoryGetByIDScopedOutOfScope(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	orgID := uuid.New()
	siblingOrgID := uuid.New()
	siblingAssetID := uuid.New()
	alertID := uuid.New()
	slug := "alert-detail-scope-test-" + tenantID.String()

	seedDeviceScopeTenant(t, db, tenantID, slug, orgID, siblingOrgID)
	seedDeviceScopeVehicleAsset(t, db, tenantID, siblingAssetID, &siblingOrgID, "alert-detail-sibling-asset")
	seedAlert(t, db, tenantID, alertID, &siblingAssetID, nil, "Sibling Alert")

	repo := NewAlertRepository(db)
	_, err := repo.GetByIDScoped(ctx, alertID, &AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{orgID}})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for out-of-scope alert, got %v", err)
	}
}

func TestAlertRepositoryCreateMaterializesNotificationIntent(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()

	tenantID := uuid.New()
	deviceID := uuid.New()
	ruleID := uuid.New()
	slug := "alert-notification-" + tenantID.String()
	seedTargetDevice(t, db, tenantID, deviceID, slug, "Alert Notification Device", "demo-jtt808-tracker", "jtt808")
	_, err := db.ExecContext(ctx, `
		INSERT INTO alert_rules (
			id, tenant_id, code, name, type, severity, enabled, condition, metadata
		)
		VALUES (
			$1, $2, 'notify_intent', 'Notify Intent Rule', 'overspeed', 'warning', true,
			'{"speed_kph_gt":120}'::jsonb,
			'{"notifications":{"web_sound":true,"email":true,"sms":false}}'::jsonb
		)`,
		ruleID, tenantID,
	)
	if err != nil {
		t.Fatalf("seed alert rule: %v", err)
	}

	alertID := uuid.New()
	repo := NewAlertRepository(db)
	err = repo.Create(ctx, &Alert{
		ID:         alertID,
		TenantUUID: tenantID,
		TenantID:   tenantID.String(),
		DeviceUUID: &deviceID,
		RuleID:     &ruleID,
		Type:       "overspeed",
		Severity:   "warning",
		Status:     "active",
		Title:      "Overspeed",
		Detail:     "Speed alert",
		Ts:         time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	rows, err := db.QueryContext(ctx, `
		SELECT channel, status, title, payload
		FROM notification_records
		WHERE tenant_id = $1 AND alert_id = $2
		ORDER BY channel ASC`,
		tenantID, alertID,
	)
	if err != nil {
		t.Fatalf("query notifications: %v", err)
	}
	defer rows.Close()

	got := map[string]json.RawMessage{}
	for rows.Next() {
		var channel string
		var status string
		var title string
		var payload json.RawMessage
		if err := rows.Scan(&channel, &status, &title, &payload); err != nil {
			t.Fatalf("scan notification: %v", err)
		}
		if status != NotificationStatusPending || title != "Overspeed" {
			t.Fatalf("unexpected notification channel=%s status=%s title=%s", channel, status, title)
		}
		got[channel] = payload
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate notifications: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected web and email notifications, got %#v", got)
	}
	if _, ok := got[NotificationChannelWeb]; !ok {
		t.Fatalf("expected web notification, got %#v", got)
	}
	if _, ok := got[NotificationChannelEmail]; !ok {
		t.Fatalf("expected email notification, got %#v", got)
	}
	if _, ok := got[NotificationChannelSMS]; ok {
		t.Fatalf("did not expect sms notification, got %#v", got)
	}
}

func boolPtr(value bool) *bool {
	return &value
}

func seedAlert(t *testing.T, db execer, tenantID uuid.UUID, alertID uuid.UUID, assetID *uuid.UUID, deviceID *uuid.UUID, title string) {
	t.Helper()
	ctx := context.Background()
	_, err := db.ExecContext(ctx, `
		INSERT INTO alerts (
			id, tenant_id, asset_id, device_id, type, severity, status, fingerprint,
			title, description, triggered_at, last_seen_at
		)
		VALUES ($1, $2, $3, $4, 'overspeed', 'warning', 'active', $5, $6, $7, $8, $8)`,
		alertID, tenantID, assetID, deviceID, "fp-"+alertID.String(), title, title, time.Now().UTC(),
	)
	if err != nil {
		t.Fatalf("seed alert %s: %v", title, err)
	}
}

func assertAlertIDs(t *testing.T, alerts []*Alert, want ...uuid.UUID) {
	t.Helper()
	got := make(map[uuid.UUID]bool, len(alerts))
	for _, alert := range alerts {
		got[alert.ID] = true
	}
	if len(got) != len(want) {
		t.Fatalf("expected %d alerts, got %d: %#v", len(want), len(got), alerts)
	}
	for _, id := range want {
		if !got[id] {
			t.Fatalf("expected alert %s in %#v", id, alerts)
		}
	}
}
