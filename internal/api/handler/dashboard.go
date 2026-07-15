package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type DashboardHandler struct {
	repos *repository.Repositories
}

func NewDashboardHandler(repos *repository.Repositories) *DashboardHandler {
	return &DashboardHandler{repos: repos}
}

func (h *DashboardHandler) Overview(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		middleware.JSONError(w, http.StatusUnauthorized, "common.unauthorized", "Authentication required")
		return
	}
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return
	}
	accountID, err := uuid.Parse(claims.UserID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid account ID")
		return
	}
	scope, ok := resolveHandlerAccountScope(w, r, h.repos, tenantID, claims.UserID)
	if !ok {
		return
	}
	if scope == nil || !scope.HasBusinessScope() {
		middleware.JSONError(w, http.StatusForbidden, "scope.required", "Business scope is required")
		return
	}
	orgID, ok := parseDashboardOrganizationID(w, r)
	if !ok {
		return
	}
	if !scope.CanUseOrganizationFilter(orgID) {
		middleware.JSONError(w, http.StatusForbidden, "scope.out_of_scope", "Organization is outside current scope")
		return
	}
	recentLimit, ok := parseDashboardRecentLimit(w, r)
	if !ok {
		return
	}
	if h.repos == nil || h.repos.Dashboard == nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Dashboard repository is unavailable")
		return
	}
	overview, err := h.repos.Dashboard.GetOverview(r.Context(), tenantID, repository.DashboardOverviewFilter{
		AccountID:      accountID,
		OrganizationID: orgID,
		RecentLimit:    recentLimit,
	}, scope)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load dashboard overview")
		return
	}
	permissions, _ := auth.PermissionsFromContext(r.Context())
	middleware.JSON(w, http.StatusOK, newDashboardOverviewResponse(tenantID, orgID, scope, overview, permissions))
}

func parseDashboardOrganizationID(w http.ResponseWriter, r *http.Request) (*uuid.UUID, bool) {
	raw := r.URL.Query().Get("organization_id")
	if raw == "" {
		return nil, true
	}
	parsed, err := uuid.Parse(raw)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid organization ID")
		return nil, false
	}
	return &parsed, true
}

func parseDashboardRecentLimit(w http.ResponseWriter, r *http.Request) (int, bool) {
	raw := r.URL.Query().Get("recent_limit")
	if raw == "" {
		return 5, true
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil || parsed < 1 || parsed > 10 {
		middleware.JSONError(w, http.StatusBadRequest, "dashboard.invalid_recent_limit", "recent_limit must be between 1 and 10")
		return 0, false
	}
	return parsed, true
}

type dashboardOverviewResponse struct {
	Scope       dashboardScopeResponse    `json:"scope"`
	Sections    dashboardSectionsResponse `json:"sections"`
	QuickLinks  []dashboardQuickLink      `json:"quick_links"`
	GeneratedAt time.Time                 `json:"generated_at"`
}

type dashboardScopeResponse struct {
	TenantID         string  `json:"tenant_id"`
	OrganizationID   *string `json:"organization_id"`
	OrganizationName string  `json:"organization_name,omitempty"`
	ScopeKind        string  `json:"scope_kind"`
}

type dashboardSectionsResponse struct {
	Assets         dashboardAssetSection         `json:"assets"`
	Devices        dashboardDeviceSection        `json:"devices"`
	Alerts         dashboardAlertSection         `json:"alerts"`
	UnknownDevices dashboardUnknownDeviceSection `json:"unknown_devices"`
	Notifications  dashboardNotificationSection  `json:"notifications"`
}

type dashboardAssetSection struct {
	Visible  bool `json:"visible"`
	Total    int  `json:"total"`
	Online   int  `json:"online"`
	Offline  int  `json:"offline"`
	Alerting int  `json:"alerting"`
}

type dashboardDeviceSection struct {
	Visible bool `json:"visible"`
	Total   int  `json:"total"`
	Online  int  `json:"online"`
	Offline int  `json:"offline"`
	Stale   int  `json:"stale"`
}

type dashboardAlertSection struct {
	Visible      bool                   `json:"visible"`
	Open         int                    `json:"open"`
	Active       int                    `json:"active"`
	Acknowledged int                    `json:"acknowledged"`
	ClosedToday  int                    `json:"closed_today"`
	Recent       []dashboardRecentAlert `json:"recent"`
}

type dashboardUnknownDeviceSection struct {
	Visible bool                           `json:"visible"`
	Open    int                            `json:"open"`
	Recent  []dashboardRecentUnknownDevice `json:"recent"`
}

type dashboardNotificationSection struct {
	Visible bool                          `json:"visible"`
	Unread  int                           `json:"unread"`
	Recent  []dashboardRecentNotification `json:"recent"`
}

type dashboardRecentAlert struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	Type       string    `json:"type"`
	Severity   string    `json:"severity"`
	Status     string    `json:"status"`
	AssetID    *string   `json:"asset_id"`
	AssetName  string    `json:"asset_name,omitempty"`
	AssetCode  string    `json:"asset_code,omitempty"`
	DeviceName string    `json:"device_name,omitempty"`
	LastSeenAt time.Time `json:"last_seen_at"`
}

