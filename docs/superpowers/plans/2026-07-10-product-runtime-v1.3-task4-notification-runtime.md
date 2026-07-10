# Product Runtime v1.3 Task 4 Notification Runtime Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a simple database-backed notification runtime so alert notification intent becomes visible in Web without introducing external delivery infrastructure.

**Architecture:** Create `notification_records` as a lightweight tenant-scoped table. Add a repository and HTTP handler for listing, unread counts, and read state. Integrate alert creation with notification materialization by reading `alert_rules.metadata.notifications`, while keeping email/SMS as recorded intent only and using polling in Web for v1.3.

**Tech Stack:** PostgreSQL/PostGIS, Go 1.26, chi, React 18, TypeScript, Vitest, Testing Library, Playwright, Docker Compose.

---

## Scope Guardrails

- Do not add Kafka, NATS, Pulsar, SMTP, SMS gateway, external queues, or background delivery workers.
- Do not send real email or SMS in v1.3.
- Do not add per-user notification preference tables.
- Do not add WebSocket notification delivery in v1.3; polling `/notifications/unread-count` and `/notifications` is sufficient.
- Do not change alert lifecycle semantics: marking notifications read must not acknowledge, close, or clear alerts.
- Keep notification visibility tied to tenant and existing alert organization scope.
- Keep UI simple: a sidebar/top-level Notification Center page is enough.

## File Structure

- Create `migrations/000020_notification_records.up.sql`
  - Creates `notification_records`, checks, and indexes.
- Create `migrations/000020_notification_records.down.sql`
  - Drops `notification_records`.
- Create `internal/service/repository/notification.go`
  - Defines `NotificationRecord`, filters, create/list/count/read methods, and scope-aware SQL.
- Create `internal/service/repository/notification_test.go`
  - Covers migration-backed CRUD, unread counts, read state, and scope filtering.
- Modify `internal/service/repository/repositories.go`
  - Adds `Notifications NotificationRepository`.
- Modify `internal/service/repository/alert.go`
  - Adds notification materialization in `AlertRepository.Create`.
  - Adds internal helpers for extracting notification metadata and creating web/email/sms records.
- Modify `internal/service/repository/alert_test.go`
  - Covers alert create generating notification records when rule metadata enables notifications.
- Create `internal/api/handler/notification.go`
  - Adds list, unread count, mark one read, mark visible read handlers.
- Create `internal/api/handler/notification_test.go`
  - Covers API response and scope behavior using fake repositories.
- Modify `internal/api/handler/response.go`
  - Adds notification response DTO mapping.
- Modify `internal/api/router/router.go`
  - Adds `/notifications` routes with `alert:read`.
- Modify fake repositories in affected handler/alert tests if interface additions require it.
- Modify `web/src/types/index.ts`
  - Adds `NotificationRecord` and unread count response types.
- Modify `web/src/api/client.ts`
  - Adds `getNotifications`, `getUnreadNotificationCount`, `markNotificationRead`, `markAllNotificationsRead`.
- Create `web/src/pages/Notifications.tsx`
  - Adds notification center page.
- Create `web/src/test/pages/Notifications.test.tsx`
  - Covers list, unread status, read actions, and alert link.
- Modify `web/src/components/Layout.tsx`
  - Adds Notification nav item and unread count polling display.
- Modify `web/src/test/components/Layout.test.tsx`
  - Covers nav item and unread badge.
- Modify `web/src/App.tsx`
  - Adds `/notifications` route.
- Modify `web/src/i18n/index.ts`
  - Adds notification labels.
- Modify `web/src/App.css`
  - Adds small notification page and badge styles.
- Create `web/e2e/11-notifications.spec.ts`
  - E2E smoke for notification page and unread count.

## Task 4.1: Notification Records Migration And Repository

**Files:**
- Create: `migrations/000020_notification_records.up.sql`
- Create: `migrations/000020_notification_records.down.sql`
- Create: `internal/service/repository/notification.go`
- Create: `internal/service/repository/notification_test.go`
- Modify: `internal/service/repository/repositories.go`

- [ ] **Step 1: Create migration files**

Create `migrations/000020_notification_records.up.sql`:

```sql
CREATE TABLE IF NOT EXISTS notification_records (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    account_id   UUID REFERENCES accounts(id) ON DELETE CASCADE,
    alert_id     UUID REFERENCES alerts(id) ON DELETE CASCADE,
    rule_id      UUID REFERENCES alert_rules(id) ON DELETE SET NULL,
    channel      VARCHAR(32) NOT NULL
        CHECK (channel IN ('web', 'email', 'sms')),
    status       VARCHAR(32) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'delivered', 'read', 'skipped', 'failed')),
    title        VARCHAR(255) NOT NULL,
    body         TEXT,
    payload      JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    delivered_at TIMESTAMPTZ,
    read_at      TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_notification_records_tenant_account_status_created
    ON notification_records (tenant_id, account_id, status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_notification_records_tenant_alert_created
    ON notification_records (tenant_id, alert_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_notification_records_tenant_channel_status_created
    ON notification_records (tenant_id, channel, status, created_at DESC);
```

Create `migrations/000020_notification_records.down.sql`:

```sql
DROP TABLE IF EXISTS notification_records;
```

- [ ] **Step 2: Write failing repository test for create/list/count/read**

Create `internal/service/repository/notification_test.go`:

```go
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
}
```

- [ ] **Step 3: Write failing repository test for scope filtering**

Append:

```go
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
```

- [ ] **Step 4: Run repository tests and verify RED**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -run 'NotificationRepository'
```

Expected: FAIL because `NotificationRecord`, `NewNotificationRepository`, and methods do not exist.

- [ ] **Step 5: Implement notification repository**

Create `internal/service/repository/notification.go`:

```go
package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

const (
	NotificationChannelWeb   = "web"
	NotificationChannelEmail = "email"
	NotificationChannelSMS   = "sms"

	NotificationStatusPending   = "pending"
	NotificationStatusDelivered = "delivered"
	NotificationStatusRead      = "read"
	NotificationStatusSkipped   = "skipped"
	NotificationStatusFailed    = "failed"
)

type NotificationRecord struct {
	ID          uuid.UUID
	TenantID    uuid.UUID
	AccountID   *uuid.UUID
	AlertID     *uuid.UUID
	RuleID      *uuid.UUID
	Channel     string
	Status      string
	Title       string
	Body        string
	Payload     map[string]any
	CreatedAt   time.Time
	DeliveredAt *time.Time
	ReadAt      *time.Time
}

type NotificationListFilter struct {
	Limit  int
	Status *string
}

