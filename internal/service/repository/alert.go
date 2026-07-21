package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Alert struct {
	ID             uuid.UUID
	TenantUUID     uuid.UUID
	AssetID        *uuid.UUID
	DeviceUUID     *uuid.UUID
	RuleID         *uuid.UUID
	EventID        *uuid.UUID
	DeviceID       string
	Type           string
	Severity       string
	Detail         string
	Ts             time.Time
	Status         string
	Fingerprint    string
	Title          string
	Acknowledged   bool
	AcknowledgedBy *uuid.UUID
	AcknowledgedAt *time.Time
	Metadata       json.RawMessage
	TenantID       string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type AlertRule struct {
	ID                 uuid.UUID
	TenantUUID         uuid.UUID
	Code               string
	Name               string
	Type               string
	Severity           string
	Enabled            bool
	Condition          json.RawMessage
	Schedule           json.RawMessage
	DedupWindowSeconds int
	Metadata           json.RawMessage
	TenantID           string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

type AlertRuleInput struct {
	Code               *string
	Name               string
	Type               string
	Severity           string
	Enabled            *bool
	Condition          json.RawMessage
	Schedule           json.RawMessage
	DedupWindowSeconds *int
	Metadata           json.RawMessage
}

type AlertRuleListFilter struct {
	Keyword  string
	Type     string
	Severity string
	Enabled  *bool
	Sort     string
	Page     PageRequest
}

type AlertListFilter struct {
	OrganizationID *uuid.UUID
	Keyword        string
	Status         string
	Severity       string
	Type           string
	AssetID        *uuid.UUID
	DeviceID       *string
	Sort           string
	Page           PageRequest
}

type AlertListItem struct {
	Alert
	AssetName  string
	AssetCode  string
	DeviceName string
	RuleName   string
	LastSeenAt time.Time
}

type AlertDetail struct {
	Alert         *Alert
	Asset         *AlertAssetContext
	Device        *AlertDeviceContext
	Rule          *AlertRuleContext
	Event         *AlertEventContext
	MediaHints    []AlertMediaHint
	MediaEvidence []*MediaObject
	AssetRuntime  *RuntimeSummary
	DeviceRuntime *RuntimeSummary
}

type AlertAssetContext struct {
	ID        uuid.UUID
	Code      string
	Name      string
	AssetType string
	OrgID     *uuid.UUID
	OrgName   string
}

type AlertDeviceContext struct {
	ID         uuid.UUID
	Name       string
	DeviceType string
	Protocol   string
	ModelCode  string
}

type AlertRuleContext struct {
	ID       uuid.UUID
	Name     string
	Type     string
	Severity string
}

type AlertEventContext struct {
	ID        uuid.UUID
	EventType string
	Ts        time.Time
}

type AlertMediaHint struct {
	MediaType string
	ChannelNo string
	Status    string
}

type AlertTimelineEvent struct {
	ID               uuid.UUID
	TenantID         uuid.UUID
	AlertID          uuid.UUID
	EventType        string
	ActorAccountID   *uuid.UUID
	ActorDisplayName string
	OccurredAt       time.Time
	Payload          json.RawMessage
}

type AlertRepository interface {
	Create(ctx context.Context, a *Alert) error
	GetByID(ctx context.Context, id uuid.UUID) (*Alert, error)
	GetByIDScoped(ctx context.Context, id uuid.UUID, scope *AccountScope) (*Alert, error)
	List(ctx context.Context, tenantID string, deviceID *string, acknowledged *bool) ([]*Alert, error)
	ListScoped(ctx context.Context, tenantID string, deviceID *string, acknowledged *bool, scope *AccountScope) ([]*Alert, error)
	ListWorkspace(ctx context.Context, tenantID string, filter AlertListFilter, scope *AccountScope) (*PagedResult[*AlertListItem], error)
	GetDetailScoped(ctx context.Context, id uuid.UUID, scope *AccountScope) (*AlertDetail, error)
	ListEventsScoped(ctx context.Context, id uuid.UUID, scope *AccountScope) ([]*AlertTimelineEvent, error)
	Acknowledge(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
	Comment(ctx context.Context, id uuid.UUID, userID uuid.UUID, comment string) (*AlertTimelineEvent, error)
	Close(ctx context.Context, id uuid.UUID, userID uuid.UUID, comment string) (*Alert, error)
	ListRules(ctx context.Context, tenantID string) ([]*AlertRule, error)
	ListRulesWorkspace(ctx context.Context, tenantID string, filter AlertRuleListFilter) (*PagedResult[*AlertRule], error)
	CreateRule(ctx context.Context, tenantID string, input AlertRuleInput) (*AlertRule, error)
	UpdateRule(ctx context.Context, tenantID string, id string, input AlertRuleInput) (*AlertRule, error)
}

type pgAlertRepository struct {
	db    *sql.DB
	media MediaRepository
}

func NewAlertRepository(db *sql.DB) AlertRepository {
	return &pgAlertRepository{db: db, media: NewMediaRepository(db)}
}

func (r *pgAlertRepository) Create(ctx context.Context, a *Alert) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	tenantID, err := r.resolveAlertTenantID(ctx, a.TenantID)
	if err != nil {
		return err
	}
	deviceID, err := r.resolveAlertDeviceID(ctx, tenantID, a)
	if err != nil {
		return err
	}
	if a.Severity == "" {
		a.Severity = "warning"
	}
	if a.Status == "" {
		a.Status = "active"
	}
	if a.Ts.IsZero() {
		a.Ts = time.Now().UTC()
	}
	if a.AssetID == nil && deviceID != nil {
		if bound, err := NewDeviceRepository(r.db).GetBoundAsset(ctx, tenantID, *deviceID, a.Ts); err == nil && bound != nil {
			a.AssetID = &bound.ID
		} else if err != nil && !errors.Is(err, ErrNotFound) {
			return fmt.Errorf("resolve alert asset binding: %w", err)
		}
	}
	if a.Title == "" {
		a.Title = alertTitle(a.Type)
	}
	if a.Fingerprint == "" {
		a.Fingerprint = fmt.Sprintf("%s:%s:%s", tenantID, firstAlertString(deviceID, a.DeviceID), a.Type)
	}
	a.CreatedAt = time.Now().UTC()
	a.UpdatedAt = a.CreatedAt
	if len(a.Metadata) == 0 {
		a.Metadata = json.RawMessage(`{}`)
	}

	var existingID uuid.UUID
	err = r.db.QueryRowContext(ctx, `
		SELECT id
		FROM alerts
		WHERE tenant_id = $1
		  AND fingerprint = $2
		  AND status IN ('active', 'acknowledged')
		ORDER BY last_seen_at DESC
		LIMIT 1`, tenantID, a.Fingerprint).Scan(&existingID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("find existing alert fingerprint: %w", err)
	}
	if existingID != uuid.Nil {
		_, err = r.db.ExecContext(ctx, `
			UPDATE alerts
			SET asset_id = COALESCE($2, asset_id),
			    device_id = COALESCE($3, device_id),
			    event_id = COALESCE($4, event_id),
			    severity = $5,
			    title = $6,
			    description = NULLIF($7, ''),
			    last_seen_at = $8,
			    updated_at = $9,
			    metadata = COALESCE(alerts.metadata, '{}'::jsonb) || $10::jsonb
			WHERE tenant_id = $1 AND id = $11`,
			tenantID,
			a.AssetID,
			deviceID,
			a.EventID,
			a.Severity,
			a.Title,
			a.Detail,
			a.Ts,
			a.UpdatedAt,
			string(a.Metadata),
			existingID,
		)
		if err != nil {
			return fmt.Errorf("update existing alert fingerprint: %w", err)
		}
		a.ID = existingID
		a.TenantUUID = tenantID
		a.TenantID = tenantID.String()
		a.DeviceUUID = deviceID
		if deviceID != nil {
			a.DeviceID = deviceID.String()
		}
		a.Acknowledged = a.Status == "acknowledged"
		return r.materializeAlertNotifications(ctx, a)
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO alerts (
			id, tenant_id, asset_id, device_id, rule_id, event_id, type, severity, status,
			fingerprint, title, description, triggered_at, last_seen_at,
			acknowledged_at, acknowledged_by, metadata, created_at, updated_at
		)
		VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9,
			$10, $11, NULLIF($12, ''), $13, $13,
			$14, $15, $16::jsonb, $17, $18
		)
		ON CONFLICT (id) DO UPDATE
		SET asset_id = EXCLUDED.asset_id,
		    device_id = EXCLUDED.device_id,
		    rule_id = EXCLUDED.rule_id,
		    event_id = EXCLUDED.event_id,
		    type = EXCLUDED.type,
		    severity = EXCLUDED.severity,
		    status = EXCLUDED.status,
		    fingerprint = EXCLUDED.fingerprint,
		    title = EXCLUDED.title,
		    description = EXCLUDED.description,
		    last_seen_at = EXCLUDED.last_seen_at,
		    metadata = COALESCE(alerts.metadata, '{}'::jsonb) || EXCLUDED.metadata,
		    updated_at = EXCLUDED.updated_at`,
		a.ID,
		tenantID,
		a.AssetID,
		deviceID,
		a.RuleID,
		a.EventID,
		a.Type,
		a.Severity,
		a.Status,
		a.Fingerprint,
		a.Title,
		a.Detail,
		a.Ts,
		a.AcknowledgedAt,
		a.AcknowledgedBy,
		string(a.Metadata),
		a.CreatedAt,
		a.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert alert: %w", err)
	}
	a.TenantUUID = tenantID
	a.TenantID = tenantID.String()
	a.DeviceUUID = deviceID
	if deviceID != nil {
		a.DeviceID = deviceID.String()
	}
	a.Acknowledged = a.Status == "acknowledged"
	if err := r.materializeAlertNotifications(ctx, a); err != nil {
		return err
	}
	return nil
}

func (r *pgAlertRepository) GetByID(ctx context.Context, id uuid.UUID) (*Alert, error) {
	a, err := r.scanAlert(ctx, alertSelect()+` WHERE alert.id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("get alert by id: %w", err)
	}
	return a, nil
}

func (r *pgAlertRepository) GetByIDScoped(ctx context.Context, id uuid.UUID, scope *AccountScope) (*Alert, error) {
	if !scope.HasBusinessScope() {
		return nil, ErrNotFound
	}
	a, err := r.scanAlert(ctx, alertSelect()+` WHERE alert.id = $1 AND alert.tenant_id = $2`, id, scope.TenantID)
	if err != nil {
		return nil, fmt.Errorf("get scoped alert by id: %w", err)
	}
	if scope.HasTenantScope {
		return a, nil
	}
	if visible, err := r.alertVisibleToScope(ctx, a, scope); err != nil {
		return nil, err
	} else if !visible {
		return nil, ErrNotFound
	}
	return a, nil
}

func (r *pgAlertRepository) List(ctx context.Context, tenantID string, deviceID *string, acknowledged *bool) ([]*Alert, error) {
	resolvedTenantID, err := r.resolveAlertTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	query := alertSelect() + ` WHERE alert.tenant_id = $1`
	args := []any{resolvedTenantID}
	argIdx := 2

	if deviceID != nil {
		if parsed, err := uuid.Parse(*deviceID); err == nil {
			query += fmt.Sprintf(` AND alert.device_id = $%d`, argIdx)
			args = append(args, parsed)
		} else {
			query += fmt.Sprintf(` AND alert.metadata ->> 'observed_device_id' = $%d`, argIdx)
			args = append(args, *deviceID)
		}
		argIdx++
	}
	if acknowledged != nil {
		if *acknowledged {
			query += ` AND alert.status = 'acknowledged'`
		} else {
			query += ` AND alert.status <> 'acknowledged'`
		}
		argIdx++
	}
	query += ` ORDER BY alert.triggered_at DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list alerts: %w", err)
	}
	defer rows.Close()

	var alerts []*Alert
	for rows.Next() {
		a, err := scanAlertRow(rows)
		if err != nil {
			return nil, err
		}
		alerts = append(alerts, a)
	}
	return alerts, rows.Err()
}

func (r *pgAlertRepository) ListScoped(ctx context.Context, tenantID string, deviceID *string, acknowledged *bool, scope *AccountScope) ([]*Alert, error) {
	if !scope.HasBusinessScope() {
		return []*Alert{}, nil
	}
	resolvedTenantID, err := r.resolveAlertTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if scope.TenantID != uuid.Nil && scope.TenantID != resolvedTenantID {
		return []*Alert{}, nil
	}
	if scope.HasTenantScope {
		return r.List(ctx, tenantID, deviceID, acknowledged)
	}

	query := alertSelect() + ` WHERE alert.tenant_id = $1`
	args := []any{resolvedTenantID}
	argIdx := 2

	if deviceID != nil {
		if parsed, err := uuid.Parse(*deviceID); err == nil {
			query += fmt.Sprintf(` AND alert.device_id = $%d`, argIdx)
			args = append(args, parsed)
		} else {
			query += fmt.Sprintf(` AND alert.metadata ->> 'observed_device_id' = $%d`, argIdx)
			args = append(args, *deviceID)
		}
		argIdx++
	}
	if acknowledged != nil {
		if *acknowledged {
			query += ` AND alert.status = 'acknowledged'`
		} else {
			query += ` AND alert.status <> 'acknowledged'`
		}
	}

	scopeSQL, ok := alertScopeCondition(scope, &args)
	if !ok {
		return []*Alert{}, nil
	}
	query += ` AND (` + scopeSQL + `)`
	query += ` ORDER BY alert.triggered_at DESC`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list scoped alerts: %w", err)
	}
	defer rows.Close()

	var alerts []*Alert
	for rows.Next() {
		a, err := scanAlertRow(rows)
		if err != nil {
			return nil, err
		}
		alerts = append(alerts, a)
	}
	return alerts, rows.Err()
}

func (r *pgAlertRepository) ListWorkspace(ctx context.Context, tenantID string, filter AlertListFilter, scope *AccountScope) (*PagedResult[*AlertListItem], error) {
	page := filter.Page.Normalize()
	if scope == nil || !scope.HasBusinessScope() {
		return &PagedResult[*AlertListItem]{Items: []*AlertListItem{}, Pagination: NewPagination(page, 0)}, nil
	}
	resolvedTenantID, err := r.resolveAlertTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	if scope.TenantID != uuid.Nil && scope.TenantID != resolvedTenantID {
		return &PagedResult[*AlertListItem]{Items: []*AlertListItem{}, Pagination: NewPagination(page, 0)}, nil
	}

	where, args, visible, err := buildAlertListWhere(resolvedTenantID, filter, scope)
	if err != nil {
		return nil, err
	}
	if !visible {
		return &PagedResult[*AlertListItem]{Items: []*AlertListItem{}, Pagination: NewPagination(page, 0)}, nil
	}
	sortExpr, err := alertListSortExpression(filter.Sort)
	if err != nil {
		return nil, err
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM alerts alert `+alertListJoins()+where, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count workspace alerts: %w", err)
	}

	args = append(args, page.PageSize, page.Offset())
	rows, err := r.db.QueryContext(ctx, alertListSelect()+where+` ORDER BY `+sortExpr+fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, fmt.Errorf("list workspace alerts: %w", err)
	}
	defer rows.Close()

	items := []*AlertListItem{}
	for rows.Next() {
		item, err := scanAlertListItemRow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &PagedResult[*AlertListItem]{Items: items, Pagination: NewPagination(page, total)}, nil
}

func (r *pgAlertRepository) GetDetailScoped(ctx context.Context, id uuid.UUID, scope *AccountScope) (*AlertDetail, error) {
	alert, err := r.GetByIDScoped(ctx, id, scope)
	if err != nil {
		return nil, err
	}
	detail := &AlertDetail{
		Alert:         alert,
		MediaHints:    []AlertMediaHint{},
		MediaEvidence: []*MediaObject{},
	}
	if detail.Asset, err = r.loadAlertAssetContext(ctx, alert); err != nil {
		return nil, err
	}
	if detail.Device, err = r.loadAlertDeviceContext(ctx, alert); err != nil {
		return nil, err
	}
	if detail.Rule, err = r.loadAlertRuleContext(ctx, alert); err != nil {
		return nil, err
	}
	if detail.Event, err = r.loadAlertEventContext(ctx, alert); err != nil {
		return nil, err
	}
	if detail.MediaEvidence, err = r.media.ListByAlertScoped(ctx, alert.ID, scope, 5); err != nil {
		return nil, err
	}
	detail.MediaHints = alertMediaHints(detail.MediaEvidence)
	if detail.AssetRuntime, err = r.loadAlertAssetRuntime(ctx, alert); err != nil {
		return nil, err
	}
	if detail.DeviceRuntime, err = r.loadAlertDeviceRuntime(ctx, alert); err != nil {
		return nil, err
	}
	return detail, nil
}

func (r *pgAlertRepository) ListEventsScoped(ctx context.Context, id uuid.UUID, scope *AccountScope) ([]*AlertTimelineEvent, error) {
	alert, err := r.GetByIDScoped(ctx, id, scope)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			event.id,
			event.tenant_id,
			event.alert_id,
			event.event_type,
			event.actor_account_id,
			COALESCE(NULLIF(account.display_name, ''), account.username, ''),
			event.occurred_at,
			event.payload
		FROM alert_events event
		LEFT JOIN accounts account ON account.id = event.actor_account_id AND account.tenant_id = event.tenant_id
		WHERE event.tenant_id = $1 AND event.alert_id = $2
		ORDER BY event.occurred_at ASC`,
		alert.TenantUUID, id,
	)
	if err != nil {
		return nil, fmt.Errorf("list alert events: %w", err)
	}
	defer rows.Close()

	events := []*AlertTimelineEvent{}
	for rows.Next() {
		event, err := scanAlertTimelineEventRow(rows)
		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, rows.Err()
}

func (r *pgAlertRepository) Comment(ctx context.Context, id uuid.UUID, userID uuid.UUID, comment string) (*AlertTimelineEvent, error) {
	comment = strings.TrimSpace(comment)
	if comment == "" {
		return nil, ErrInvalidArgument
	}
	var tenantID uuid.UUID
	if err := r.db.QueryRowContext(ctx, `
		SELECT tenant_id
		FROM alerts
		WHERE id = $1`,
		id,
	).Scan(&tenantID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get alert for comment: %w", err)
	}
	event, err := scanAlertTimelineEventRow(r.db.QueryRowContext(ctx, `
		INSERT INTO alert_events (tenant_id, alert_id, event_type, actor_account_id, occurred_at, payload)
		VALUES ($1, $2, 'commented', $3, $4, $5::jsonb)
		RETURNING id, tenant_id, alert_id, event_type, actor_account_id, '', occurred_at, payload`,
		tenantID, id, userID, time.Now().UTC(), alertEventPayload(comment),
	))
	if err != nil {
		return nil, fmt.Errorf("insert alert comment: %w", err)
	}
	return event, nil
}

func (r *pgAlertRepository) Close(ctx context.Context, id uuid.UUID, userID uuid.UUID, comment string) (*Alert, error) {
	now := time.Now().UTC()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin close alert: %w", err)
	}
	defer tx.Rollback()

	var tenantID uuid.UUID
	var status string
	if err := tx.QueryRowContext(ctx, `
		SELECT tenant_id, status
		FROM alerts
		WHERE id = $1
		FOR UPDATE`,
		id,
	).Scan(&tenantID, &status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("lock alert for close: %w", err)
	}
	if status != "closed" {
		if _, err := tx.ExecContext(ctx, `
			UPDATE alerts
			SET status = 'closed',
			    cleared_by = $1,
			    cleared_at = $2,
			    updated_at = $2
			WHERE id = $3`,
			userID, now, id,
		); err != nil {
			return nil, fmt.Errorf("close alert: %w", err)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO alert_events (tenant_id, alert_id, event_type, actor_account_id, occurred_at, payload)
			VALUES ($1, $2, 'closed', $3, $4, $5::jsonb)`,
			tenantID, id, userID, now, alertEventPayload(comment),
		); err != nil {
			return nil, fmt.Errorf("insert closed alert event: %w", err)
		}
	}
	alert, err := scanAlertRow(tx.QueryRowContext(ctx, alertSelect()+` WHERE alert.id = $1`, id))
	if err != nil {
		return nil, fmt.Errorf("reload closed alert: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit close alert: %w", err)
	}
	return alert, nil
}