type dashboardRecentUnknownDevice struct {
	ID              string    `json:"id"`
	Protocol        string    `json:"protocol"`
	IdentityType    string    `json:"identity_type"`
	NormalizedValue string    `json:"normalized_value"`
	Status          string    `json:"status"`
	LastSeenAt      time.Time `json:"last_seen_at"`
}

type dashboardRecentNotification struct {
	ID        string    `json:"id"`
	AlertID   *string   `json:"alert_id"`
	Channel   string    `json:"channel"`
	Status    string    `json:"status"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
}

type dashboardQuickLink struct {
	Key        string `json:"key"`
	LabelKey   string `json:"label_key"`
	Path       string `json:"path"`
	Permission string `json:"permission"`
}

func newDashboardOverviewResponse(tenantID uuid.UUID, orgID *uuid.UUID, scope *repository.AccountScope, overview *repository.DashboardOverview, permissions []string) dashboardOverviewResponse {
	if overview == nil {
		overview = &repository.DashboardOverview{}
	}
	permSet := permissionSet(permissions)
	assetSection := dashboardAssetSection{Visible: permSet["vehicle:read"]}
	if assetSection.Visible {
		assetSection.Total = overview.Assets.Total
		assetSection.Online = overview.Assets.Online
		assetSection.Offline = overview.Assets.Offline
		assetSection.Alerting = overview.Assets.Alerting
	}
	deviceSection := dashboardDeviceSection{Visible: permSet["device:read"]}
	if deviceSection.Visible {
		deviceSection.Total = overview.Devices.Total
		deviceSection.Online = overview.Devices.Online
		deviceSection.Offline = overview.Devices.Offline
		deviceSection.Stale = overview.Devices.Stale
	}
	alertSection := dashboardAlertSection{Visible: permSet["alert:read"], Recent: []dashboardRecentAlert{}}
	if alertSection.Visible {
		alertSection.Open = overview.Alerts.Open
		alertSection.Active = overview.Alerts.Active
		alertSection.Acknowledged = overview.Alerts.Acknowledged
		alertSection.ClosedToday = overview.Alerts.ClosedToday
		alertSection.Recent = newDashboardRecentAlerts(overview.Alerts.Recent)
	}
	unknownSection := dashboardUnknownDeviceSection{
		Visible: permSet["unknown_device:read"] && orgID == nil && scope != nil && scope.CanSeeUnknownDevices(),
		Recent:  []dashboardRecentUnknownDevice{},
	}
	if unknownSection.Visible {
		unknownSection.Open = overview.Unknowns.Open
		unknownSection.Recent = newDashboardRecentUnknownDevices(overview.Unknowns.Recent)
	}
	notificationSection := dashboardNotificationSection{Visible: permSet["alert:read"], Recent: []dashboardRecentNotification{}}
	if notificationSection.Visible {
		notificationSection.Unread = overview.Notifications.Unread
		notificationSection.Recent = newDashboardRecentNotifications(overview.Notifications.Recent)
	}
	return dashboardOverviewResponse{
		Scope: newDashboardScopeResponse(tenantID, orgID, scope),
		Sections: dashboardSectionsResponse{
			Assets:         assetSection,
			Devices:        deviceSection,
			Alerts:         alertSection,
			UnknownDevices: unknownSection,
			Notifications:  notificationSection,
		},
		QuickLinks:  newDashboardQuickLinks(permSet, scope),
		GeneratedAt: time.Now().UTC(),
	}
}

func newDashboardScopeResponse(tenantID uuid.UUID, orgID *uuid.UUID, scope *repository.AccountScope) dashboardScopeResponse {
	response := dashboardScopeResponse{TenantID: tenantID.String(), ScopeKind: "tenant"}
	if orgID != nil {
		id := orgID.String()
		response.OrganizationID = &id
		response.ScopeKind = "organization"
		response.OrganizationName = organizationNameInScope(scope, *orgID)
		return response
	}
	if scope != nil && !scope.HasTenantScope {
		response.ScopeKind = "organization"
		if len(scope.RootOrganizationIDs) == 1 {
			id := scope.RootOrganizationIDs[0].String()
			response.OrganizationID = &id
			response.OrganizationName = organizationNameInScope(scope, scope.RootOrganizationIDs[0])
		}
	}
	return response
}

func organizationNameInScope(scope *repository.AccountScope, id uuid.UUID) string {
	if scope == nil {
		return ""
	}
	for _, org := range scope.Organizations {
		if org != nil && org.ID == id {
			return org.Name
		}
	}
	return ""
}

func permissionSet(permissions []string) map[string]bool {
	out := make(map[string]bool, len(permissions))
	for _, permission := range permissions {
		out[permission] = true
	}
	return out
}

func newDashboardRecentAlerts(items []*repository.AlertListItem) []dashboardRecentAlert {
	out := make([]dashboardRecentAlert, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		var assetID *string
		if item.AssetID != nil {
			id := item.AssetID.String()
			assetID = &id
		}
		out = append(out, dashboardRecentAlert{
			ID:         item.ID.String(),
			Title:      item.Title,
			Type:       item.Type,
			Severity:   item.Severity,
			Status:     item.Status,
			AssetID:    assetID,
			AssetName:  item.AssetName,
			AssetCode:  item.AssetCode,
			DeviceName: item.DeviceName,
			LastSeenAt: item.LastSeenAt,
		})
	}
	return out
}

func newDashboardRecentUnknownDevices(items []*repository.UnknownDevice) []dashboardRecentUnknownDevice {
	out := make([]dashboardRecentUnknownDevice, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		out = append(out, dashboardRecentUnknownDevice{
			ID:              item.ID.String(),
			Protocol:        item.Protocol,
			IdentityType:    item.IdentityType,
			NormalizedValue: item.NormalizedValue,
			Status:          item.Status,
			LastSeenAt:      item.LastSeenAt,
		})
	}
	return out
}

func newDashboardRecentNotifications(items []*repository.NotificationRecord) []dashboardRecentNotification {
	out := make([]dashboardRecentNotification, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		var alertID *string
		if item.AlertID != nil {
			id := item.AlertID.String()
			alertID = &id
		}
		out = append(out, dashboardRecentNotification{
			ID:        item.ID.String(),
			AlertID:   alertID,
			Channel:   item.Channel,
			Status:    item.Status,
			Title:     item.Title,
			CreatedAt: item.CreatedAt,
		})
	}
	return out
}

func newDashboardQuickLinks(permissions map[string]bool, scope *repository.AccountScope) []dashboardQuickLink {
	links := []dashboardQuickLink{}
	add := func(permission, key, labelKey, path string) {
		if permissions[permission] {
			links = append(links, dashboardQuickLink{Key: key, LabelKey: labelKey, Path: path, Permission: permission})
		}
	}
	add("vehicle:read", "assets", "nav.assets", "/vehicles")
	add("device:read", "devices", "nav.devices", "/devices")
	add("alert:read", "alerts", "nav.alerts", "/alerts")
	add("alert:read", "map", "nav.map", "/map")
	if scope != nil && scope.HasTenantScope {
		add("unknown_device:read", "unknown_devices", "nav.unknown_devices", "/unknown-devices")
		add("account:read", "accounts", "nav.accounts", "/accounts")
		add("role:read", "roles", "nav.roles", "/roles")
		add("audit:read", "audit_logs", "nav.audit_logs", "/audit-logs")
	}
	return links
}
