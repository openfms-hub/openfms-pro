package repository

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/google/uuid"
)

var markerColorPattern = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

var allowedMarkerStates = map[string]bool{
	"alert_active":   true,
	"stale":          true,
	"offline":        true,
	"online_moving":  true,
	"online_stopped": true,
	"unknown":        true,
}

var allowedMarkerIconKeys = map[string]bool{
	"vehicle":       true,
	"truck":         true,
	"bus":           true,
	"van":           true,
	"ship":          true,
	"person":        true,
	"pet":           true,
	"drone":         true,
	"default_asset": true,
}

type AssetMarkerRule struct {
	ID          uuid.UUID `json:"id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	AssetType   string    `json:"asset_type"`
	StateKey    string    `json:"state_key"`
	IconKey     string    `json:"icon_key"`
	Color       string    `json:"color"`
	Priority    int       `json:"priority"`
	Label       string    `json:"label"`
	Description string    `json:"description"`
	Enabled     bool      `json:"enabled"`
	CreatedAt   string    `json:"created_at"`
	UpdatedAt   string    `json:"updated_at"`
}

type AssetMarkerRuleInput struct {
	ID          uuid.UUID
	AssetType   string
	StateKey    string
	IconKey     string
	Color       string
	Priority    int
	Label       string
	Description string
	Enabled     bool
}

type AssetMarkerRuleRepository interface {
	List(ctx context.Context, tenantID uuid.UUID) ([]AssetMarkerRule, error)
	Replace(ctx context.Context, tenantID uuid.UUID, actorID uuid.UUID, inputs []AssetMarkerRuleInput) ([]AssetMarkerRule, error)
}

type pgAssetMarkerRuleRepository struct {
	db *sql.DB
}

func NewAssetMarkerRuleRepository(db *sql.DB) AssetMarkerRuleRepository {
	return &pgAssetMarkerRuleRepository{db: db}
}

func (r *pgAssetMarkerRuleRepository) List(ctx context.Context, tenantID uuid.UUID) ([]AssetMarkerRule, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, tenant_id, asset_type, state_key, icon_key, color, priority, label, description, enabled, created_at::text, updated_at::text
		FROM asset_marker_rules
		WHERE tenant_id = $1
		ORDER BY asset_type ASC, priority ASC, state_key ASC`,
		tenantID,
	)
	if err != nil {
		return nil, fmt.Errorf("list asset marker rules: %w", err)
	}
	defer rows.Close()

	items := []AssetMarkerRule{}
	for rows.Next() {
		item, err := scanAssetMarkerRule(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate asset marker rules: %w", err)
	}
	if len(items) == 0 {
		if err := r.seedDefaults(ctx, tenantID); err != nil {
			return nil, err
		}
		return r.List(ctx, tenantID)
	}
	return items, nil
}