func (r *pgAlertRepository) Acknowledge(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	now := time.Now().UTC()
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin acknowledge alert: %w", err)
	}
	defer tx.Rollback()

	var tenantID uuid.UUID
	err = tx.QueryRowContext(ctx, `
		UPDATE alerts
		SET status = 'acknowledged',
		    acknowledged_by = $1,
		    acknowledged_at = $2,
		    updated_at = $2
		WHERE id = $3
		RETURNING tenant_id`,
		userID, now, id,
	).Scan(&tenantID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("acknowledge alert: %w", err)
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO alert_events (tenant_id, alert_id, event_type, actor_account_id, occurred_at, payload)
		VALUES ($1, $2, 'acknowledged', $3, $4, '{}'::jsonb)`,
		tenantID, id, userID, now,
	)
	if err != nil {
		return fmt.Errorf("insert acknowledged alert event: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit acknowledge alert: %w", err)
	}
	return nil
}

func (r *pgAlertRepository) alertVisibleToScope(ctx context.Context, alert *Alert, scope *AccountScope) (bool, error) {
	if scope == nil {
		return false, nil
	}
	if scope.HasTenantScope {
		return true, nil
	}
	if alert.AssetID != nil {
		var orgID *uuid.UUID
		err := r.db.QueryRowContext(ctx, `
			SELECT org_id
			FROM assets
			WHERE tenant_id = $1 AND id = $2 AND status <> 'archived'`,
			alert.TenantUUID, *alert.AssetID,
		).Scan(&orgID)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return false, fmt.Errorf("get alert asset scope: %w", err)
		}
		if err == nil && scope.CanSeeAsset(alert.AssetID, orgID) {
			return true, nil
		}
	}
	if alert.DeviceUUID != nil {
		if scope.CanSeeDevice(alert.DeviceUUID, nil) {
			return true, nil
		}
		rows, err := r.db.QueryContext(ctx, `
			SELECT asset.id, asset.org_id
			FROM asset_device_bindings binding
			JOIN assets asset ON asset.id = binding.asset_id AND asset.tenant_id = binding.tenant_id
			WHERE binding.tenant_id = $1
			  AND binding.device_id = $2
			  AND binding.status = 'active'
			  AND binding.effective_from <= NOW()
			  AND (binding.effective_to IS NULL OR binding.effective_to > NOW())
			  AND asset.status <> 'archived'`,
			alert.TenantUUID, *alert.DeviceUUID,
		)
		if err != nil {
			return false, fmt.Errorf("get alert device scope: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var assetID uuid.UUID
			var orgID *uuid.UUID
			if err := rows.Scan(&assetID, &orgID); err != nil {
				return false, err
			}
			if scope.CanSeeDevice(alert.DeviceUUID, orgID) || scope.CanSeeAsset(&assetID, orgID) {
				return true, nil
			}
		}
		if err := rows.Err(); err != nil {
			return false, err
		}
	}
	return false, nil
}

func (r *pgAlertRepository) loadAlertAssetContext(ctx context.Context, alert *Alert) (*AlertAssetContext, error) {
	if alert.AssetID == nil {
		return nil, nil
	}
	var asset AlertAssetContext
	err := r.db.QueryRowContext(ctx, `
		SELECT
			asset.id,
			asset.code,
			asset.name,
			asset_type.code,
			asset.org_id,
			COALESCE(org.name, '')
		FROM assets asset
		JOIN asset_types asset_type ON asset_type.id = asset.asset_type_id
		LEFT JOIN organizations org ON org.id = asset.org_id AND org.tenant_id = asset.tenant_id
		WHERE asset.tenant_id = $1 AND asset.id = $2`,
		alert.TenantUUID, *alert.AssetID,
	).Scan(&asset.ID, &asset.Code, &asset.Name, &asset.AssetType, &asset.OrgID, &asset.OrgName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("load alert asset context: %w", err)
	}
	return &asset, nil
}

func (r *pgAlertRepository) loadAlertDeviceContext(ctx context.Context, alert *Alert) (*AlertDeviceContext, error) {
	if alert.DeviceUUID == nil {
		return nil, nil
	}
	var device AlertDeviceContext
	err := r.db.QueryRowContext(ctx, `
		SELECT
			device.id,
			COALESCE(device.name, ''),
			COALESCE(model.device_type, ''),
			COALESCE(device.protocol_hint, ''),
			COALESCE(model.model_code, '')
		FROM devices device
		LEFT JOIN device_models model ON model.id = device.model_id
		WHERE device.tenant_id = $1 AND device.id = $2`,
		alert.TenantUUID, *alert.DeviceUUID,
	).Scan(&device.ID, &device.Name, &device.DeviceType, &device.Protocol, &device.ModelCode)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("load alert device context: %w", err)
	}
	return &device, nil
}

func (r *pgAlertRepository) loadAlertRuleContext(ctx context.Context, alert *Alert) (*AlertRuleContext, error) {
	if alert.RuleID == nil {
		return nil, nil
	}
	var rule AlertRuleContext
	err := r.db.QueryRowContext(ctx, `
		SELECT id, name, type, severity
		FROM alert_rules
		WHERE tenant_id = $1 AND id = $2`,
		alert.TenantUUID, *alert.RuleID,
	).Scan(&rule.ID, &rule.Name, &rule.Type, &rule.Severity)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("load alert rule context: %w", err)
	}
	return &rule, nil
}

func (r *pgAlertRepository) loadAlertEventContext(ctx context.Context, alert *Alert) (*AlertEventContext, error) {
	if alert.EventID == nil {
		return nil, nil
	}
	var event AlertEventContext
	err := r.db.QueryRowContext(ctx, `
		SELECT id, event_type, ts
		FROM events
		WHERE tenant_id = $1 AND id = $2`,
		alert.TenantUUID, *alert.EventID,
	).Scan(&event.ID, &event.EventType, &event.Ts)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("load alert event context: %w", err)
	}
	return &event, nil
}

func alertMediaHints(evidence []*MediaObject) []AlertMediaHint {
	hints := make([]AlertMediaHint, 0, len(evidence))
	for _, media := range evidence {
		if media == nil {
			continue
		}
		channelNo := ""
		if media.Channel != nil {
			channelNo = media.Channel.ChannelNo
		}
		status := media.Preview.Status
		if status == "" {
			status = MediaPreviewUnavailable
		}
		hints = append(hints, AlertMediaHint{
			MediaType: media.MediaType,
			ChannelNo: channelNo,
			Status:    string(status),
		})
	}
	return hints
}

func (r *pgAlertRepository) loadAlertAssetRuntime(ctx context.Context, alert *Alert) (*RuntimeSummary, error) {
	if alert.AssetID == nil {
		return nil, nil
	}
	var latestTelemetryAt *time.Time
	var lat *float64
	var lng *float64
	var currentDeviceID *uuid.UUID
	err := r.db.QueryRowContext(ctx, `
		SELECT
			last_telemetry_at,
			ST_Y(last_position),
			ST_X(last_position),
			current_device_id
		FROM asset_state_snapshots
		WHERE tenant_id = $1 AND asset_id = $2`,
		alert.TenantUUID, *alert.AssetID,
	).Scan(&latestTelemetryAt, &lat, &lng, &currentDeviceID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("load alert asset runtime: %w", err)
	}
	summary := BuildRuntimeSummary(RuntimeSummaryInput{
		LatestTelemetryAt: latestTelemetryAt,
		RequiresPosition:  true,
		HasPosition:       lat != nil && lng != nil,
		SourceDeviceID:    currentDeviceID,
	})
	return &summary, nil
}

func (r *pgAlertRepository) loadAlertDeviceRuntime(ctx context.Context, alert *Alert) (*RuntimeSummary, error) {
	if alert.DeviceUUID == nil {
		return nil, nil
	}
	var latestTelemetryAt time.Time
	var lastReceivedAt time.Time
	var lat sql.NullFloat64
	var lng sql.NullFloat64
	var sourceDeviceName string
	err := r.db.QueryRowContext(ctx, `
		SELECT
			observation.ts,
			observation.received_at,
			observation.lat,
			observation.lng,
			COALESCE(device.name, '')
		FROM telemetry_observations observation
		LEFT JOIN devices device ON device.id = observation.device_id AND device.tenant_id = observation.tenant_id
		WHERE observation.tenant_id = $1
		  AND observation.device_id = $2
		ORDER BY observation.ts DESC, observation.ingest_seq DESC
		LIMIT 1`,
		alert.TenantUUID, *alert.DeviceUUID,
	).Scan(&latestTelemetryAt, &lastReceivedAt, &lat, &lng, &sourceDeviceName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("load alert device runtime: %w", err)
	}
	sourceDeviceID := *alert.DeviceUUID
	summary := BuildRuntimeSummary(RuntimeSummaryInput{
		LatestTelemetryAt: &latestTelemetryAt,
		LastReceivedAt:    &lastReceivedAt,
		RequiresPosition:  true,
		HasPosition:       lat.Valid && lng.Valid,
		SourceDeviceID:    &sourceDeviceID,
		SourceDeviceName:  sourceDeviceName,
	})
	return &summary, nil
}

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
	if err := json.Unmarshal(metadata, &root); err != nil {
		return alertNotificationIntent{}
	}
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
			Title:    firstNonEmptyAlertString(alert.Title, alertTitle(alert.Type)),
			Body:     alert.Detail,
			Payload: map[string]any{
				"alert_id":   alert.ID.String(),
				"alert_type": alert.Type,
				"asset_id":   optionalAlertUUIDString(alert.AssetID),
				"device_id":  optionalAlertUUIDString(alert.DeviceUUID),
				"email":      intent.Email,
				"severity":   alert.Severity,
				"sms":        intent.SMS,
				"web_sound":  intent.WebSound,
			},
		}); err != nil {
			return fmt.Errorf("create alert notification: %w", err)
		}
	}
	return nil
}

func alertScopeCondition(scope *AccountScope, args *[]any) (string, bool) {
	conditions := make([]string, 0, 3)
	if len(scope.OrganizationIDs) > 0 || len(scope.AssetIDs) > 0 {
		assetConditions := make([]string, 0, 2)
		if len(scope.OrganizationIDs) > 0 {
			assetConditions = append(assetConditions, uuidInCondition("asset.org_id", scope.OrganizationIDs, args))
		}
		if len(scope.AssetIDs) > 0 {
			assetConditions = append(assetConditions, uuidInCondition("asset.id", scope.AssetIDs, args))
		}
		conditions = append(conditions, `EXISTS (
			SELECT 1
			FROM assets asset
			WHERE asset.tenant_id = alert.tenant_id
			  AND asset.id = alert.asset_id
			  AND asset.status <> 'archived'
			  AND (`+strings.Join(assetConditions, ` OR `)+`)
		)`)
	}
	if len(scope.DeviceIDs) > 0 {
		conditions = append(conditions, uuidInCondition("alert.device_id", scope.DeviceIDs, args))
	}
	if len(scope.OrganizationIDs) > 0 || len(scope.AssetIDs) > 0 {
		boundAssetConditions := make([]string, 0, 2)
		if len(scope.OrganizationIDs) > 0 {
			boundAssetConditions = append(boundAssetConditions, uuidInCondition("bound_asset.org_id", scope.OrganizationIDs, args))
		}
		if len(scope.AssetIDs) > 0 {
			boundAssetConditions = append(boundAssetConditions, uuidInCondition("bound_asset.id", scope.AssetIDs, args))
		}
		conditions = append(conditions, `EXISTS (
			SELECT 1
			FROM asset_device_bindings binding
			JOIN assets bound_asset ON bound_asset.id = binding.asset_id AND bound_asset.tenant_id = binding.tenant_id
			WHERE binding.tenant_id = alert.tenant_id
			  AND binding.device_id = alert.device_id
			  AND binding.status = 'active'
			  AND binding.effective_from <= NOW()
			  AND (binding.effective_to IS NULL OR binding.effective_to > NOW())
			  AND bound_asset.status <> 'archived'
			  AND (`+strings.Join(boundAssetConditions, ` OR `)+`)
		)`)
	}
	if len(conditions) == 0 {
		return "", false
	}
	return strings.Join(conditions, ` OR `), true
}

func buildAlertListWhere(tenantID uuid.UUID, filter AlertListFilter, scope *AccountScope) (string, []any, bool, error) {
	args := []any{tenantID}
	conditions := []string{`alert.tenant_id = $1`}

	if filter.OrganizationID != nil {
		args = append(args, *filter.OrganizationID)
		placeholder := fmt.Sprintf("$%d", len(args))
		conditions = append(conditions, `(
			EXISTS (
				SELECT 1
				FROM organizations selected_org
				JOIN organizations alert_asset_org
				  ON alert_asset_org.tenant_id = selected_org.tenant_id
				 AND (alert_asset_org.path = selected_org.path OR alert_asset_org.path LIKE selected_org.path || '/%')
				WHERE selected_org.tenant_id = alert.tenant_id
				  AND selected_org.id = `+placeholder+`
				  AND alert_asset_org.id = alert_asset.org_id
			)
			OR EXISTS (
				SELECT 1
				FROM asset_device_bindings binding
				JOIN assets bound_asset ON bound_asset.id = binding.asset_id AND bound_asset.tenant_id = binding.tenant_id
				JOIN organizations selected_org ON selected_org.tenant_id = bound_asset.tenant_id AND selected_org.id = `+placeholder+`
				JOIN organizations bound_asset_org ON bound_asset_org.id = bound_asset.org_id AND bound_asset_org.tenant_id = bound_asset.tenant_id
				WHERE binding.tenant_id = alert.tenant_id
				  AND binding.device_id = alert.device_id
				  AND binding.status = 'active'
				  AND binding.effective_from <= NOW()
				  AND (binding.effective_to IS NULL OR binding.effective_to > NOW())
				  AND bound_asset.status <> 'archived'
				  AND (bound_asset_org.path = selected_org.path OR bound_asset_org.path LIKE selected_org.path || '/%')
			)
		)`)
	}
	if strings.TrimSpace(filter.Keyword) != "" {
		args = append(args, "%"+strings.ToLower(strings.TrimSpace(filter.Keyword))+"%")
		placeholder := fmt.Sprintf("$%d", len(args))
		conditions = append(conditions, `(
			LOWER(alert.title) LIKE `+placeholder+`
			OR LOWER(COALESCE(alert.description, '')) LIKE `+placeholder+`
			OR LOWER(alert.type) LIKE `+placeholder+`
			OR LOWER(COALESCE(alert_asset.code, '')) LIKE `+placeholder+`
			OR LOWER(COALESCE(alert_asset.name, '')) LIKE `+placeholder+`
			OR LOWER(COALESCE(alert_device.name, '')) LIKE `+placeholder+`
		)`)
	}
	if filter.Status != "" {
		args = append(args, filter.Status)
		conditions = append(conditions, fmt.Sprintf(`alert.status = $%d`, len(args)))
	}
	if filter.Severity != "" {
		args = append(args, filter.Severity)
		conditions = append(conditions, fmt.Sprintf(`alert.severity = $%d`, len(args)))
	}
	if filter.Type != "" {
		args = append(args, filter.Type)
		conditions = append(conditions, fmt.Sprintf(`alert.type = $%d`, len(args)))
	}
	if filter.AssetID != nil {
		args = append(args, *filter.AssetID)
		conditions = append(conditions, fmt.Sprintf(`alert.asset_id = $%d`, len(args)))
	}
	if filter.DeviceID != nil && strings.TrimSpace(*filter.DeviceID) != "" {
		deviceID := strings.TrimSpace(*filter.DeviceID)
		if parsed, err := uuid.Parse(deviceID); err == nil {
			args = append(args, parsed)
			conditions = append(conditions, fmt.Sprintf(`alert.device_id = $%d`, len(args)))
		} else {
			args = append(args, deviceID)
			conditions = append(conditions, fmt.Sprintf(`alert.metadata ->> 'observed_device_id' = $%d`, len(args)))
		}
	}
	if scope != nil && !scope.HasTenantScope {
		scopeSQL, ok := alertScopeCondition(scope, &args)
		if !ok {
			return "", args, false, nil
		}
		conditions = append(conditions, `(`+scopeSQL+`)`)
	}
	return ` WHERE ` + strings.Join(conditions, ` AND `), args, true, nil
}

func alertListSortExpression(sort string) (string, error) {
	switch sort {
	case "", "last_seen_at:desc":
		return "alert.last_seen_at DESC, alert.triggered_at DESC", nil
	case "last_seen_at:asc":
		return "alert.last_seen_at ASC, alert.triggered_at ASC", nil
	case "triggered_at:desc":
		return "alert.triggered_at DESC", nil
	case "triggered_at:asc":
		return "alert.triggered_at ASC", nil
	case "severity:desc":
		return "CASE alert.severity WHEN 'critical' THEN 3 WHEN 'warning' THEN 2 ELSE 1 END DESC, alert.last_seen_at DESC", nil
	case "severity:asc":
		return "CASE alert.severity WHEN 'critical' THEN 3 WHEN 'warning' THEN 2 ELSE 1 END ASC, alert.last_seen_at DESC", nil
	case "status:asc":
		return "alert.status ASC, alert.last_seen_at DESC", nil
	default:
		return "", ErrInvalidArgument
	}
}

func alertListJoins() string {
	return `
		LEFT JOIN assets alert_asset ON alert_asset.id = alert.asset_id AND alert_asset.tenant_id = alert.tenant_id
		LEFT JOIN devices alert_device ON alert_device.id = alert.device_id AND alert_device.tenant_id = alert.tenant_id
		LEFT JOIN alert_rules rule ON rule.id = alert.rule_id AND rule.tenant_id = alert.tenant_id`
}

func alertListSelect() string {
	return `
		SELECT
			alert.id,
			alert.tenant_id,
			alert.asset_id,
			alert.device_id,
			alert.rule_id,
			alert.event_id,
			alert.type,
			alert.severity,
			alert.status,
			alert.fingerprint,
			alert.title,
			COALESCE(alert.description, ''),
			alert.triggered_at,
			alert.acknowledged_at,
			alert.acknowledged_by,
			alert.metadata,
			alert.created_at,
			alert.updated_at,
			alert.last_seen_at,
			COALESCE(alert_asset.name, ''),
			COALESCE(alert_asset.code, ''),
			COALESCE(alert_device.name, ''),
			COALESCE(rule.name, '')
		FROM alerts alert` + alertListJoins()
}

func scanAlertListItemRow(scanner interface {
	Scan(dest ...any) error
}) (*AlertListItem, error) {
	var item AlertListItem
	var metadata []byte
	err := scanner.Scan(
		&item.ID,
		&item.TenantUUID,
		&item.AssetID,
		&item.DeviceUUID,
		&item.RuleID,
		&item.EventID,
		&item.Type,
		&item.Severity,
		&item.Status,
		&item.Fingerprint,
		&item.Title,
		&item.Detail,
		&item.Ts,
		&item.AcknowledgedAt,
		&item.AcknowledgedBy,
		&metadata,
		&item.CreatedAt,
		&item.UpdatedAt,
		&item.LastSeenAt,
		&item.AssetName,
		&item.AssetCode,
		&item.DeviceName,
		&item.RuleName,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	item.TenantID = item.TenantUUID.String()
	if item.DeviceUUID != nil {
		item.DeviceID = item.DeviceUUID.String()
	}
	item.Acknowledged = item.Status == "acknowledged"
	if len(metadata) > 0 && item.DeviceID == "" {
		var values map[string]any
		if err := json.Unmarshal(metadata, &values); err == nil {
			if observed, ok := values["observed_device_id"].(string); ok {
				item.DeviceID = observed
			}
		}
	}
	item.Metadata = json.RawMessage(metadata)
	if len(item.Metadata) == 0 {
		item.Metadata = json.RawMessage(`{}`)
	}
	return &item, nil
}

func scanAlertTimelineEventRow(scanner interface {
	Scan(dest ...any) error
}) (*AlertTimelineEvent, error) {
	var event AlertTimelineEvent
	err := scanner.Scan(
		&event.ID,
		&event.TenantID,
		&event.AlertID,
		&event.EventType,
		&event.ActorAccountID,
		&event.ActorDisplayName,
		&event.OccurredAt,
		&event.Payload,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if len(event.Payload) == 0 {
		event.Payload = json.RawMessage(`{}`)
	}
	return &event, nil
}

func (r *pgAlertRepository) ListRules(ctx context.Context, tenantID string) ([]*AlertRule, error) {
	resolvedTenantID, err := r.resolveAlertTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, alertRuleSelect()+`
		WHERE rule.tenant_id = $1
		ORDER BY rule.updated_at DESC, rule.created_at DESC`, resolvedTenantID)
	if err != nil {
		return nil, fmt.Errorf("list alert rules: %w", err)
	}
	defer rows.Close()

	var rules []*AlertRule
	for rows.Next() {
		rule, err := scanAlertRuleRow(rows)
		if err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	return rules, rows.Err()
}

func (r *pgAlertRepository) ListRulesWorkspace(ctx context.Context, tenantID string, filter AlertRuleListFilter) (*PagedResult[*AlertRule], error) {
	resolvedTenantID, err := r.resolveAlertTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	page := filter.Page.Normalize()
	where, args := buildAlertRuleListWhere(resolvedTenantID, filter)
	sortExpr, err := alertRuleListSortExpression(filter.Sort)
	if err != nil {
		return nil, err
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM alert_rules rule `+where, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count workspace alert rules: %w", err)
	}
	args = append(args, page.PageSize, page.Offset())
	rows, err := r.db.QueryContext(ctx, alertRuleSelect()+where+` ORDER BY `+sortExpr+fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)-1, len(args)), args...)
	if err != nil {
		return nil, fmt.Errorf("list workspace alert rules: %w", err)
	}
	defer rows.Close()

	items := []*AlertRule{}
	for rows.Next() {
		rule, err := scanAlertRuleRow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, rule)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &PagedResult[*AlertRule]{Items: items, Pagination: NewPagination(page, total)}, nil
}

