package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type AuditLog struct {
	ID               uuid.UUID       `json:"id"`
	TenantID         uuid.UUID       `json:"tenant_id"`
	ActorAccountID   *uuid.UUID      `json:"actor_account_id,omitempty"`
	ActorUsername    string          `json:"actor_username,omitempty"`
	ActorDisplayName string          `json:"actor_display_name,omitempty"`
	Action           string          `json:"action"`
	ResourceType     string          `json:"resource_type"`
	ResourceID       *uuid.UUID      `json:"resource_id,omitempty"`
	OccurredAt       time.Time       `json:"occurred_at"`
	IPAddress        string          `json:"ip_address,omitempty"`
	UserAgent        string          `json:"user_agent,omitempty"`
	BeforeData       json.RawMessage `json:"before_data,omitempty"`
	AfterData        json.RawMessage `json:"after_data,omitempty"`
	Metadata         json.RawMessage `json:"metadata"`
}

type AuditLogListFilter struct {
	Page           PageRequest
	ActorAccountID *uuid.UUID
	Action         string
	ResourceType   string
	ResourceID     *uuid.UUID
	From           *time.Time
	To             *time.Time
	Keyword        string
	Sort           string
}

type AuditRepository interface {
	List(context.Context, uuid.UUID, AuditLogListFilter) (*PagedResult[*AuditLog], error)
	GetByID(context.Context, uuid.UUID, uuid.UUID) (*AuditLog, error)
	Write(context.Context, uuid.UUID, uuid.UUID, string, string, uuid.UUID, map[string]any, map[string]any, map[string]any) error
}

type pgAuditRepository struct{ db *sql.DB }

func NewAuditRepository(db *sql.DB) AuditRepository {
	return &pgAuditRepository{db: db}
}

const auditSelect = `
	SELECT audit.id,
	       audit.tenant_id,
	       audit.actor_account_id,
	       COALESCE(actor.username, ''),
	       COALESCE(actor.display_name, ''),
	       audit.action,
	       audit.resource_type,
	       audit.resource_id,
	       audit.occurred_at,
	       COALESCE(audit.ip_address::text, ''),
	       COALESCE(audit.user_agent, ''),
	       audit.before_data,
	       audit.after_data,
	       COALESCE(audit.metadata, '{}'::jsonb)
	FROM audit_logs audit
	LEFT JOIN accounts actor
	  ON actor.id = audit.actor_account_id
	 AND actor.tenant_id = audit.tenant_id`