type NotificationRepository interface {
	Create(ctx context.Context, record *NotificationRecord) error
	ListVisible(ctx context.Context, tenantID uuid.UUID, accountID uuid.UUID, scope *AccountScope, filter NotificationListFilter) ([]*NotificationRecord, error)
	UnreadCountVisible(ctx context.Context, tenantID uuid.UUID, accountID uuid.UUID, scope *AccountScope) (int, error)
	MarkReadVisible(ctx context.Context, tenantID uuid.UUID, accountID uuid.UUID, scope *AccountScope, id uuid.UUID) (*NotificationRecord, error)
	MarkAllReadVisible(ctx context.Context, tenantID uuid.UUID, accountID uuid.UUID, scope *AccountScope) (int, error)
}

type pgNotificationRepository struct {
	db *sql.DB
}

func NewNotificationRepository(db *sql.DB) NotificationRepository {
	return &pgNotificationRepository{db: db}
}

func (r *pgNotificationRepository) Create(ctx context.Context, record *NotificationRecord) error {
	if record.ID == uuid.Nil {
		record.ID = uuid.New()
	}
	if record.Channel == "" {
		record.Channel = NotificationChannelWeb
	}
	if record.Status == "" {
		record.Status = NotificationStatusPending
	}
	if record.Payload == nil {
		record.Payload = map[string]any{}
	}
	payload, err := json.Marshal(record.Payload)
	if err != nil {
		return fmt.Errorf("marshal notification payload: %w", err)
	}
	err = r.db.QueryRowContext(ctx, `
		INSERT INTO notification_records (
			id, tenant_id, account_id, alert_id, rule_id, channel, status,
			title, body, payload, delivered_at, read_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULLIF($9, ''), $10::jsonb, $11, $12)
		RETURNING created_at`,
		record.ID,
		record.TenantID,
		record.AccountID,
		record.AlertID,
		record.RuleID,
		record.Channel,
		record.Status,
		record.Title,
		record.Body,
		string(payload),
		record.DeliveredAt,
		record.ReadAt,
	).Scan(&record.CreatedAt)
	if err != nil {
		return fmt.Errorf("create notification: %w", err)
	}
	return nil
}

func (r *pgNotificationRepository) ListVisible(ctx context.Context, tenantID uuid.UUID, accountID uuid.UUID, scope *AccountScope, filter NotificationListFilter) ([]*NotificationRecord, error) {
	if !scope.HasBusinessScope() {
		return []*NotificationRecord{}, nil
	}
	limit := filter.Limit
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	args := []any{tenantID, accountID}
	query := notificationSelect() + `
		WHERE notification.tenant_id = $1
		  AND (notification.account_id IS NULL OR notification.account_id = $2)`
	argIdx := 3
	if filter.Status != nil && *filter.Status != "" {
		query += fmt.Sprintf(` AND notification.status = $%d`, argIdx)
		args = append(args, *filter.Status)
		argIdx++
	}
	scopeSQL, ok := notificationScopeCondition(scope, &args)
	if !ok {
		return []*NotificationRecord{}, nil
	}
	query += ` AND (` + scopeSQL + `)`
	query += fmt.Sprintf(` ORDER BY notification.created_at DESC LIMIT $%d`, argIdx)
	args = append(args, limit)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list visible notifications: %w", err)
	}
	defer rows.Close()
	return scanNotificationRows(rows)
}

func (r *pgNotificationRepository) UnreadCountVisible(ctx context.Context, tenantID uuid.UUID, accountID uuid.UUID, scope *AccountScope) (int, error) {
	if !scope.HasBusinessScope() {
		return 0, nil
	}
	args := []any{tenantID, accountID, NotificationStatusRead}
	query := `
		SELECT COUNT(*)
		FROM notification_records notification
		LEFT JOIN alerts alert ON alert.id = notification.alert_id
		WHERE notification.tenant_id = $1
		  AND (notification.account_id IS NULL OR notification.account_id = $2)
		  AND notification.status <> $3
		  AND notification.channel = 'web'`
	scopeSQL, ok := notificationScopeCondition(scope, &args)
	if !ok {
		return 0, nil
	}
	query += ` AND (` + scopeSQL + `)`
	var count int
	if err := r.db.QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
		return 0, fmt.Errorf("count visible unread notifications: %w", err)
	}
	return count, nil
}

func (r *pgNotificationRepository) MarkReadVisible(ctx context.Context, tenantID uuid.UUID, accountID uuid.UUID, scope *AccountScope, id uuid.UUID) (*NotificationRecord, error) {
	if !scope.HasBusinessScope() {
		return nil, ErrNotFound
	}
	args := []any{tenantID, accountID, id, NotificationStatusRead}
	query := notificationSelect() + `
		WHERE notification.id = (
			SELECT notification.id
			FROM notification_records notification
			LEFT JOIN alerts alert ON alert.id = notification.alert_id
			WHERE notification.tenant_id = $1
			  AND (notification.account_id IS NULL OR notification.account_id = $2)
			  AND notification.id = $3`
	scopeSQL, ok := notificationScopeCondition(scope, &args)
	if !ok {
		return nil, ErrNotFound
	}
	query += ` AND (` + scopeSQL + `)
		)
		FOR UPDATE`

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin mark notification read: %w", err)
	}
	defer tx.Rollback()

	var existingID uuid.UUID
	if err := tx.QueryRowContext(ctx, query, args...).Scan(
		&existingID,
		new(uuid.UUID),
		new(*uuid.UUID),
		new(*uuid.UUID),
		new(*uuid.UUID),
		new(string),
		new(string),
		new(string),
		new(string),
		new([]byte),
		new(time.Time),
		new(*time.Time),
		new(*time.Time),
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find visible notification: %w", err)
	}
	record, err := scanNotificationRow(tx.QueryRowContext(ctx, `
		UPDATE notification_records
		SET status = $4,
		    read_at = COALESCE(read_at, NOW())
		WHERE id = $3 AND tenant_id = $1
		RETURNING id, tenant_id, account_id, alert_id, rule_id, channel, status,
		          title, COALESCE(body, ''), payload, created_at, delivered_at, read_at`,
		tenantID, accountID, existingID, NotificationStatusRead,
	))
	if err != nil {
		return nil, fmt.Errorf("update visible notification read: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit mark notification read: %w", err)
	}
	return record, nil
}

func (r *pgNotificationRepository) MarkAllReadVisible(ctx context.Context, tenantID uuid.UUID, accountID uuid.UUID, scope *AccountScope) (int, error) {
	if !scope.HasBusinessScope() {
		return 0, nil
	}
	args := []any{tenantID, accountID, NotificationStatusRead}
	query := `
		UPDATE notification_records
		SET status = $3,
		    read_at = COALESCE(read_at, NOW())
		WHERE id IN (
			SELECT notification.id
			FROM notification_records notification
			LEFT JOIN alerts alert ON alert.id = notification.alert_id
			WHERE notification.tenant_id = $1
			  AND (notification.account_id IS NULL OR notification.account_id = $2)
			  AND notification.status <> $3
			  AND notification.channel = 'web'`
	scopeSQL, ok := notificationScopeCondition(scope, &args)
	if !ok {
		return 0, nil
	}
	query += ` AND (` + scopeSQL + `)
		)`
	res, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("mark visible notifications read: %w", err)
	}
	count, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	return int(count), nil
}

