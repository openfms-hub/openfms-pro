package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type ReportRepository interface {
	GetOperationsSummary(ctx context.Context, tenantID uuid.UUID, filter OperationsReportFilter, scope *AccountScope) (*OperationsReportSummary, error)
}

type OperationsReportFilter struct {
	OrganizationID *uuid.UUID
	From           time.Time
	To             time.Time
	AssetType      string
	Limit          int
}

type OperationsReportSummary struct {
	GeneratedAt        time.Time
	From               time.Time
	To                 time.Time
	Assets             DashboardAssetSummary
	OpenAlerts         int
	NewAlerts          int
	ClosedAlerts       int
	ReportingAssets    int
	AlertTypes         []OperationsAlertTypeBucket
	TopAlertAssets     []OperationsAssetBucket
	RecentAssetReports []OperationsAssetReport
}

type OperationsAlertTypeBucket struct {
	Type  string
	Count int
}

type OperationsAssetBucket struct {
	AssetID   uuid.UUID
	AssetName string
	AssetCode string
	Count     int
}

type OperationsAssetReport struct {
	AssetID         uuid.UUID
	AssetName       string
	AssetCode       string
	LastTelemetryAt time.Time
}

type pgReportRepository struct {
	db *sql.DB
}

func NewReportRepository(db *sql.DB) ReportRepository {
	return &pgReportRepository{db: db}
}

func (r *pgReportRepository) GetOperationsSummary(ctx context.Context, tenantID uuid.UUID, filter OperationsReportFilter, scope *AccountScope) (*OperationsReportSummary, error) {
	if scope == nil || !scope.HasBusinessScope() {
		return &OperationsReportSummary{}, nil
	}
	if filter.From.IsZero() {
		filter.From = time.Now().UTC().Add(-24 * time.Hour)
	}
	if filter.To.IsZero() {
		filter.To = time.Now().UTC()
	}
	if filter.To.Before(filter.From) {
		filter.From, filter.To = filter.To, filter.From
	}
	if filter.Limit <= 0 || filter.Limit > 10 {
		filter.Limit = 5
	}

	where, args := buildAssetListWhere(tenantID, AssetListFilter{OrganizationID: filter.OrganizationID}, scope)
	summary := &OperationsReportSummary{GeneratedAt: time.Now().UTC(), From: filter.From, To: filter.To}

	var err error
	if summary.Assets, err = r.assetSummary(ctx, where, args); err != nil {
		return nil, err
	}
	if summary.OpenAlerts, summary.NewAlerts, summary.ClosedAlerts, err = r.alertCounts(ctx, where, args, filter); err != nil {
		return nil, err
	}
	if summary.ReportingAssets, err = r.reportingAssetCount(ctx, where, args, filter); err != nil {
		return nil, err
	}
	if summary.AlertTypes, err = r.alertTypes(ctx, where, args, filter); err != nil {
		return nil, err
	}
	if summary.TopAlertAssets, err = r.topAlertAssets(ctx, where, args, filter); err != nil {
		return nil, err
	}
	if summary.RecentAssetReports, err = r.recentAssetReports(ctx, where, args, filter); err != nil {
		return nil, err
	}
	return summary, nil
}

func visibleAssetsCTE(where string) string {
	return `WITH visible_assets AS (
		SELECT a.id, a.tenant_id, a.name, a.code
		` + assetWorkspaceFrom() + where + `
	)`
}

