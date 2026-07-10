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
	limit := filter.Limit
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	where, args, ok := notificationVisibleWhere(tenantID, accountID, scope, filter.Status)
	if !ok {
		return []*NotificationRecord{}, nil
	}
	args = append(args, limit)

	rows, err := r.db.QueryContext(ctx, notificationSelect()+`
		WHERE `+where+`
		ORDER BY notification.created_at DESC
		LIMIT $`+fmt.Sprint(len(args)),
		args...,
	)
	if err != nil {
		return nil, fmt.Errorf("list visible notifications: %w", err)
	}
	defer rows.Close()

	records := make([]*NotificationRecord, 0)
	for rows.Next() {
		record, err := scanNotificationRow(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, rows.Err()
}

func (r *pgNotificationRepository) UnreadCountVisible(ctx context.Context, tenantID uuid.UUID, accountID uuid.UUID, scope *AccountScope) (int, error) {
	where, args, ok := notificationVisibleWhere(tenantID, accountID, scope, nil)
	if !ok {
		return 0, nil
	}
	var count int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM notification_records notification
		LEFT JOIN alerts alert ON alert.id = notification.alert_id AND alert.tenant_id = notification.tenant_id
		WHERE `+where+`
		  AND notification.status NOT IN ('read', 'skipped')`,
		args...,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count unread notifications: %w", err)
	}
	return count, nil
}

func (r *pgNotificationRepository) MarkReadVisible(ctx context.Context, tenantID uuid.UUID, accountID uuid.UUID, scope *AccountScope, id uuid.UUID) (*NotificationRecord, error) {
	where, args, ok := notificationVisibleWhereForAlias("visible_notification", tenantID, accountID, scope, nil)
	if !ok {
		return nil, ErrNotFound
	}
	args = append(args, id, time.Now().UTC())

	record, err := scanNotificationRow(r.db.QueryRowContext(ctx, `
		UPDATE notification_records notification
		SET status = 'read',
		    read_at = COALESCE(read_at, $`+fmt.Sprint(len(args))+`)
		WHERE notification.id IN (
			SELECT visible_notification.id
			FROM notification_records visible_notification
			LEFT JOIN alerts alert ON alert.id = visible_notification.alert_id AND alert.tenant_id = visible_notification.tenant_id
			WHERE `+where+`
			  AND visible_notification.id = $`+fmt.Sprint(len(args)-1)+`
			LIMIT 1
		)
		RETURNING
			notification.id,
			notification.tenant_id,
			notification.account_id,
			notification.alert_id,
			notification.rule_id,
			notification.channel,
			notification.status,
			notification.title,
			notification.body,
			notification.payload,
			notification.created_at,
			notification.delivered_at,
			notification.read_at`,
		args...,
	))
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("mark notification read: %w", err)
	}
	return record, nil
}

func (r *pgNotificationRepository) MarkAllReadVisible(ctx context.Context, tenantID uuid.UUID, accountID uuid.UUID, scope *AccountScope) (int, error) {
	where, args, ok := notificationVisibleWhere(tenantID, accountID, scope, nil)
	if !ok {
		return 0, nil
	}
	args = append(args, time.Now().UTC())

	result, err := r.db.ExecContext(ctx, `
		UPDATE notification_records
		SET status = 'read',
		    read_at = COALESCE(read_at, $`+fmt.Sprint(len(args))+`)
		WHERE id IN (
			SELECT notification.id
			FROM notification_records notification
			LEFT JOIN alerts alert ON alert.id = notification.alert_id AND alert.tenant_id = notification.tenant_id
			WHERE `+where+`
			  AND notification.status NOT IN ('read', 'skipped')
		)`,
		args...,
	)
	if err != nil {
		return 0, fmt.Errorf("mark all notifications read: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("count marked notifications: %w", err)
	}
	return int(affected), nil
}

func notificationVisibleWhere(tenantID uuid.UUID, accountID uuid.UUID, scope *AccountScope, status *string) (string, []any, bool) {
	return notificationVisibleWhereForAlias("notification", tenantID, accountID, scope, status)
}

func notificationVisibleWhereForAlias(notificationAlias string, tenantID uuid.UUID, accountID uuid.UUID, scope *AccountScope, status *string) (string, []any, bool) {
	if !scope.HasBusinessScope() {
		return "", nil, false
	}
	if scope.TenantID != uuid.Nil && scope.TenantID != tenantID {
		return "", nil, false
	}

	args := []any{tenantID, accountID}
	where := notificationAlias + `.tenant_id = $1 AND (` + notificationAlias + `.account_id IS NULL OR ` + notificationAlias + `.account_id = $2)`
	if status != nil && *status != "" {
		args = append(args, *status)
		where += ` AND ` + notificationAlias + `.status = $` + fmt.Sprint(len(args))
	}
	if scope.HasTenantScope {
		return where, args, true
	}

	scopeSQL, ok := alertScopeCondition(scope, &args)
	if !ok {
		return "", nil, false
	}
	where += ` AND ` + notificationAlias + `.alert_id IS NOT NULL AND (` + scopeSQL + `)`
	return where, args, true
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
			notification.body,
			notification.payload,
			notification.created_at,
			notification.delivered_at,
			notification.read_at
		FROM notification_records notification
		LEFT JOIN alerts alert ON alert.id = notification.alert_id AND alert.tenant_id = notification.tenant_id`
}

func scanNotificationRow(scanner interface {
	Scan(dest ...any) error
}) (*NotificationRecord, error) {
	var record NotificationRecord
	var body sql.NullString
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
		&body,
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
	if body.Valid {
		record.Body = body.String
	}
	record.Payload = map[string]any{}
	if len(payload) > 0 {
		if err := json.Unmarshal(payload, &record.Payload); err != nil {
			return nil, fmt.Errorf("unmarshal notification payload: %w", err)
		}
	}
	return &record, nil
}