func notificationSelect() string {
	return `
		SELECT
			notification.id,
			notification.tenant_id,
			notification.account_id,
			notification.alert_id,
			notification.rule_id,
			notification.channel,
			notification.status,
			notification.title,
			COALESCE(notification.body, ''),
			notification.payload,
			notification.created_at,
			notification.delivered_at,
			notification.read_at
		FROM notification_records notification
		LEFT JOIN alerts alert ON alert.id = notification.alert_id`
}

func notificationScopeCondition(scope *AccountScope, args *[]any) (string, bool) {
	if scope == nil || scope.TenantID == uuid.Nil {
		return "", false
	}
	if scope.HasTenantScope {
		return `notification.tenant_id = alert.tenant_id OR notification.alert_id IS NULL`, true
	}
	return alertScopeCondition(scope, args)
}

func scanNotificationRows(rows *sql.Rows) ([]*NotificationRecord, error) {
	var records []*NotificationRecord
	for rows.Next() {
		record, err := scanNotificationRow(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, rows.Err()
}

func scanNotificationRow(scanner interface{ Scan(dest ...any) error }) (*NotificationRecord, error) {
	var record NotificationRecord
	var payload []byte
	err := scanner.Scan(
		&record.ID,
		&record.TenantID,
		&record.AccountID,
		&record.AlertID,
		&record.RuleID,
		&record.Channel,
		&record.Status,
		&record.Title,
		&record.Body,
		&payload,
		&record.CreatedAt,
		&record.DeliveredAt,
		&record.ReadAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	record.Payload = map[string]any{}
	if len(payload) > 0 {
		_ = json.Unmarshal(payload, &record.Payload)
	}
	return &record, nil
}
```

- [ ] **Step 6: Wire repository collection**

Modify `internal/service/repository/repositories.go`:

```go
type Repositories struct {
	Tenants       TenantRepository
	Orgs          OrganizationRepository
	Assets        AssetRepository
	Bindings      AssetDeviceBindingRepository
	Devices       DeviceRepository
	Vehicles      VehicleRepository
	Fleets        FleetRepository
	Telemetry     TelemetryRepository
	Events        EventRepository
	Alerts        AlertRepository
	Geofences     GeofenceRepository
	Unknowns      UnknownDeviceRepository
	Users         UserRepository
	Roles         RoleRepository
	MapSettings   MapSettingsRepository
	Notifications NotificationRepository
}
```

Add initializer:

```go
Notifications: NewNotificationRepository(db),
```

- [ ] **Step 7: Run repository tests and verify GREEN**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -run 'NotificationRepository|AlertRepositoryListScoped|AlertRepositoryGetByIDScoped'
```

Expected: PASS.

- [ ] **Step 8: Commit Task 4.1**

Run:

```bash
git add migrations/000020_notification_records.up.sql migrations/000020_notification_records.down.sql internal/service/repository/notification.go internal/service/repository/notification_test.go internal/service/repository/repositories.go
git commit -m "feat: add notification records repository"
```

## Task 4.2: Alert Notification Materialization

**Files:**
- Modify: `internal/service/repository/alert.go`
- Modify: `internal/service/repository/alert_test.go`
- Modify: `internal/service/alert/engine.go`
- Modify: `internal/service/alert/engine_test.go`
- Modify: `cmd/backend/main.go`

Design decision for v1.3:
- `AlertRepository.Create` materializes notifications after an alert row is inserted or updated.
- It reads `alert.rule_id -> alert_rules.metadata.notifications`.
- It creates:
  - `web` record when `web_sound` is true.
  - `email` candidate when `email` is true.
  - `sms` candidate when `sms` is true.
- Records are tenant-level (`account_id IS NULL`) in v1.3.
- Duplicate suppression uses `(alert_id, channel)` existence check in code; no unique index is required for v1.3.

- [ ] **Step 1: Write failing alert repository test**

Append to `internal/service/repository/alert_test.go`:

```go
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
```

- [ ] **Step 2: Run alert repository test and verify RED**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -run 'AlertRepositoryCreateMaterializesNotificationIntent'
```

Expected: FAIL because no notification records are created.

- [ ] **Step 3: Implement notification metadata extraction**

In `internal/service/repository/alert.go`, add helper types and functions:

```go
type alertNotificationIntent struct {
	WebSound bool `json:"web_sound"`
	Email    bool `json:"email"`
	SMS      bool `json:"sms"`
}

func parseAlertNotificationIntent(metadata json.RawMessage) alertNotificationIntent {
	var root struct {
		Notifications alertNotificationIntent `json:"notifications"`
	}
	if len(metadata) == 0 {
		return alertNotificationIntent{}
	}
	_ = json.Unmarshal(metadata, &root)
	return root.Notifications
}

func notificationChannelsFromIntent(intent alertNotificationIntent) []string {
	channels := make([]string, 0, 3)
	if intent.WebSound {
		channels = append(channels, NotificationChannelWeb)
	}
	if intent.Email {
		channels = append(channels, NotificationChannelEmail)
	}
	if intent.SMS {
		channels = append(channels, NotificationChannelSMS)
	}
	return channels
}
```

- [ ] **Step 4: Implement notification creation inside `AlertRepository.Create`**

In `Create`, after the alert insert/upsert succeeds and after `a.TenantUUID`, `a.TenantID`, and `a.DeviceUUID` are set, call:

```go
if err := r.materializeAlertNotifications(ctx, a); err != nil {
	return err
}
```

Add method:

```go
func (r *pgAlertRepository) materializeAlertNotifications(ctx context.Context, alert *Alert) error {
	if alert.RuleID == nil {
		return nil
	}
	var metadata json.RawMessage
	err := r.db.QueryRowContext(ctx, `
		SELECT metadata
		FROM alert_rules
		WHERE tenant_id = $1 AND id = $2`,
		alert.TenantUUID, *alert.RuleID,
	).Scan(&metadata)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return fmt.Errorf("load alert rule notification metadata: %w", err)
	}
	intent := parseAlertNotificationIntent(metadata)
	channels := notificationChannelsFromIntent(intent)
	if len(channels) == 0 {
		return nil
	}
	notifier := NewNotificationRepository(r.db)
	for _, channel := range channels {
		var exists bool
		err := r.db.QueryRowContext(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM notification_records
				WHERE tenant_id = $1 AND alert_id = $2 AND channel = $3
			)`,
			alert.TenantUUID, alert.ID, channel,
		).Scan(&exists)
		if err != nil {
			return fmt.Errorf("check existing alert notification: %w", err)
		}
		if exists {
			continue
		}
		if err := notifier.Create(ctx, &NotificationRecord{
			TenantID: alert.TenantUUID,
			AlertID:  &alert.ID,
			RuleID:   alert.RuleID,
			Channel:  channel,
			Status:   NotificationStatusPending,
			Title:    firstNonEmptyString(alert.Title, alertTitle(alert.Type)),
			Body:     alert.Detail,
			Payload: map[string]any{
				"alert_type": alert.Type,
				"severity":   alert.Severity,
				"web_sound":  intent.WebSound,
				"email":      intent.Email,
				"sms":        intent.SMS,
			},
		}); err != nil {
			return fmt.Errorf("create alert notification: %w", err)
		}
	}
	return nil
}
```

- [ ] **Step 5: Run alert repository test and verify GREEN**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository -run 'AlertRepositoryCreateMaterializesNotificationIntent|NotificationRepository'
```

Expected: PASS.

- [ ] **Step 6: Write failing alert engine test for repository dependency compatibility**

Modify `internal/service/alert/engine_test.go` mock repository to include new interface if necessary after Task 4.1/4.2 compile changes. Add a test only if the engine constructor changes:

```go
func TestEnginePersistsAlertWithRuleIDForNotificationRuntime(t *testing.T) {
	alerts := &mockTargetAlertRepository{}
	engine := NewEngineWithEvents(alerts, nil, nil, nil)
	engine.AddRule(NewOverspeedRule(120))

	deviceID := uuid.New()
	payload := []byte(`{"device_id":"` + deviceID.String() + `","speed":130}`)
	engine.handleTelemetry(context.Background(), "telemetry:"+deviceID.String(), payload)

	if len(alerts.created) != 1 {
		t.Fatalf("expected alert created, got %d", len(alerts.created))
	}
	if alerts.created[0].RuleID != nil {
		t.Fatalf("v1.3 static engine rules should not invent rule id, got %s", *alerts.created[0].RuleID)
	}
}
```

This test documents that the current static overspeed engine does not yet bind DB alert rules; demo/API seeded alerts will still test notification runtime. A future task can load rules from DB.

- [ ] **Step 7: Ensure backend main still compiles**

If repository interfaces changed, update mocks only. `cmd/backend/main.go` should still call:

```go
alertEngine := alert.NewEngineWithEvents(repos.Alerts, repos.Events, rdb, slog.Default())
```

No notification worker should be added.

- [ ] **Step 8: Run alert package and repository tests**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository ./internal/service/alert -run 'Notification|AlertRepositoryCreateMaterializes|Engine'
```

Expected: PASS.

- [ ] **Step 9: Commit Task 4.2**

Run:

```bash
git add internal/service/repository/alert.go internal/service/repository/alert_test.go internal/service/alert/engine.go internal/service/alert/engine_test.go cmd/backend/main.go
git commit -m "feat: materialize alert notification intent"
```

## Task 4.3: Notification API

**Files:**
- Create: `internal/api/handler/notification.go`
- Create: `internal/api/handler/notification_test.go`
- Modify: `internal/api/handler/response.go`
- Modify: `internal/api/router/router.go`
- Modify fake repositories in handler tests if compile requires `Notifications`.

- [ ] **Step 1: Write failing handler tests**

Create `internal/api/handler/notification_test.go`:

```go
package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	apimiddleware "github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

func TestNotificationHandlerListAndUnreadCountUseResolvedScope(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	notificationID := uuid.New()
	alertID := uuid.New()
	notifications := &fakeNotificationRepository{
		records: []*repository.NotificationRecord{{
			ID:        notificationID,
			TenantID:  tenantID,
			AlertID:   &alertID,
			Channel:   repository.NotificationChannelWeb,
			Status:    repository.NotificationStatusPending,
			Title:     "Overspeed",
			Body:      "Speed alert",
			Payload:   map[string]any{"web_sound": true},
			CreatedAt: time.Now().UTC(),
		}},
		unreadCount: 1,
	}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}

	listRec := serveNotificationRequest(t, notifications, scope, tenantID, accountID, http.MethodGet, "/api/notifications")
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected list 200, got %d: %s", listRec.Code, listRec.Body.String())
	}
	var listBody map[string]any
	if err := json.Unmarshal(listRec.Body.Bytes(), &listBody); err != nil {
		t.Fatalf("unmarshal list response: %v", err)
	}
	if len(listBody["data"].([]any)) != 1 {
		t.Fatalf("expected one notification, got %#v", listBody)
	}
	if notifications.gotListScope == nil {
		t.Fatalf("expected list to receive resolved scope")
	}

	countRec := serveNotificationRequest(t, notifications, scope, tenantID, accountID, http.MethodGet, "/api/notifications/unread-count")
	if countRec.Code != http.StatusOK {
		t.Fatalf("expected count 200, got %d: %s", countRec.Code, countRec.Body.String())
	}
	if !json.Valid(countRec.Body.Bytes()) {
		t.Fatalf("expected json count response")
	}
}

func TestNotificationHandlerMarkRead(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	notificationID := uuid.New()
	notifications := &fakeNotificationRepository{
		readRecord: &repository.NotificationRecord{
			ID:        notificationID,
			TenantID:  tenantID,
			Channel:   repository.NotificationChannelWeb,
			Status:    repository.NotificationStatusRead,
			Title:     "Overspeed",
			CreatedAt: time.Now().UTC(),
			ReadAt:    timePtr(time.Now().UTC()),
		},
	}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}

	rec := serveNotificationRequest(t, notifications, scope, tenantID, accountID, http.MethodPatch, "/api/notifications/"+notificationID.String()+"/read")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected mark read 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if notifications.markReadID != notificationID {
		t.Fatalf("expected mark read id %s, got %s", notificationID, notifications.markReadID)
	}
}

func TestNotificationHandlerMarkAllRead(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	notifications := &fakeNotificationRepository{markAllCount: 3}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}

	rec := serveNotificationRequest(t, notifications, scope, tenantID, accountID, http.MethodPatch, "/api/notifications/read-all")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected mark all 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if !notifications.markAllCalled {
		t.Fatal("expected mark all repository call")
	}
}

func serveNotificationRequest(t *testing.T, notifications repository.NotificationRepository, scope *repository.AccountScope, tenantID uuid.UUID, accountID uuid.UUID, method string, path string) *httptest.ResponseRecorder {
	t.Helper()
	jwtSvc := auth.NewJWTService("test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "notification-user", tenantID.String(), []string{"admin"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	h := NewNotificationHandler(&repository.Repositories{Notifications: notifications, Orgs: &fakeOrganizationScopeRepository{scope: scope}}, nil)
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	router := chi.NewRouter()
	router.Get("/api/notifications", h.List)
	router.Get("/api/notifications/unread-count", h.UnreadCount)
	router.Patch("/api/notifications/{id}/read", h.MarkRead)
	router.Patch("/api/notifications/read-all", h.MarkAllRead)
	handler := apimiddleware.RequestID(auth.AuthMiddleware(jwtSvc)(router))
	handler.ServeHTTP(rec, req)
	return rec
}

type fakeNotificationRepository struct {
	records       []*repository.NotificationRecord
	readRecord    *repository.NotificationRecord
	unreadCount   int
	markAllCount  int
	markReadID    uuid.UUID
	markAllCalled bool
	gotListScope  *repository.AccountScope
}

func (r *fakeNotificationRepository) Create(context.Context, *repository.NotificationRecord) error {
	return nil
}

func (r *fakeNotificationRepository) ListVisible(ctx context.Context, tenantID uuid.UUID, accountID uuid.UUID, scope *repository.AccountScope, filter repository.NotificationListFilter) ([]*repository.NotificationRecord, error) {
	r.gotListScope = scope
	return r.records, nil
}

func (r *fakeNotificationRepository) UnreadCountVisible(ctx context.Context, tenantID uuid.UUID, accountID uuid.UUID, scope *repository.AccountScope) (int, error) {
	return r.unreadCount, nil
}

func (r *fakeNotificationRepository) MarkReadVisible(ctx context.Context, tenantID uuid.UUID, accountID uuid.UUID, scope *repository.AccountScope, id uuid.UUID) (*repository.NotificationRecord, error) {
	r.markReadID = id
	return r.readRecord, nil
}

func (r *fakeNotificationRepository) MarkAllReadVisible(ctx context.Context, tenantID uuid.UUID, accountID uuid.UUID, scope *repository.AccountScope) (int, error) {
	r.markAllCalled = true
	return r.markAllCount, nil
}

func timePtr(value time.Time) *time.Time {
	return &value
}
```

- [ ] **Step 2: Run handler tests and verify RED**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/api/handler -run 'NotificationHandler'
```

Expected: FAIL because `NewNotificationHandler` and DTOs do not exist.

- [ ] **Step 3: Add notification response DTO**

In `internal/api/handler/response.go`, add:

```go
type notificationResponse struct {
	ID          string         `json:"id"`
	TenantID    string         `json:"tenant_id"`
	AccountID   *string        `json:"account_id"`
	AlertID     *string        `json:"alert_id"`
	RuleID      *string        `json:"rule_id"`
	Channel     string         `json:"channel"`
	Status      string         `json:"status"`
	Title       string         `json:"title"`
	Body        string         `json:"body"`
	Payload     map[string]any `json:"payload"`
	CreatedAt   time.Time      `json:"created_at"`
	DeliveredAt *time.Time     `json:"delivered_at"`
	ReadAt      *time.Time     `json:"read_at"`
}

func newNotificationResponse(record *repository.NotificationRecord) notificationResponse {
	return notificationResponse{
		ID:          record.ID.String(),
		TenantID:    record.TenantID.String(),
		AccountID:   uuidPtrString(record.AccountID),
		AlertID:     uuidPtrString(record.AlertID),
		RuleID:      uuidPtrString(record.RuleID),
		Channel:     record.Channel,
		Status:      record.Status,
		Title:       record.Title,
		Body:        record.Body,
		Payload:     record.Payload,
		CreatedAt:   record.CreatedAt,
		DeliveredAt: record.DeliveredAt,
		ReadAt:      record.ReadAt,
	}
}

func newNotificationResponses(records []*repository.NotificationRecord) []notificationResponse {
	out := make([]notificationResponse, 0, len(records))
	for _, record := range records {
		out = append(out, newNotificationResponse(record))
	}
	return out
}
```

If `uuidPtrString` is missing, add:

```go
func uuidPtrString(value *uuid.UUID) *string {
	if value == nil {
		return nil
	}
	text := value.String()
	return &text
}
```

- [ ] **Step 4: Implement handler**

Create `internal/api/handler/notification.go`:

```go
package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type NotificationHandler struct {
	repos *repository.Repositories
	msgs  *auth.MessageStore
}

func NewNotificationHandler(repos *repository.Repositories, msgs *auth.MessageStore) *NotificationHandler {
	return &NotificationHandler{repos: repos, msgs: msgs}
}

func (h *NotificationHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, accountID, scope, ok := h.resolveScope(w, r)
	if !ok {
		return
	}
	filter := repository.NotificationListFilter{Limit: 50}
	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		limit, err := strconv.Atoi(rawLimit)
		if err != nil {
			middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid limit")
			return
		}
		filter.Limit = limit
	}
	if status := r.URL.Query().Get("status"); status != "" {
		filter.Status = &status
	}
	records, err := h.repos.Notifications.ListVisible(r.Context(), tenantID, accountID, scope, filter)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list notifications")
		return
	}
	middleware.JSON(w, http.StatusOK, newNotificationResponses(records))
}

func (h *NotificationHandler) UnreadCount(w http.ResponseWriter, r *http.Request) {
	tenantID, accountID, scope, ok := h.resolveScope(w, r)
	if !ok {
		return
	}
	count, err := h.repos.Notifications.UnreadCountVisible(r.Context(), tenantID, accountID, scope)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to count notifications")
		return
	}
	middleware.JSON(w, http.StatusOK, map[string]int{"unread_count": count})
}

func (h *NotificationHandler) MarkRead(w http.ResponseWriter, r *http.Request) {
	tenantID, accountID, scope, ok := h.resolveScope(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid notification ID")
		return
	}
	record, err := h.repos.Notifications.MarkReadVisible(r.Context(), tenantID, accountID, scope, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Notification not found")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to mark notification read")
		return
	}
	middleware.JSON(w, http.StatusOK, newNotificationResponse(record))
}

