package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
)

const dashboardDeviceStaleAfter = "30 minutes"

type DashboardRepository interface {
	GetOverview(ctx context.Context, tenantID uuid.UUID, filter DashboardOverviewFilter, scope *AccountScope) (*DashboardOverview, error)
}

type DashboardOverviewFilter struct {
	AccountID      uuid.UUID
	OrganizationID *uuid.UUID
	RecentLimit    int
}

type DashboardOverview struct {
	Assets        DashboardAssetSummary
	Devices       DashboardDeviceSummary
	Alerts        DashboardAlertSummary
	Unknowns      DashboardUnknownDeviceSummary
	Notifications DashboardNotificationSummary
}

type DashboardAssetSummary struct {
	Total    int
	Online   int
	Offline  int
	Alerting int
}

type DashboardDeviceSummary struct {
	Total   int
	Online  int
	Offline int
	Stale   int
}

type DashboardAlertSummary struct {
	Open         int
	Active       int
	Acknowledged int
	ClosedToday  int
	Recent       []*AlertListItem
}

type DashboardUnknownDeviceSummary struct {
	Open   int
	Recent []*UnknownDevice
}

type DashboardNotificationSummary struct {
	Unread int
	Recent []*NotificationRecord
}

type pgDashboardRepository struct {
	db            *sql.DB
	notifications NotificationRepository
}

func NewDashboardRepository(db *sql.DB) DashboardRepository {
	return &pgDashboardRepository{db: db, notifications: NewNotificationRepository(db)}
}

func (r *pgDashboardRepository) GetOverview(ctx context.Context, tenantID uuid.UUID, filter DashboardOverviewFilter, scope *AccountScope) (*DashboardOverview, error) {
	if scope == nil || !scope.HasBusinessScope() {
		return &DashboardOverview{}, nil
	}
	recentLimit := normalizeDashboardRecentLimit(filter.RecentLimit)
	overview := &DashboardOverview{}

	var err error
	if overview.Assets, err = r.assetSummary(ctx, tenantID, filter, scope); err != nil {
		return nil, err
	}
	if overview.Devices, err = r.deviceSummary(ctx, tenantID, filter, scope); err != nil {
		return nil, err
	}
	if overview.Alerts, err = r.alertSummary(ctx, tenantID, filter, scope, recentLimit); err != nil {
		return nil, err
	}
	if overview.Unknowns, err = r.unknownDeviceSummary(ctx, tenantID, filter, scope, recentLimit); err != nil {
		return nil, err
	}
	if overview.Notifications, err = r.notificationSummary(ctx, tenantID, filter, scope, recentLimit); err != nil {
		return nil, err
	}
	return overview, nil
}

func normalizeDashboardRecentLimit(limit int) int {
	if limit <= 0 {
		return 5
	}
	if limit > 10 {
		return 10
	}
	return limit
}

func (r *pgDashboardRepository) assetSummary(ctx context.Context, tenantID uuid.UUID, filter DashboardOverviewFilter, scope *AccountScope) (DashboardAssetSummary, error) {
	where, args := buildAssetListWhere(tenantID, AssetListFilter{OrganizationID: filter.OrganizationID}, scope)
	var summary DashboardAssetSummary
	err := r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE COALESCE(s.online_status, 'unknown') = 'online'),
			COUNT(*) FILTER (WHERE COALESCE(s.online_status, 'unknown') = 'offline'),
			COUNT(*) FILTER (WHERE COALESCE(open_alerts.open_alert_count, 0) > 0)
		`+assetWorkspaceFrom()+where, args...).Scan(&summary.Total, &summary.Online, &summary.Offline, &summary.Alerting)
	if err != nil {
		return DashboardAssetSummary{}, fmt.Errorf("dashboard asset summary: %w", err)
	}
	return summary, nil
}

func (r *pgDashboardRepository) deviceSummary(ctx context.Context, tenantID uuid.UUID, filter DashboardOverviewFilter, scope *AccountScope) (DashboardDeviceSummary, error) {
	where, args, visible := buildDeviceListWhere(tenantID, DeviceListFilter{OrganizationID: filter.OrganizationID}, scope)
	if !visible {
		return DashboardDeviceSummary{}, nil
	}
	var summary DashboardDeviceSummary
	err := r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE COALESCE(state.online_status, 'unknown') = 'online'),
			COUNT(*) FILTER (WHERE COALESCE(state.online_status, 'unknown') = 'offline'),
			COUNT(*) FILTER (WHERE state.last_seen_at IS NULL OR state.last_seen_at < NOW() - $`+fmt.Sprint(len(args)+1)+`::interval)
		FROM devices d
		LEFT JOIN device_models m ON m.id = d.model_id
		LEFT JOIN device_state_snapshots state ON state.device_id = d.id AND state.tenant_id = d.tenant_id
		`+where, append(args, dashboardDeviceStaleAfter)...).Scan(&summary.Total, &summary.Online, &summary.Offline, &summary.Stale)
	if err != nil {
		return DashboardDeviceSummary{}, fmt.Errorf("dashboard device summary: %w", err)
	}
	return summary, nil
}