func (r *pgReportRepository) assetSummary(ctx context.Context, where string, args []any) (DashboardAssetSummary, error) {
	var summary DashboardAssetSummary
	err := r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE COALESCE(s.online_status, 'unknown') = 'online'),
			COUNT(*) FILTER (WHERE COALESCE(s.online_status, 'unknown') = 'offline'),
			COUNT(*) FILTER (WHERE COALESCE(open_alerts.open_alert_count, 0) > 0)
		`+assetWorkspaceFrom()+where, args...).Scan(&summary.Total, &summary.Online, &summary.Offline, &summary.Alerting)
	if err != nil {
		return DashboardAssetSummary{}, fmt.Errorf("operations report asset summary: %w", err)
	}
	return summary, nil
}

func (r *pgReportRepository) alertCounts(ctx context.Context, where string, args []any, filter OperationsReportFilter) (int, int, int, error) {
	queryArgs := append(append([]any{}, args...), filter.From, filter.To)
	fromIndex := len(args) + 1
	toIndex := len(args) + 2
	var openAlerts, newAlerts, closedAlerts int
	err := r.db.QueryRowContext(ctx, visibleAssetsCTE(where)+fmt.Sprintf(`
		SELECT
			COUNT(*) FILTER (WHERE alert.status <> 'closed'),
			COUNT(*) FILTER (WHERE alert.triggered_at >= $%d AND alert.triggered_at <= $%d),
			COUNT(*) FILTER (WHERE alert.status = 'closed' AND alert.updated_at >= $%d AND alert.updated_at <= $%d)
		FROM alerts alert
		JOIN visible_assets va ON va.id = alert.asset_id AND va.tenant_id = alert.tenant_id`, fromIndex, toIndex, fromIndex, toIndex), queryArgs...).Scan(&openAlerts, &newAlerts, &closedAlerts)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("operations report alert counts: %w", err)
	}
	return openAlerts, newAlerts, closedAlerts, nil
}

func (r *pgReportRepository) reportingAssetCount(ctx context.Context, where string, args []any, filter OperationsReportFilter) (int, error) {
	queryArgs := append(append([]any{}, args...), filter.From, filter.To)
	fromIndex := len(args) + 1
	toIndex := len(args) + 2
	var count int
	err := r.db.QueryRowContext(ctx, visibleAssetsCTE(where)+fmt.Sprintf(`
		SELECT COUNT(DISTINCT observation.asset_id)
		FROM telemetry_observations observation
		JOIN visible_assets va ON va.id = observation.asset_id AND va.tenant_id = observation.tenant_id
		WHERE observation.ts >= $%d AND observation.ts <= $%d`, fromIndex, toIndex), queryArgs...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("operations report reporting assets: %w", err)
	}
	return count, nil
}

func (r *pgReportRepository) alertTypes(ctx context.Context, where string, args []any, filter OperationsReportFilter) ([]OperationsAlertTypeBucket, error) {
	queryArgs := append(append([]any{}, args...), filter.From, filter.To, filter.Limit)
	fromIndex := len(args) + 1
	toIndex := len(args) + 2
	limitIndex := len(args) + 3
	rows, err := r.db.QueryContext(ctx, visibleAssetsCTE(where)+fmt.Sprintf(`
		SELECT alert.type, COUNT(*)
		FROM alerts alert
		JOIN visible_assets va ON va.id = alert.asset_id AND va.tenant_id = alert.tenant_id
		WHERE alert.triggered_at >= $%d AND alert.triggered_at <= $%d
		GROUP BY alert.type
		ORDER BY COUNT(*) DESC, alert.type ASC
		LIMIT $%d`, fromIndex, toIndex, limitIndex), queryArgs...)
	if err != nil {
		return nil, fmt.Errorf("operations report alert types: %w", err)
	}
	defer rows.Close()
	out := []OperationsAlertTypeBucket{}
	for rows.Next() {
		var item OperationsAlertTypeBucket
		if err := rows.Scan(&item.Type, &item.Count); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *pgReportRepository) topAlertAssets(ctx context.Context, where string, args []any, filter OperationsReportFilter) ([]OperationsAssetBucket, error) {
	queryArgs := append(append([]any{}, args...), filter.From, filter.To, filter.Limit)
	fromIndex := len(args) + 1
	toIndex := len(args) + 2
	limitIndex := len(args) + 3
	rows, err := r.db.QueryContext(ctx, visibleAssetsCTE(where)+fmt.Sprintf(`
		SELECT va.id, COALESCE(va.name, ''), COALESCE(va.code, ''), COUNT(*)
		FROM alerts alert
		JOIN visible_assets va ON va.id = alert.asset_id AND va.tenant_id = alert.tenant_id
		WHERE alert.triggered_at >= $%d AND alert.triggered_at <= $%d
		GROUP BY va.id, va.name, va.code
		ORDER BY COUNT(*) DESC, va.code ASC
		LIMIT $%d`, fromIndex, toIndex, limitIndex), queryArgs...)
	if err != nil {
		return nil, fmt.Errorf("operations report top alert assets: %w", err)
	}
	defer rows.Close()
	out := []OperationsAssetBucket{}
	for rows.Next() {
		var item OperationsAssetBucket
		if err := rows.Scan(&item.AssetID, &item.AssetName, &item.AssetCode, &item.Count); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (r *pgReportRepository) recentAssetReports(ctx context.Context, where string, args []any, filter OperationsReportFilter) ([]OperationsAssetReport, error) {
	queryArgs := append(append([]any{}, args...), filter.From, filter.To, filter.Limit)
	fromIndex := len(args) + 1
	toIndex := len(args) + 2
	limitIndex := len(args) + 3
	rows, err := r.db.QueryContext(ctx, visibleAssetsCTE(where)+fmt.Sprintf(`
		SELECT va.id, COALESCE(va.name, ''), COALESCE(va.code, ''), MAX(observation.ts)
		FROM telemetry_observations observation
		JOIN visible_assets va ON va.id = observation.asset_id AND va.tenant_id = observation.tenant_id
		WHERE observation.ts >= $%d AND observation.ts <= $%d
		GROUP BY va.id, va.name, va.code
		ORDER BY MAX(observation.ts) DESC, va.code ASC
		LIMIT $%d`, fromIndex, toIndex, limitIndex), queryArgs...)
	if err != nil {
		return nil, fmt.Errorf("operations report recent asset reports: %w", err)
	}
	defer rows.Close()
	out := []OperationsAssetReport{}
	for rows.Next() {
		var item OperationsAssetReport
		if err := rows.Scan(&item.AssetID, &item.AssetName, &item.AssetCode, &item.LastTelemetryAt); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}