func (h *NotificationHandler) MarkAllRead(w http.ResponseWriter, r *http.Request) {
	tenantID, accountID, scope, ok := h.resolveScope(w, r)
	if !ok {
		return
	}
	count, err := h.repos.Notifications.MarkAllReadVisible(r.Context(), tenantID, accountID, scope)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to mark notifications read")
		return
	}
	middleware.JSON(w, http.StatusOK, map[string]int{"updated_count": count})
}

func (h *NotificationHandler) resolveScope(w http.ResponseWriter, r *http.Request) (uuid.UUID, uuid.UUID, *repository.AccountScope, bool) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return uuid.Nil, uuid.Nil, nil, false
	}
	accountID, err := uuid.Parse(claims.UserID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid account ID")
		return uuid.Nil, uuid.Nil, nil, false
	}
	scope, ok := resolveHandlerAccountScope(w, r, h.repos, tenantID, claims.UserID)
	return tenantID, accountID, scope, ok
}
```

- [ ] **Step 5: Wire router**

In `internal/api/router/router.go`, add near alert routes:

```go
notificationH := handler.NewNotificationHandler(deps.Repos, deps.Msgs)
r.Route("/notifications", func(r chi.Router) {
	r.With(auth.RequirePermission("alert:read")).
		Get("/", notificationH.List)
	r.With(auth.RequirePermission("alert:read")).
		Get("/unread-count", notificationH.UnreadCount)
	r.With(auth.RequirePermission("alert:read")).
		Patch("/read-all", notificationH.MarkAllRead)
	r.With(auth.RequirePermission("alert:read")).
		Patch("/{id}/read", notificationH.MarkRead)
})
```

Important route order: `/read-all` must be before `/{id}/read`.

- [ ] **Step 6: Run handler tests and verify GREEN**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/api/handler -run 'NotificationHandler'
```