func (r *pgDashboardRepository) alertSummary(ctx context.Context, tenantID uuid.UUID, filter DashboardOverviewFilter, scope *AccountScope, recentLimit int) (DashboardAlertSummary, error) {
	where, args, visible, err := buildAlertListWhere(tenantID, AlertListFilter{OrganizationID: filter.OrganizationID}, scope)
	if err != nil {
		return DashboardAlertSummary{}, err
	}
	if !visible {
		return DashboardAlertSummary{}, nil
	}
	var summary DashboardAlertSummary
	err = r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE alert.status <> 'closed'),
			COUNT(*) FILTER (WHERE alert.status = 'active'),
			COUNT(*) FILTER (WHERE alert.status = 'acknowledged'),
			COUNT(*) FILTER (WHERE alert.status = 'closed' AND alert.updated_at >= date_trunc('day', NOW()))
		FROM alerts alert `+alertListJoins()+where, args...).Scan(&summary.Open, &summary.Active, &summary.Acknowledged, &summary.ClosedToday)
	if err != nil {
		return DashboardAlertSummary{}, fmt.Errorf("dashboard alert summary: %w", err)
	}

	recentArgs := append(append([]any{}, args...), recentLimit)
	rows, err := r.db.QueryContext(ctx, alertListSelect()+where+` ORDER BY alert.last_seen_at DESC, alert.triggered_at DESC LIMIT $`+fmt.Sprint(len(recentArgs)), recentArgs...)
	if err != nil {
		return DashboardAlertSummary{}, fmt.Errorf("dashboard recent alerts: %w", err)
	}
	defer rows.Close()
	summary.Recent = []*AlertListItem{}
	for rows.Next() {
		item, err := scanAlertListItemRow(rows)
		if err != nil {
			return DashboardAlertSummary{}, err
		}
		summary.Recent = append(summary.Recent, item)
	}
	if err := rows.Err(); err != nil {
		return DashboardAlertSummary{}, err
	}
	return summary, nil
}

func (r *pgDashboardRepository) unknownDeviceSummary(ctx context.Context, tenantID uuid.UUID, filter DashboardOverviewFilter, scope *AccountScope, recentLimit int) (DashboardUnknownDeviceSummary, error) {
	if filter.OrganizationID != nil || !scope.CanSeeUnknownDevices() {
		return DashboardUnknownDeviceSummary{Recent: []*UnknownDevice{}}, nil
	}
	listFilter := UnknownDeviceListFilter{Status: "new", Sort: "last_seen_at:desc", Page: PageRequest{Page: 1, PageSize: recentLimit}}
	where, args := buildUnknownDeviceListWhere(tenantID, listFilter)
	var summary DashboardUnknownDeviceSummary
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM unknown_devices unknown_device `+where, args...).Scan(&summary.Open); err != nil {
		return DashboardUnknownDeviceSummary{}, fmt.Errorf("dashboard unknown device summary: %w", err)
	}
	args = append(args, recentLimit)
	rows, err := r.db.QueryContext(ctx, unknownDeviceSelect()+where+` ORDER BY unknown_device.last_seen_at DESC LIMIT $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return DashboardUnknownDeviceSummary{}, fmt.Errorf("dashboard recent unknown devices: %w", err)
	}
	defer rows.Close()
	summary.Recent = []*UnknownDevice{}
	for rows.Next() {
		item, err := scanUnknownDeviceRow(rows)
		if err != nil {
			return DashboardUnknownDeviceSummary{}, err
		}
		summary.Recent = append(summary.Recent, item)
	}
	if err := rows.Err(); err != nil {
		return DashboardUnknownDeviceSummary{}, err
	}
	return summary, nil
}

func (r *pgDashboardRepository) notificationSummary(ctx context.Context, tenantID uuid.UUID, filter DashboardOverviewFilter, scope *AccountScope, recentLimit int) (DashboardNotificationSummary, error) {
	if filter.AccountID == uuid.Nil {
		return DashboardNotificationSummary{Recent: []*NotificationRecord{}}, nil
	}
	visibleScope := scope
	if filter.OrganizationID != nil {
		visibleScope = &AccountScope{
			TenantID:        scope.TenantID,
			OrganizationIDs: []uuid.UUID{*filter.OrganizationID},
		}
	}
	unread, err := r.notifications.UnreadCountVisible(ctx, tenantID, filter.AccountID, visibleScope)
	if err != nil {
		return DashboardNotificationSummary{}, fmt.Errorf("dashboard unread notifications: %w", err)
	}
	recent, err := r.notifications.ListVisible(ctx, tenantID, filter.AccountID, visibleScope, NotificationListFilter{Limit: recentLimit})
	if err != nil {
		return DashboardNotificationSummary{}, fmt.Errorf("dashboard recent notifications: %w", err)
	}
	return DashboardNotificationSummary{Unread: unread, Recent: recent}, nil
}
