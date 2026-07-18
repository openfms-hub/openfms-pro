package handler

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type ReportHandler struct {
	repos *repository.Repositories
}

func NewReportHandler(repos *repository.Repositories) *ReportHandler {
	return &ReportHandler{repos: repos}
}

func (h *ReportHandler) OperationsSummary(w http.ResponseWriter, r *http.Request) {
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
	from, to, ok := parseReportRange(w, r)
	if !ok {
		return
	}
	assetType := r.URL.Query().Get("asset_type")
	if assetType != "" && assetType != "vehicle" {
		middleware.JSONError(w, http.StatusBadRequest, "report.invalid_asset_type", "Unsupported asset type")
		return
	}
	if h.repos == nil || h.repos.Reports == nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Report repository is unavailable")
		return
	}
	summary, err := h.repos.Reports.GetOperationsSummary(r.Context(), tenantID, repository.OperationsReportFilter{
		OrganizationID: orgID,
		From:           from,
		To:             to,
		AssetType:      "vehicle",
		Limit:          5,
	}, scope)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load operations report")
		return
	}
	middleware.JSON(w, http.StatusOK, newOperationsReportResponse(summary))
}

func parseReportRange(w http.ResponseWriter, r *http.Request) (time.Time, time.Time, bool) {
	now := time.Now().UTC()
	from := now.Add(-24 * time.Hour)
	to := now
	if raw := r.URL.Query().Get("from"); raw != "" {
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			middleware.JSONError(w, http.StatusBadRequest, "report.invalid_time_range", "Invalid from time")
			return time.Time{}, time.Time{}, false
		}
		from = parsed
	}
	if raw := r.URL.Query().Get("to"); raw != "" {
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			middleware.JSONError(w, http.StatusBadRequest, "report.invalid_time_range", "Invalid to time")
			return time.Time{}, time.Time{}, false
		}
		to = parsed
	}
	if to.Before(from) {
		middleware.JSONError(w, http.StatusBadRequest, "report.invalid_time_range", "to must be after from")
		return time.Time{}, time.Time{}, false
	}
	return from, to, true
}

type operationsReportResponse struct {
	GeneratedAt        time.Time                   `json:"generated_at"`
	From               time.Time                   `json:"from"`
	To                 time.Time                   `json:"to"`
	Assets             dashboardAssetSection       `json:"assets"`
	OpenAlerts         int                         `json:"open_alerts"`
	NewAlerts          int                         `json:"new_alerts"`
	ClosedAlerts       int                         `json:"closed_alerts"`
	ReportingAssets    int                         `json:"reporting_assets"`
	AlertTypes         []operationsAlertTypeBucket `json:"alert_types"`
	TopAlertAssets     []operationsAssetBucket     `json:"top_alert_assets"`
	RecentAssetReports []operationsAssetReport     `json:"recent_asset_reports"`
}

type operationsAlertTypeBucket struct {
	Type  string `json:"type"`
	Count int    `json:"count"`
}

type operationsAssetBucket struct {
	AssetID   string `json:"asset_id"`
	AssetName string `json:"asset_name"`
	AssetCode string `json:"asset_code"`
	Count     int    `json:"count"`
}

type operationsAssetReport struct {
	AssetID         string    `json:"asset_id"`
	AssetName       string    `json:"asset_name"`
	AssetCode       string    `json:"asset_code"`
	LastTelemetryAt time.Time `json:"last_telemetry_at"`
}

func newOperationsReportResponse(summary *repository.OperationsReportSummary) operationsReportResponse {
	if summary == nil {
		summary = &repository.OperationsReportSummary{}
	}
	out := operationsReportResponse{
		GeneratedAt:        summary.GeneratedAt,
		From:               summary.From,
		To:                 summary.To,
		Assets:             dashboardAssetSection{Visible: true, Total: summary.Assets.Total, Online: summary.Assets.Online, Offline: summary.Assets.Offline, Alerting: summary.Assets.Alerting},
		OpenAlerts:         summary.OpenAlerts,
		NewAlerts:          summary.NewAlerts,
		ClosedAlerts:       summary.ClosedAlerts,
		ReportingAssets:    summary.ReportingAssets,
		AlertTypes:         []operationsAlertTypeBucket{},
		TopAlertAssets:     []operationsAssetBucket{},
		RecentAssetReports: []operationsAssetReport{},
	}
	for _, item := range summary.AlertTypes {
		out.AlertTypes = append(out.AlertTypes, operationsAlertTypeBucket{Type: item.Type, Count: item.Count})
	}
	for _, item := range summary.TopAlertAssets {
		out.TopAlertAssets = append(out.TopAlertAssets, operationsAssetBucket{
			AssetID: item.AssetID.String(), AssetName: item.AssetName, AssetCode: item.AssetCode, Count: item.Count,
		})
	}
	for _, item := range summary.RecentAssetReports {
		out.RecentAssetReports = append(out.RecentAssetReports, operationsAssetReport{
			AssetID: item.AssetID.String(), AssetName: item.AssetName, AssetCode: item.AssetCode, LastTelemetryAt: item.LastTelemetryAt,
		})
	}
	return out
}