func (r *pgAssetMarkerRuleRepository) Replace(ctx context.Context, tenantID uuid.UUID, actorID uuid.UUID, inputs []AssetMarkerRuleInput) ([]AssetMarkerRule, error) {
	if tenantID == uuid.Nil || len(inputs) == 0 {
		return nil, ErrInvalidArgument
	}
	normalized := make([]AssetMarkerRuleInput, 0, len(inputs))
	seen := map[string]bool{}
	for _, input := range inputs {
		item, err := normalizeAssetMarkerRuleInput(input)
		if err != nil {
			return nil, err
		}
		key := item.AssetType + ":" + item.StateKey
		if seen[key] {
			return nil, ErrInvalidArgument
		}
		seen[key] = true
		normalized = append(normalized, item)
	}
	sort.Slice(normalized, func(i, j int) bool {
		if normalized[i].AssetType == normalized[j].AssetType {
			return normalized[i].Priority < normalized[j].Priority
		}
		return normalized[i].AssetType < normalized[j].AssetType
	})

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin marker rule replace: %w", err)
	}
	defer tx.Rollback()

	before, err := listAssetMarkerRulesTx(ctx, tx, tenantID)
	if err != nil {
		return nil, err
	}
	for _, input := range normalized {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO asset_marker_rules (
				tenant_id, asset_type, state_key, icon_key, color, priority, label, description, enabled, updated_at
			)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,NOW())
			ON CONFLICT (tenant_id, asset_type, state_key) DO UPDATE
			SET icon_key = EXCLUDED.icon_key,
			    color = EXCLUDED.color,
			    priority = EXCLUDED.priority,
			    label = EXCLUDED.label,
			    description = EXCLUDED.description,
			    enabled = EXCLUDED.enabled,
			    updated_at = NOW()`,
			tenantID,
			input.AssetType,
			input.StateKey,
			input.IconKey,
			input.Color,
			input.Priority,
			input.Label,
			input.Description,
			input.Enabled,
		)
		if err != nil {
			return nil, fmt.Errorf("upsert asset marker rule: %w", err)
		}
	}
	after, err := listAssetMarkerRulesTx(ctx, tx, tenantID)
	if err != nil {
		return nil, err
	}
	if err := writeAudit(ctx, tx, tenantID, actorID, "asset_marker_rules.replaced", "asset_marker_rules", tenantID, map[string]any{"rules": auditAssetMarkerRules(before)}, map[string]any{"rules": auditAssetMarkerRules(after)}, map[string]any{"source": "asset_marker_rules_api"}); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit marker rule replace: %w", err)
	}
	return after, nil
}

func (r *pgAssetMarkerRuleRepository) seedDefaults(ctx context.Context, tenantID uuid.UUID) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO asset_marker_rules (tenant_id, asset_type, state_key, icon_key, color, priority, label, description, enabled)
		VALUES
			($1, 'vehicle', 'alert_active', 'vehicle', '#dc2626', 10, 'Active alert', 'Asset has open alerts', TRUE),
			($1, 'vehicle', 'stale', 'vehicle', '#f59e0b', 20, 'Data stale', 'Asset telemetry is stale', TRUE),
			($1, 'vehicle', 'offline', 'vehicle', '#64748b', 30, 'Offline', 'Asset is offline', TRUE),
			($1, 'vehicle', 'online_moving', 'vehicle', '#16a34a', 40, 'Moving', 'Asset is online and moving', TRUE),
			($1, 'vehicle', 'online_stopped', 'vehicle', '#2563eb', 50, 'Stopped', 'Asset is online but stopped', TRUE),
			($1, 'vehicle', 'unknown', 'vehicle', '#475569', 60, 'Unknown', 'Asset state is unknown', TRUE)
		ON CONFLICT (tenant_id, asset_type, state_key) DO NOTHING`,
		tenantID,
	)
	if err != nil {
		return fmt.Errorf("seed default asset marker rules: %w", err)
	}
	return nil
}

func listAssetMarkerRulesTx(ctx context.Context, tx *sql.Tx, tenantID uuid.UUID) ([]AssetMarkerRule, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT id, tenant_id, asset_type, state_key, icon_key, color, priority, label, description, enabled, created_at::text, updated_at::text
		FROM asset_marker_rules
		WHERE tenant_id = $1
		ORDER BY asset_type ASC, priority ASC, state_key ASC`,
		tenantID,
	)
	if err != nil {
		return nil, fmt.Errorf("list asset marker rules tx: %w", err)
	}
	defer rows.Close()
	items := []AssetMarkerRule{}
	for rows.Next() {
		item, err := scanAssetMarkerRule(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate asset marker rules tx: %w", err)
	}
	return items, nil
}

func scanAssetMarkerRule(scanner interface {
	Scan(dest ...any) error
}) (AssetMarkerRule, error) {
	var item AssetMarkerRule
	if err := scanner.Scan(
		&item.ID,
		&item.TenantID,
		&item.AssetType,
		&item.StateKey,
		&item.IconKey,
		&item.Color,
		&item.Priority,
		&item.Label,
		&item.Description,
		&item.Enabled,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		return AssetMarkerRule{}, fmt.Errorf("scan asset marker rule: %w", err)
	}
	return item, nil
}

func normalizeAssetMarkerRuleInput(input AssetMarkerRuleInput) (AssetMarkerRuleInput, error) {
	input.AssetType = strings.ToLower(strings.TrimSpace(input.AssetType))
	input.StateKey = strings.ToLower(strings.TrimSpace(input.StateKey))
	input.IconKey = strings.ToLower(strings.TrimSpace(input.IconKey))
	input.Color = strings.TrimSpace(input.Color)
	input.Label = strings.TrimSpace(input.Label)
	input.Description = strings.TrimSpace(input.Description)
	if input.AssetType == "" {
		input.AssetType = "vehicle"
	}
	if input.IconKey == "" {
		input.IconKey = "default_asset"
	}
	if input.Priority <= 0 || input.Label == "" || len(input.Label) > 128 {
		return input, ErrInvalidArgument
	}
	if !allowedMarkerStates[input.StateKey] || !allowedMarkerIconKeys[input.IconKey] || !markerColorPattern.MatchString(input.Color) {
		return input, ErrInvalidArgument
	}
	return input, nil
}

func auditAssetMarkerRules(items []AssetMarkerRule) []map[string]any {
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		out = append(out, map[string]any{
			"asset_type":  item.AssetType,
			"state_key":   item.StateKey,
			"icon_key":    item.IconKey,
			"color":       item.Color,
			"priority":    item.Priority,
			"label":       item.Label,
			"description": item.Description,
			"enabled":     item.Enabled,
		})
	}
	return out
}