func (r *pgAlertRepository) CreateRule(ctx context.Context, tenantID string, input AlertRuleInput) (*AlertRule, error) {
	resolvedTenantID, err := r.resolveAlertTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	input = normalizeAlertRuleInput(input)
	id := uuid.New()
	now := time.Now().UTC()

	rule, err := scanAlertRuleRow(r.db.QueryRowContext(ctx, `
		INSERT INTO alert_rules (
			id, tenant_id, code, name, type, severity, enabled,
			condition, schedule, dedup_window_seconds, metadata, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8::jsonb, $9::jsonb, $10, $11::jsonb, $12, $12)
		RETURNING
			id, tenant_id, COALESCE(code, ''), name, type, severity, enabled,
			condition, schedule, dedup_window_seconds, metadata, created_at, updated_at`,
		id,
		resolvedTenantID,
		input.Code,
		input.Name,
		input.Type,
		input.Severity,
		enabledValue(input.Enabled),
		string(input.Condition),
		string(input.Schedule),
		dedupWindowValue(input.DedupWindowSeconds),
		string(input.Metadata),
		now,
	))
	if err != nil {
		return nil, fmt.Errorf("create alert rule: %w", err)
	}
	return rule, nil
}

func buildAlertRuleListWhere(tenantID uuid.UUID, filter AlertRuleListFilter) (string, []any) {
	args := []any{tenantID}
	conditions := []string{`rule.tenant_id = $1`}
	if strings.TrimSpace(filter.Keyword) != "" {
		args = append(args, "%"+strings.ToLower(strings.TrimSpace(filter.Keyword))+"%")
		conditions = append(conditions, fmt.Sprintf(`(LOWER(rule.name) LIKE $%d OR LOWER(COALESCE(rule.code, '')) LIKE $%d)`, len(args), len(args)))
	}
	if filter.Type != "" {
		args = append(args, filter.Type)
		conditions = append(conditions, fmt.Sprintf(`rule.type = $%d`, len(args)))
	}
	if filter.Severity != "" {
		args = append(args, filter.Severity)
		conditions = append(conditions, fmt.Sprintf(`rule.severity = $%d`, len(args)))
	}
	if filter.Enabled != nil {
		args = append(args, *filter.Enabled)
		conditions = append(conditions, fmt.Sprintf(`rule.enabled = $%d`, len(args)))
	}
	return ` WHERE ` + strings.Join(conditions, ` AND `), args
}