Expected: PASS.

- [ ] **Step 7: Run focused backend tests**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository ./internal/api/handler ./internal/service/alert -run 'Notification|AlertRepositoryCreateMaterializes|Engine'
```

Expected: PASS.

- [ ] **Step 8: Commit Task 4.3**

Run:

```bash
git add internal/api/handler/notification.go internal/api/handler/notification_test.go internal/api/handler/response.go internal/api/router/router.go
git commit -m "feat: add notification API"
```

## Task 4.4: Web Notification Center

**Files:**
- Modify: `web/src/types/index.ts`
- Modify: `web/src/api/client.ts`
- Create: `web/src/pages/Notifications.tsx`
- Create: `web/src/test/pages/Notifications.test.tsx`
- Modify: `web/src/components/Layout.tsx`
- Modify: `web/src/test/components/Layout.test.tsx`
- Modify: `web/src/App.tsx`
- Modify: `web/src/i18n/index.ts`
- Modify: `web/src/App.css`

- [ ] **Step 1: Add failing page tests**

Create `web/src/test/pages/Notifications.test.tsx`:

```tsx
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { renderWithProviders } from '../utils'

vi.mock('../../api/client', () => ({
  getNotifications: vi.fn(),
  markNotificationRead: vi.fn(),
  markAllNotificationsRead: vi.fn(),
}))

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string) => key,
    i18n: { language: 'en', changeLanguage: vi.fn() },
  }),
}))

