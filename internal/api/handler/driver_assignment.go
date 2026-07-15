package handler

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type DriverAssignmentHandler struct{ repos *repository.Repositories }

func NewDriverAssignmentHandler(repos *repository.Repositories) *DriverAssignmentHandler {
	return &DriverAssignmentHandler{repos: repos}
}

var driverAssignmentSorts = []string{
	"effective_from:asc", "effective_from:desc",
	"effective_to:asc", "effective_to:desc",
	"created_at:asc", "created_at:desc",
	"updated_at:asc", "updated_at:desc",
}

var driverAssignmentTypes = []string{"primary", "temporary", "shift"}
var driverAssignmentStatuses = []string{"current", "upcoming", "ended"}

type driverAssignmentCreateRequest struct {
	DriverID       uuid.UUID `json:"driver_id"`
	AssetID        uuid.UUID `json:"asset_id"`
	AssignmentType string    `json:"assignment_type"`
	EffectiveFrom  string    `json:"effective_from"`
	EffectiveTo    *string   `json:"effective_to"`
}

type driverAssignmentEndRequest struct {
	EffectiveTo *string `json:"effective_to"`
}

type driverAssignmentResponse struct {
	ID             uuid.UUID  `json:"id"`
	TenantID       uuid.UUID  `json:"tenant_id"`
	DriverID       uuid.UUID  `json:"driver_id"`
	PersonID       uuid.UUID  `json:"person_id"`
	DriverName     string     `json:"driver_name"`
	EmployeeNo     string     `json:"employee_no"`
	DriverOrgID    *uuid.UUID `json:"driver_org_id"`
	DriverOrgName  string     `json:"driver_org_name"`
	AssetID        uuid.UUID  `json:"asset_id"`
	AssetCode      string     `json:"asset_code"`
	AssetName      string     `json:"asset_name"`
	AssetOrgID     *uuid.UUID `json:"asset_org_id"`
	AssetOrgName   string     `json:"asset_org_name"`
	AssignmentType string     `json:"assignment_type"`
	Status         string     `json:"status"`
	EffectiveFrom  time.Time  `json:"effective_from"`
	EffectiveTo    *time.Time `json:"effective_to"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

func (h *DriverAssignmentHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, _, scope, ok := h.requestContext(w, r)
	if !ok {
		return
	}
	query, ok := parseListQuery(w, r, listQueryOptions{DefaultSort: "effective_from:desc", AllowedSorts: driverAssignmentSorts})
	if !ok {
		return
	}
	driverID, ok := optionalUUIDQuery(w, r, "driver_id")
	if !ok {
		return
	}
	assetID, ok := optionalUUIDQuery(w, r, "asset_id")
	if !ok {
		return
	}
	assignmentType := r.URL.Query().Get("assignment_type")
	if assignmentType != "" && !stringInSlice(assignmentType, driverAssignmentTypes) {
		middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid assignment type")
		return
	}
	status := r.URL.Query().Get("status")
	if status != "" && !stringInSlice(status, driverAssignmentStatuses) {
		middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid assignment status")
		return
	}
	from, to, ok := parseAssignmentWindow(w, r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if !ok {
		return
	}
	result, err := h.repos.Assignments.ListManagement(r.Context(), tenantID, repository.DriverAssignmentListFilter{
		Page: query.Page, DriverID: driverID, AssetID: assetID, OrganizationID: query.OrganizationID,
		AssignmentType: assignmentType, Status: status, From: from, To: to, Sort: query.Sort,
	}, scope)
	if err != nil {
		h.writeError(w, err)
		return
	}
	items := make([]driverAssignmentResponse, 0, len(result.Items))
	for _, item := range result.Items {
		items = append(items, newDriverAssignmentResponse(item))
	}
	middleware.JSON(w, http.StatusOK, newListResponse(items, result.Pagination))
}

func (h *DriverAssignmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	tenantID, actorID, scope, ok := h.requestContext(w, r)
	if !ok {
		return
	}
	var req driverAssignmentCreateRequest
	if !decodeStrictJSON(w, r, &req) {
		return
	}
	if req.DriverID == uuid.Nil || req.AssetID == uuid.Nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Driver and asset are required")
		return
	}
	if !stringInSlice(req.AssignmentType, driverAssignmentTypes) {
		middleware.JSONError(w, http.StatusBadRequest, "assignment.invalid_type", "Invalid assignment type")
		return
	}
	effectiveFrom, err := parseRequiredRFC3339(req.EffectiveFrom)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "assignment.invalid_time", "Invalid effective time")
		return
	}
	effectiveTo, err := parseOptionalRFC3339(req.EffectiveTo)
	if err != nil || effectiveTo != nil && !effectiveTo.After(effectiveFrom) {
		middleware.JSONError(w, http.StatusBadRequest, "assignment.invalid_time", "Invalid effective time")
		return
	}
	item, err := h.repos.Assignments.Create(r.Context(), tenantID, actorID, repository.DriverAssignmentCreate{
		DriverID: req.DriverID, AssetID: req.AssetID, AssignmentType: req.AssignmentType,
		EffectiveFrom: effectiveFrom, EffectiveTo: effectiveTo,
	}, scope)
	if err != nil {
		h.writeError(w, err)
		return
	}
	middleware.JSON(w, http.StatusCreated, newDriverAssignmentResponse(item))
}

func (h *DriverAssignmentHandler) Get(w http.ResponseWriter, r *http.Request) {
	tenantID, _, scope, ok := h.requestContext(w, r)
	if !ok {
		return
	}
	id, ok := resourceID(w, r, "assignment")
	if !ok {
		return
	}
	item, err := h.repos.Assignments.GetDetail(r.Context(), tenantID, id, scope)
	if err != nil {
		h.writeError(w, err)
		return
	}
	middleware.JSON(w, http.StatusOK, newDriverAssignmentResponse(item))
}

func (h *DriverAssignmentHandler) End(w http.ResponseWriter, r *http.Request) {
	tenantID, actorID, scope, ok := h.requestContext(w, r)
	if !ok {
		return
	}
	id, ok := resourceID(w, r, "assignment")
	if !ok {
		return
	}
	var req driverAssignmentEndRequest
	if !decodeStrictJSON(w, r, &req) {
		return
	}
	effectiveTo, err := parseOptionalRFC3339(req.EffectiveTo)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "assignment.invalid_time", "Invalid effective time")
		return
	}
	item, err := h.repos.Assignments.End(r.Context(), tenantID, actorID, id, repository.DriverAssignmentEnd{EffectiveTo: effectiveTo}, scope)
	if err != nil {
		h.writeError(w, err)
		return
	}
	middleware.JSON(w, http.StatusOK, newDriverAssignmentResponse(item))
}

func (h *DriverAssignmentHandler) requestContext(w http.ResponseWriter, r *http.Request) (uuid.UUID, uuid.UUID, *repository.AccountScope, bool) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		middleware.JSONError(w, http.StatusUnauthorized, "common.unauthorized", "Authentication required")
		return uuid.Nil, uuid.Nil, nil, false
	}
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return uuid.Nil, uuid.Nil, nil, false
	}
	actorID, err := uuid.Parse(claims.UserID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid account ID")
		return uuid.Nil, uuid.Nil, nil, false
	}
	scope, ok := resolveHandlerAccountScope(w, r, h.repos, tenantID, claims.UserID)
	return tenantID, actorID, scope, ok
}

func optionalUUIDQuery(w http.ResponseWriter, r *http.Request, key string) (*uuid.UUID, bool) {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return nil, true
	}
	parsed, err := uuid.Parse(raw)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid "+key)
		return nil, false
	}
	return &parsed, true
}

func parseAssignmentWindow(w http.ResponseWriter, rawFrom, rawTo string) (*time.Time, *time.Time, bool) {
	if rawFrom == "" && rawTo == "" {
		return nil, nil, true
	}
	if rawFrom == "" || rawTo == "" {
		middleware.JSONError(w, http.StatusBadRequest, "assignment.invalid_time", "Both from and to are required")
		return nil, nil, false
	}
	from, fromErr := parseRequiredRFC3339(rawFrom)
	to, toErr := parseRequiredRFC3339(rawTo)
	if fromErr != nil || toErr != nil || !to.After(from) {
		middleware.JSONError(w, http.StatusBadRequest, "assignment.invalid_time", "Invalid assignment time window")
		return nil, nil, false
	}
	return &from, &to, true
}

func parseRequiredRFC3339(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, errors.New("time is required")
	}
	return time.Parse(time.RFC3339, raw)
}

func parseOptionalRFC3339(raw *string) (*time.Time, error) {
	if raw == nil {
		return nil, nil
	}
	value, err := parseRequiredRFC3339(*raw)
	if err != nil {
		return nil, err
	}
	return &value, nil
}

func newDriverAssignmentResponse(item *repository.DriverAssignment) driverAssignmentResponse {
	return driverAssignmentResponse{
		ID: item.ID, TenantID: item.TenantID, DriverID: item.DriverID, PersonID: item.PersonID,
		DriverName: item.DriverName, EmployeeNo: item.EmployeeNo, DriverOrgID: item.DriverOrgID, DriverOrgName: item.DriverOrgName,
		AssetID: item.AssetID, AssetCode: item.AssetCode, AssetName: item.AssetName, AssetOrgID: item.AssetOrgID, AssetOrgName: item.AssetOrgName,
		AssignmentType: item.AssignmentType, Status: item.Status, EffectiveFrom: item.EffectiveFrom,
		EffectiveTo: item.EffectiveTo, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
}

func (h *DriverAssignmentHandler) writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		middleware.JSONError(w, http.StatusNotFound, "assignment.not_found", "Assignment not found")
	case errors.Is(err, repository.ErrAssignmentOutOfScope):
		middleware.JSONError(w, http.StatusForbidden, "scope.out_of_scope", "Assignment resource is outside the active scope")
	case errors.Is(err, repository.ErrInvalidAssignmentType):
		middleware.JSONError(w, http.StatusBadRequest, "assignment.invalid_type", "Invalid assignment type")
	case errors.Is(err, repository.ErrInvalidAssignmentTime):
		middleware.JSONError(w, http.StatusBadRequest, "assignment.invalid_time", "Invalid assignment time")
	case errors.Is(err, repository.ErrAssignmentDriverInactive):
		middleware.JSONError(w, http.StatusConflict, "assignment.driver_inactive", "Driver is not active")
	case errors.Is(err, repository.ErrAssignmentAssetInactive):
		middleware.JSONError(w, http.StatusConflict, "assignment.asset_inactive", "Asset is not active")
	case errors.Is(err, repository.ErrAssignmentDriverTimeConflict):
		middleware.JSONError(w, http.StatusConflict, "assignment.driver_time_conflict", "Driver assignment time conflicts")
	case errors.Is(err, repository.ErrAssignmentAssetTimeConflict):
		middleware.JSONError(w, http.StatusConflict, "assignment.asset_time_conflict", "Asset assignment time conflicts")
	case errors.Is(err, repository.ErrAssignmentAlreadyEnded):
		middleware.JSONError(w, http.StatusConflict, "assignment.already_ended", "Assignment is already ended")
	case errors.Is(err, repository.ErrInvalidArgument):
		middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid assignment filter")
	default:
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Assignment operation failed")
	}
}