func (r *pgAuditRepository) List(ctx context.Context, tenantID uuid.UUID, filter AuditLogListFilter) (*PagedResult[*AuditLog], error) {
	page := filter.Page.Normalize()
	where, args, err := auditWhere(tenantID, filter)
	if err != nil {
		return nil, err
	}
	order, err := auditSort(filter.Sort)
	if err != nil {
		return nil, err
	}
	clause := strings.Join(where, " AND ")
	var total int
	if err = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_logs audit LEFT JOIN accounts actor ON actor.id=audit.actor_account_id AND actor.tenant_id=audit.tenant_id WHERE `+clause, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count audit logs: %w", err)
	}
	args = append(args, page.PageSize, page.Offset())
	query := fmt.Sprintf("%s WHERE %s ORDER BY %s LIMIT $%d OFFSET $%d", auditSelect, clause, order, len(args)-1, len(args))
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list audit logs: %w", err)
	}
	defer rows.Close()
	items := make([]*AuditLog, 0)
	for rows.Next() {
		item, err := scanAuditLog(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &PagedResult[*AuditLog]{Items: items, Pagination: NewPagination(page, total)}, nil
}

func (r *pgAuditRepository) GetByID(ctx context.Context, tenantID, id uuid.UUID) (*AuditLog, error) {
	item, err := scanAuditLog(r.db.QueryRowContext(ctx, auditSelect+` WHERE audit.tenant_id=$1 AND audit.id=$2`, tenantID, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return item, nil
}

func (r *pgAuditRepository) Write(ctx context.Context, tenantID, actorID uuid.UUID, action, resourceType string, resourceID uuid.UUID, before, after, metadata map[string]any) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := writeAudit(ctx, tx, tenantID, actorID, action, resourceType, resourceID, before, after, metadata); err != nil {
		return err
	}
	return tx.Commit()
}

func auditWhere(tenantID uuid.UUID, filter AuditLogListFilter) ([]string, []any, error) {
	where := []string{"audit.tenant_id=$1"}
	args := []any{tenantID}
	if filter.ActorAccountID != nil {
		args = append(args, *filter.ActorAccountID)
		where = append(where, fmt.Sprintf("audit.actor_account_id=$%d", len(args)))
	}
	if filter.Action != "" {
		args = append(args, strings.TrimSpace(filter.Action))
		where = append(where, fmt.Sprintf("audit.action=$%d", len(args)))
	}
	if filter.ResourceType != "" {
		args = append(args, strings.TrimSpace(filter.ResourceType))
		where = append(where, fmt.Sprintf("audit.resource_type=$%d", len(args)))
	}
	if filter.ResourceID != nil {
		args = append(args, *filter.ResourceID)
		where = append(where, fmt.Sprintf("audit.resource_id=$%d", len(args)))
	}
	if (filter.From == nil) != (filter.To == nil) {
		return nil, nil, ErrInvalidArgument
	}
	if filter.From != nil {
		if !filter.To.After(*filter.From) {
			return nil, nil, ErrInvalidArgument
		}
		args = append(args, filter.From.UTC(), filter.To.UTC())
		where = append(where, fmt.Sprintf("audit.occurred_at >= $%d", len(args)-1), fmt.Sprintf("audit.occurred_at < $%d", len(args)))
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		args = append(args, "%"+strings.ToLower(keyword)+"%")
		where = append(where, fmt.Sprintf("(LOWER(audit.action) LIKE $%d OR LOWER(audit.resource_type) LIKE $%d OR LOWER(COALESCE(actor.username,'')) LIKE $%d OR LOWER(COALESCE(actor.display_name,'')) LIKE $%d)", len(args), len(args), len(args), len(args)))
	}
	return where, args, nil
}

func auditSort(value string) (string, error) {
	switch value {
	case "", "occurred_at:desc":
		return "audit.occurred_at DESC", nil
	case "occurred_at:asc":
		return "audit.occurred_at ASC", nil
	case "action:asc":
		return "audit.action ASC, audit.occurred_at DESC", nil
	case "action:desc":
		return "audit.action DESC, audit.occurred_at DESC", nil
	case "resource_type:asc":
		return "audit.resource_type ASC, audit.occurred_at DESC", nil
	case "resource_type:desc":
		return "audit.resource_type DESC, audit.occurred_at DESC", nil
	default:
		return "", ErrInvalidArgument
	}
}

func scanAuditLog(scanner interface{ Scan(...any) error }) (*AuditLog, error) {
	var actorID, resourceID uuid.NullUUID
	var beforeData, afterData []byte
	item := &AuditLog{}
	if err := scanner.Scan(
		&item.ID, &item.TenantID, &actorID, &item.ActorUsername, &item.ActorDisplayName,
		&item.Action, &item.ResourceType, &resourceID, &item.OccurredAt,
		&item.IPAddress, &item.UserAgent, &beforeData, &afterData, &item.Metadata,
	); err != nil {
		return nil, err
	}
	if actorID.Valid {
		item.ActorAccountID = &actorID.UUID
	}
	if resourceID.Valid {
		item.ResourceID = &resourceID.UUID
	}
	if len(beforeData) > 0 {
		item.BeforeData = json.RawMessage(beforeData)
	}
	if len(afterData) > 0 {
		item.AfterData = json.RawMessage(afterData)
	}
	if len(item.Metadata) == 0 {
		item.Metadata = json.RawMessage(`{}`)
	}
	return item, nil
}