import Notifications from '../../pages/Notifications'
import { getNotifications, markAllNotificationsRead, markNotificationRead } from '../../api/client'

const records = [
  {
    id: 'notification-1',
    tenant_id: 'tenant-1',
    account_id: null,
    alert_id: 'alert-1',
    rule_id: 'rule-1',
    channel: 'web',
    status: 'pending',
    title: 'Overspeed',
    body: 'Speed alert',
    payload: { web_sound: true, severity: 'warning' },
    created_at: '2026-07-10T08:00:00Z',
    delivered_at: null,
    read_at: null,
  },
]

describe('Notifications', () => {
  beforeEach(() => {
    vi.mocked(getNotifications).mockResolvedValue(records)
    vi.mocked(markNotificationRead).mockResolvedValue({ ...records[0], status: 'read', read_at: '2026-07-10T08:05:00Z' })
    vi.mocked(markAllNotificationsRead).mockResolvedValue({ updated_count: 1 })
    localStorage.setItem('access_token', 'fake-token')
    localStorage.setItem('user', JSON.stringify({
      id: '1', username: 'admin', display_name: 'Admin', roles: ['admin'], permissions: [],
    }))
  })

  afterEach(() => {
    vi.clearAllMocks()
  })

  it('renders notifications and alert link', async () => {
    renderWithProviders(<Notifications />)

    expect(screen.getByText('notification.title')).toBeInTheDocument()
    await waitFor(() => expect(getNotifications).toHaveBeenCalled())
    expect(screen.getByText('Overspeed')).toBeInTheDocument()
    expect(screen.getByText('Speed alert')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'notification.view_alert' })).toHaveAttribute('href', '/alerts?alert_id=alert-1')
  })

  it('marks one notification as read and refreshes', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Notifications />)

    await screen.findByText('Overspeed')
    await user.click(screen.getByRole('button', { name: 'notification.mark_read' }))

    expect(markNotificationRead).toHaveBeenCalledWith('notification-1')
    await waitFor(() => expect(getNotifications).toHaveBeenCalledTimes(2))
  })

  it('marks all notifications as read and refreshes', async () => {
    const user = userEvent.setup()
    renderWithProviders(<Notifications />)

    await screen.findByText('Overspeed')
    await user.click(screen.getByRole('button', { name: 'notification.mark_all_read' }))

    expect(markAllNotificationsRead).toHaveBeenCalled()
    await waitFor(() => expect(getNotifications).toHaveBeenCalledTimes(2))
  })
})
```

- [ ] **Step 2: Run page tests and verify RED**

Run:

```bash
cd web && npm run test:unit -- src/test/pages/Notifications.test.tsx
```

Expected: FAIL because page/API types do not exist.

- [ ] **Step 3: Add Web types and API client methods**

Modify `web/src/types/index.ts`:

```ts
export interface NotificationRecord {
  id: string
  tenant_id: string
  account_id?: string | null
  alert_id?: string | null
  rule_id?: string | null
  channel: 'web' | 'email' | 'sms'
  status: 'pending' | 'delivered' | 'read' | 'skipped' | 'failed'
  title: string
  body?: string
  payload: Record<string, any>
  created_at: string
  delivered_at?: string | null
  read_at?: string | null
}

export interface NotificationUnreadCount {
  unread_count: number
}

export interface NotificationMarkAllResult {
  updated_count: number
}
```

Modify `web/src/api/client.ts` imports and add:

```ts
export function getNotifications(params?: { status?: string; limit?: number }) {
  return api.get<any, { data: { data: NotificationRecord[] } }>('/notifications', { params }).then(r => r.data.data)
}
export function getUnreadNotificationCount() {
  return api.get<any, { data: { data: NotificationUnreadCount } }>('/notifications/unread-count').then(r => r.data.data)
}
export function markNotificationRead(id: string) {
  return api.patch<any, { data: { data: NotificationRecord } }>(`/notifications/${id}/read`).then(r => r.data.data)
}
export function markAllNotificationsRead() {
  return api.patch<any, { data: { data: NotificationMarkAllResult } }>('/notifications/read-all').then(r => r.data.data)
}
```

- [ ] **Step 4: Implement Notifications page**

Create `web/src/pages/Notifications.tsx`:

```tsx
import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { getNotifications, markAllNotificationsRead, markNotificationRead } from '../api/client'
import type { NotificationRecord } from '../types'

function formatNotificationTime(value: string) {
  return new Date(value).toLocaleString()
}