func alertRuleListSortExpression(sort string) (string, error) {
	switch sort {
	case "", "created_at:desc":
		return "rule.created_at DESC", nil
	case "created_at:asc":
		return "rule.created_at ASC", nil
	case "name:asc":
		return "rule.name ASC", nil
	case "name:desc":
		return "rule.name DESC", nil
	case "severity:asc":
		return "rule.severity ASC", nil
	case "updated_at:desc":
		return "rule.updated_at DESC, rule.created_at DESC", nil
	default:
		return "", ErrInvalidArgument
	}
}

func (r *pgAlertRepository) UpdateRule(ctx context.Context, tenantID string, id string, input AlertRuleInput) (*AlertRule, error) {
	resolvedTenantID, err := r.resolveAlertTenantID(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	ruleID, err := uuid.Parse(id)
	if err != nil {
		return nil, ErrNotFound
	}
	input = normalizeAlertRuleInput(input)

	rule, err := scanAlertRuleRow(r.db.QueryRowContext(ctx, `
		UPDATE alert_rules
		SET code = $3,
		    name = $4,
		    type = $5,
		    severity = $6,
		    enabled = $7,
		    condition = $8::jsonb,
		    schedule = $9::jsonb,
		    dedup_window_seconds = $10,
		    metadata = $11::jsonb,
		    updated_at = $12
		WHERE id = $1 AND tenant_id = $2
		RETURNING
			id, tenant_id, COALESCE(code, ''), name, type, severity, enabled,
			condition, schedule, dedup_window_seconds, metadata, created_at, updated_at`,
		ruleID,
		resolvedTenantID,
		input.Code,
		input.Name,
		input.Type,
		input.Severity,
		enabledValue(input.Enabled),
		string(input.Condition),
		string(input.Schedule),
		dedupWindowValue(input.DedupWindowSeconds),
		string(input.Metadata),
		time.Now().UTC(),
	))
	if err != nil {
		return nil, fmt.Errorf("update alert rule: %w", err)
	}
	return rule, nil
}

func (r *pgAlertRepository) scanAlert(ctx context.Context, query string, args ...any) (*Alert, error) {
	row := r.db.QueryRowContext(ctx, query, args...)
	return scanAlertRow(row)
}

func scanAlertRow(scanner interface {
	Scan(dest ...any) error
}) (*Alert, error) {
	var a Alert
	var metadata []byte
	err := scanner.Scan(
		&a.ID,
		&a.TenantUUID,
		&a.AssetID,
		&a.DeviceUUID,
		&a.RuleID,
		&a.EventID,
		&a.Type,
		&a.Severity,
		&a.Status,
		&a.Fingerprint,
		&a.Title,
		&a.Detail,
		&a.Ts,
		&a.AcknowledgedAt,
		&a.AcknowledgedBy,
		&metadata,
		&a.CreatedAt,
		&a.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	a.TenantID = a.TenantUUID.String()
	if a.DeviceUUID != nil {
		a.DeviceID = a.DeviceUUID.String()
	}
	a.Acknowledged = a.Status == "acknowledged"
	if len(metadata) > 0 && a.DeviceID == "" {
		var values map[string]any
		if err := json.Unmarshal(metadata, &values); err == nil {
			if observed, ok := values["observed_device_id"].(string); ok {
				a.DeviceID = observed
			}
		}
	}
	a.Metadata = json.RawMessage(metadata)
	if len(a.Metadata) == 0 {
		a.Metadata = json.RawMessage(`{}`)
	}
	return &a, nil
}

func alertSelect() string {
	return `
		SELECT
			alert.id,
			alert.tenant_id,
			alert.asset_id,
			alert.device_id,
			alert.rule_id,
			alert.event_id,
			alert.type,
			alert.severity,
			alert.status,
			alert.fingerprint,
			alert.title,
			COALESCE(alert.description, ''),
			alert.triggered_at,
			alert.acknowledged_at,
			alert.acknowledged_by,
			alert.metadata,
			alert.created_at,
			alert.updated_at
		FROM alerts alert`
}

func alertRuleSelect() string {
	return `
		SELECT
			rule.id,
			rule.tenant_id,
			COALESCE(rule.code, ''),
			rule.name,
			rule.type,
			rule.severity,
			rule.enabled,
			rule.condition,
			rule.schedule,
			rule.dedup_window_seconds,
			rule.metadata,
			rule.created_at,
			rule.updated_at
		FROM alert_rules rule`
}

func scanAlertRuleRow(scanner interface {
	Scan(dest ...any) error
}) (*AlertRule, error) {
	var rule AlertRule
	err := scanner.Scan(
		&rule.ID,
		&rule.TenantUUID,
		&rule.Code,
		&rule.Name,
		&rule.Type,
		&rule.Severity,
		&rule.Enabled,
		&rule.Condition,
		&rule.Schedule,
		&rule.DedupWindowSeconds,
		&rule.Metadata,
		&rule.CreatedAt,
		&rule.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	rule.TenantID = rule.TenantUUID.String()
	return &rule, nil
}

func normalizeAlertRuleInput(input AlertRuleInput) AlertRuleInput {
	if input.Type == "" {
		input.Type = "custom"
	}
	if input.Severity == "" {
		input.Severity = "warning"
	}
	if len(input.Condition) == 0 {
		input.Condition = json.RawMessage(`{}`)
	}
	if len(input.Schedule) == 0 {
		input.Schedule = json.RawMessage(`{}`)
	}
	if len(input.Metadata) == 0 {
		input.Metadata = json.RawMessage(`{}`)
	}
	return input
}

func enabledValue(value *bool) bool {
	if value == nil {
		return false
	}
	return *value
}

func dedupWindowValue(value *int) int {
	if value == nil {
		return 300
	}
	return *value
}

func (r *pgAlertRepository) resolveAlertTenantID(ctx context.Context, tenantID string) (uuid.UUID, error) {
	if tenantID == "" {
		tenantID = "default"
	}
	if parsed, err := uuid.Parse(tenantID); err == nil {
		return parsed, nil
	}
	tenant, err := NewTenantRepository(r.db).GetBySlug(ctx, tenantID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("resolve alert tenant: %w", err)
	}
	return tenant.ID, nil
}

func (r *pgAlertRepository) resolveAlertDeviceID(ctx context.Context, tenantID uuid.UUID, alert *Alert) (*uuid.UUID, error) {
	if alert.DeviceUUID != nil {
		return alert.DeviceUUID, nil
	}
	if alert.DeviceID == "" {
		return nil, nil
	}
	if parsed, err := uuid.Parse(alert.DeviceID); err == nil {
		return &parsed, nil
	}
	resolved, err := NewDeviceRepository(r.db).ResolveIdentity(ctx, tenantID, "jtt808", "terminal_id", alert.DeviceID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &resolved.Device.ID, nil
}

func alertTitle(alertType string) string {
	switch alertType {
	case "overspeed":
		return "Overspeed"
	case "offline":
		return "Device Offline"
	case "geofence_enter":
		return "Geofence Enter"
	case "geofence_exit":
		return "Geofence Exit"
	case "sos":
		return "SOS"
	case "power_off":
		return "Power Off"
	case "vibration":
		return "Vibration"
	default:
		return alertType
	}
}

func firstAlertString(values ...any) string {
	for _, value := range values {
		switch typed := value.(type) {
		case *uuid.UUID:
			if typed != nil {
				return typed.String()
			}
		case string:
			if typed != "" {
				return typed
			}
		}
	}
	return "unknown"
}

func firstNonEmptyAlertString(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func alertEventPayload(comment string) string {
	comment = strings.TrimSpace(comment)
	if comment == "" {
		return `{}`
	}
	encoded, err := json.Marshal(map[string]string{"comment": comment})
	if err != nil {
		return `{}`
	}
	return string(encoded)
}

func optionalAlertUUIDString(value *uuid.UUID) any {
	if value == nil {
		return nil
	}
	return value.String()
}