export default function Notifications() {
  const { t } = useTranslation()
  const [records, setRecords] = useState<NotificationRecord[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const load = () => {
    setLoading(true)
    setError('')
    getNotifications({ limit: 50 })
      .then(res => setRecords(Array.isArray(res) ? res : []))
      .catch(() => {
        setRecords([])
        setError(t('common.error'))
      })
      .finally(() => setLoading(false))
  }

  useEffect(() => {
    load()
  }, [])

  const handleMarkRead = async (record: NotificationRecord) => {
    await markNotificationRead(record.id)
    load()
  }

  const handleMarkAllRead = async () => {
    await markAllNotificationsRead()
    load()
  }

  return (
    <div className="page">
      <div className="page-header">
        <h2>{t('notification.title')}</h2>
        <button className="btn-primary" onClick={handleMarkAllRead} disabled={records.length === 0}>
          {t('notification.mark_all_read')}
        </button>
      </div>

      {loading && <div className="empty-state">{t('common.loading')}</div>}
      {error && <div className="error-text">{error}</div>}
      {!loading && records.length === 0 && <div className="empty-state">{t('notification.no_data')}</div>}

      {!loading && records.length > 0 && (
        <div className="notification-list">
          {records.map(record => (
            <article className={`notification-item ${record.status !== 'read' ? 'unread' : ''}`} key={record.id}>
              <div className="notification-main">
                <div className="notification-title-row">
                  <h3>{record.title}</h3>
                  <span className={`badge badge-${record.payload?.severity || 'info'}`}>{record.channel}</span>
                </div>
                <p>{record.body || '-'}</p>
                <div className="notification-meta">
                  <span>{record.status}</span>
                  <span>{formatNotificationTime(record.created_at)}</span>
                  {record.payload?.web_sound && <span>{t('notification.web_sound')}</span>}
                </div>
              </div>
              <div className="notification-actions">
                {record.alert_id && <Link className="text-link" to={`/alerts?alert_id=${record.alert_id}`}>{t('notification.view_alert')}</Link>}
                {record.status !== 'read' && (
                  <button className="btn-secondary" onClick={() => handleMarkRead(record)}>
                    {t('notification.mark_read')}
                  </button>
                )}
              </div>
            </article>
          ))}
        </div>
      )}
    </div>
  )
}
```

- [ ] **Step 5: Add route, nav badge, i18n, and CSS**

Modify `web/src/App.tsx`:

```tsx
import Notifications from './pages/Notifications'
```

Add route:

```tsx
<Route path="/notifications" element={<Notifications />} />
```

Modify `web/src/components/Layout.tsx`:

```tsx
import { useEffect, useState } from 'react'
import { getUnreadNotificationCount } from '../api/client'
```

Inside component:

```tsx
const [unreadNotifications, setUnreadNotifications] = useState(0)

useEffect(() => {
  let cancelled = false
  const loadUnread = () => {
    getUnreadNotificationCount()
      .then(res => {
        if (!cancelled) setUnreadNotifications(res.unread_count || 0)
      })
      .catch(() => {
        if (!cancelled) setUnreadNotifications(0)
      })
  }
  loadUnread()
  const timer = window.setInterval(loadUnread, 30000)
  return () => {
    cancelled = true
    window.clearInterval(timer)
  }
}, [])
```

Add nav item:

```tsx
{ to: '/notifications', label: t('nav.notifications'), icon: '◉', badge: unreadNotifications },
```

Render badge in nav:

```tsx
{item.label}
{Boolean(item.badge) && <span className="nav-badge">{item.badge}</span>}
```

Modify `web/src/i18n/index.ts`:

```ts
nav: {
  map: 'Map', devices: 'Devices', vehicles: 'Vehicles', fleets: 'Fleets',
  alerts: 'Alerts', alert_rules: 'Alert Rules', geofences: 'Geofences',
  unknown_devices: 'Unknown Devices', tracks: 'Track History',
  map_settings: 'Map Settings', notifications: 'Notifications', users: 'Users'
}
notification: {
  title: 'Notifications', mark_all_read: 'Mark All Read', mark_read: 'Mark Read',
  view_alert: 'View Alert', no_data: 'No notifications', web_sound: 'Sound reminder'
}
```

Chinese:

```ts
nav: {
  map: '地图', devices: '设备', vehicles: '车辆', fleets: '车队',
  alerts: '告警', alert_rules: '告警规则', geofences: '围栏',
  unknown_devices: '未知设备', tracks: '历史轨迹',
  map_settings: '地图设置', notifications: '通知', users: '用户'
}
notification: {
  title: '通知中心', mark_all_read: '全部标为已读', mark_read: '标为已读',
  view_alert: '查看告警', no_data: '暂无通知', web_sound: '声音提醒'
}
```

Modify `web/src/App.css`:

```css
.nav-badge {
  margin-left: auto;
  min-width: 18px;
  height: 18px;
  border-radius: 999px;
  background: #dc2626;
  color: #fff;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 0.7rem;
  font-weight: 700;
}
.notification-list { display: grid; gap: 0.75rem; }
.notification-item {
  background: #fff;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  padding: 1rem;
  display: flex;
  justify-content: space-between;
  gap: 1rem;
}
.notification-item.unread { border-left: 4px solid #2563eb; }
.notification-main { min-width: 0; }
.notification-title-row { display: flex; align-items: center; gap: 0.5rem; flex-wrap: wrap; }
.notification-title-row h3 { margin: 0; font-size: 1rem; color: #111827; }
.notification-main p { color: #4b5563; margin: 0.4rem 0; overflow-wrap: anywhere; }
.notification-meta { display: flex; flex-wrap: wrap; gap: 0.5rem; color: #6b7280; font-size: 0.8rem; }
.notification-actions { display: flex; align-items: center; gap: 0.5rem; flex-wrap: wrap; justify-content: flex-end; }
```

- [ ] **Step 6: Update Layout tests**

Modify `web/src/test/components/Layout.test.tsx` mock API:

```tsx
vi.mock('../../api/client', () => ({
  getUnreadNotificationCount: vi.fn().mockResolvedValue({ unread_count: 2 }),
}))
```

If the existing test file does not mock API client, add import:

```tsx
import { vi } from 'vitest'
```

Add route in `renderLayout`:

```tsx
<Route path="/notifications" element={<div>Notifications Page</div>} />
```

Add assertion:

```tsx
expect(screen.getByText('nav.notifications')).toBeInTheDocument()
expect(await screen.findByText('2')).toBeInTheDocument()
```

- [ ] **Step 7: Run Web tests and verify GREEN**

Run:

```bash
cd web && npm run test:unit -- src/test/pages/Notifications.test.tsx src/test/components/Layout.test.tsx
```

Expected: PASS.

- [ ] **Step 8: Run Web build**

Run:

```bash
cd web && npm run build
```

Expected: PASS, allowing the existing Vite chunk size warning.

- [ ] **Step 9: Commit Task 4.4**

Run:

```bash
git add web/src/types/index.ts web/src/api/client.ts web/src/pages/Notifications.tsx web/src/test/pages/Notifications.test.tsx web/src/components/Layout.tsx web/src/test/components/Layout.test.tsx web/src/App.tsx web/src/i18n/index.ts web/src/App.css
git commit -m "feat: add notification center UI"
```

## Task 4.5: Demo Seed, E2E, And Final Verification

**Files:**
- Modify: `migrations/000017_demo_seed_v2.up.sql`
- Modify: `migrations/000017_demo_seed_v2.down.sql` only if seeded rows need explicit cleanup beyond tenant cascade.
- Create: `web/e2e/11-notifications.spec.ts`

- [ ] **Step 1: Seed demo notification data**

In `migrations/000017_demo_seed_v2.up.sql`, append after demo alert/rule seed data:

```sql
INSERT INTO notification_records (
    tenant_id,
    alert_id,
    rule_id,
    channel,
    status,
    title,
    body,
    payload,
    created_at
)
SELECT
    alert.tenant_id,
    alert.id,
    alert.rule_id,
    'web',
    'pending',
    alert.title,
    COALESCE(alert.description, ''),
    jsonb_build_object(
        'alert_type', alert.type,
        'severity', alert.severity,
        'web_sound', true,
        'source', 'demo_seed_v2'
    ),
    NOW()
FROM alerts alert
WHERE alert.type = 'overspeed'
  AND NOT EXISTS (
      SELECT 1
      FROM notification_records notification
      WHERE notification.tenant_id = alert.tenant_id
        AND notification.alert_id = alert.id
        AND notification.channel = 'web'
        AND notification.payload->>'source' = 'demo_seed_v2'
  )
LIMIT 1;
```

In `migrations/000017_demo_seed_v2.down.sql`, add this before deleting demo alerts:

```sql
DELETE FROM notification_records
WHERE payload->>'source' = 'demo_seed_v2';
```

- [ ] **Step 2: Add E2E notification smoke**

Create `web/e2e/11-notifications.spec.ts`:

```ts
import { test, expect } from '@playwright/test'
import { apiGet } from './helpers'

test.beforeEach(async ({ page }) => {
  await page.goto('/login')
  await page.fill('input[type="text"]', 'admin')
  await page.fill('input[type="password"]', 'admin123')
  await page.click('button[type="submit"]')
  await page.waitForURL('/')
})

test('admin can view and mark notifications read', async ({ page }) => {
  const countResponse = await apiGet(page, '/api/notifications/unread-count')
  expect(countResponse.ok()).toBeTruthy()

  await page.click('a[href="/notifications"]')
  await expect(page).toHaveURL('/notifications')
  await expect(page.getByRole('heading', { name: /Notifications|通知中心/ })).toBeVisible()

  const empty = page.getByText(/No notifications|暂无通知/)
  const item = page.locator('.notification-item').first()
  await expect(empty.or(item)).toBeVisible()

  if (await item.isVisible()) {
    await expect(item).toContainText(/Overspeed|超速|alert|告警/i)
    const markRead = page.getByRole('button', { name: /Mark Read|标为已读/ }).first()
    if (await markRead.isVisible()) {
      await markRead.click()
    }
  }
})
```

- [ ] **Step 3: Run backend tests**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository ./internal/api/handler ./internal/service/alert -run 'Notification|AlertRepositoryCreateMaterializes|Engine'
```

Expected: PASS.

- [ ] **Step 4: Run Web targeted tests**

Run:

```bash
cd web && npm run test:unit -- src/test/pages/Notifications.test.tsx src/test/components/Layout.test.tsx
```

Expected: PASS.

- [ ] **Step 5: Run Web build**

Run:

```bash
cd web && npm run build
```

Expected: PASS, allowing existing Vite chunk size warning.

- [ ] **Step 6: Rebuild Docker demo and run E2E**

Run:

```bash
docker compose -f deploy/docker-compose.yml --profile demo up -d --build
cd web && npm run test:e2e -- 11-notifications.spec.ts
```

Expected: PASS.

- [ ] **Step 7: Run migration smoke**

Run the migrations against a disposable database container:

```bash
docker run --rm --name openfms-notification-migration-pg16 -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=openfms_notification_test -p 55444:5432 -d postgis/postgis:16-3.4
```

Then apply migrations with the existing psql loop pattern:

```bash
/bin/zsh -lc "for f in migrations/*.up.sql; do printf 'Running %s\n' \"$f\"; docker exec -i openfms-notification-migration-pg16 psql -U postgres -d openfms_notification_test -v ON_ERROR_STOP=1 < \"$f\"; done"
```

Expected: all migrations apply without SQL errors.

Stop the disposable database:

```bash
docker stop openfms-notification-migration-pg16
```

- [ ] **Step 8: Commit Task 4.5**

Run:

```bash
git add migrations/000017_demo_seed_v2.up.sql migrations/000017_demo_seed_v2.down.sql web/e2e/11-notifications.spec.ts
git commit -m "test: cover notification runtime e2e"
```

## Task 4.6: Task 4 Final Checkpoint

**Files:**
- No new files unless verification reveals necessary fixes.

- [ ] **Step 1: Full focused verification**

Run:

```bash
docker run --rm -v /Users/honsen/Documents/works/openfms-v2:/workspace -w /workspace golang:1.26 go test ./internal/service/repository ./internal/api/handler ./internal/service/alert -run 'Notification|AlertRepositoryCreateMaterializes|Engine'
cd web && npm run test:unit -- src/test/pages/Notifications.test.tsx src/test/components/Layout.test.tsx
cd web && npm run build
cd web && npm run test:e2e -- 11-notifications.spec.ts
```

Expected: all pass.

- [ ] **Step 2: Check git status**

Run:

```bash
git status --short --branch
git log --oneline -8
```

Expected: branch `codex/product-runtime-v1.3`; clean worktree; recent Task 4 commits present.

- [ ] **Step 3: Do not push**

Stop after local commits. Remote push only happens when the user explicitly asks.

## Self-Review

- Task 4.1 covers schema and repository primitives.
- Task 4.2 covers alert lifecycle integration without external delivery services.
- Task 4.3 covers notification API endpoints from the v1.3 contract.
- Task 4.4 covers Web notification center, unread count, and read actions.
- Task 4.5 covers demo data, E2E, Docker verification.
- Task 4.6 gives a final local checkpoint before v1.3 status work.
- Email/SMS remain recorded intent only; no SMTP/SMS gateway is introduced.
- WebSocket delivery remains deferred; Web uses polling.
- Marking notifications read does not mutate alert lifecycle state.
