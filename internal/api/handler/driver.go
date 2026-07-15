package handler

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type DriverHandler struct{ repos *repository.Repositories }

func NewDriverHandler(repos *repository.Repositories) *DriverHandler {
	return &DriverHandler{repos: repos}
}

var driverSorts = []string{
	"name:asc", "name:desc",
	"employee_no:asc", "employee_no:desc",
	"license_expiry:asc", "license_expiry:desc",
	"created_at:asc", "created_at:desc",
	"updated_at:asc", "updated_at:desc",
}

var driverStatuses = []string{"active", "suspended", "inactive"}
var driverLicenseStatuses = []string{"valid", "expiring", "expired", "missing"}

type driverCreateRequest struct {
	OrgID         *uuid.UUID `json:"org_id"`
	Name          string     `json:"name"`
	Phone         string     `json:"phone"`
	Email         string     `json:"email"`
	EmployeeNo    string     `json:"employee_no"`
	LicenseNo     string     `json:"license_no"`
	LicenseClass  string     `json:"license_class"`
	LicenseExpiry *string    `json:"license_expiry"`
}

type driverUpdateRequest struct {
	OrgID         *uuid.UUID `json:"org_id"`
	Name          string     `json:"name"`
	Phone         string     `json:"phone"`
	Email         string     `json:"email"`
	LicenseNo     string     `json:"license_no"`
	LicenseClass  string     `json:"license_class"`
	LicenseExpiry *string    `json:"license_expiry"`
}

type driverResponse struct {
	ID                    uuid.UUID                            `json:"id"`
	PersonID              uuid.UUID                            `json:"person_id"`
	TenantID              uuid.UUID                            `json:"tenant_id"`
	OrgID                 *uuid.UUID                           `json:"org_id"`
	OrgName               string                               `json:"org_name"`
	Name                  string                               `json:"name"`
	Phone                 string                               `json:"phone"`
	Email                 string                               `json:"email"`
	EmployeeNo            string                               `json:"employee_no"`
	PersonStatus          string                               `json:"person_status"`
	DriverStatus          string                               `json:"driver_status"`
	LicenseNo             string                               `json:"license_no"`
	LicenseClass          string                               `json:"license_class"`
	LicenseExpiry         *string                              `json:"license_expiry"`
	LicenseStatus         string                               `json:"license_status"`
	ActiveAssignmentCount int                                  `json:"active_assignment_count"`
	CurrentAssets         []repository.DriverAssignmentSummary `json:"current_assets,omitempty"`
	CreatedAt             time.Time                            `json:"created_at"`
	UpdatedAt             time.Time                            `json:"updated_at"`
}

func (h *DriverHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, _, scope, ok := h.requestContext(w, r)
	if !ok {
		return
	}
	query, ok := parseListQuery(w, r, listQueryOptions{DefaultSort: "name:asc", AllowedSorts: driverSorts})
	if !ok {
		return
	}
	if query.Status != "" && !stringInSlice(query.Status, driverStatuses) {
		middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid driver status")
		return
	}
	licenseStatus := r.URL.Query().Get("license_status")
	if licenseStatus != "" && !stringInSlice(licenseStatus, driverLicenseStatuses) {
		middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid license status")
		return
	}
	var driverID *uuid.UUID
	if raw := r.URL.Query().Get("driver_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			middleware.JSONError(w, http.StatusBadRequest, "list.invalid_filter", "Invalid driver ID")
			return
		}
		driverID = &parsed
	}
	result, err := h.repos.Drivers.ListManagement(r.Context(), tenantID, repository.DriverListFilter{
		Page: query.Page, DriverID: driverID, Keyword: query.Keyword, OrganizationID: query.OrganizationID,
		Status: query.Status, LicenseStatus: licenseStatus, Sort: query.Sort,
	}, scope)
	if err != nil {
		h.writeError(w, err)
		return
	}
	items := make([]driverResponse, 0, len(result.Items))
	for _, driver := range result.Items {
		items = append(items, newDriverResponse(driver))
	}
	middleware.JSON(w, http.StatusOK, newListResponse(items, result.Pagination))
}

func (h *DriverHandler) Create(w http.ResponseWriter, r *http.Request) {
	tenantID, actorID, scope, ok := h.requestContext(w, r)
	if !ok {
		return
	}
	var req driverCreateRequest
	if !decodeStrictJSON(w, r, &req) || !validateDriverRequest(w, req.Name, req.Email) {
		return
	}
	expiry, ok := parseDriverLicenseExpiry(w, req.LicenseExpiry)
	if !ok {
		return
	}
	driver, err := h.repos.Drivers.Create(r.Context(), tenantID, actorID, repository.DriverCreate{
		OrgID: req.OrgID, Name: req.Name, Phone: req.Phone, Email: req.Email,
		EmployeeNo: req.EmployeeNo, LicenseNo: req.LicenseNo, LicenseClass: req.LicenseClass, LicenseExpiry: expiry,
	}, scope)
	if err != nil {
		h.writeError(w, err)
		return
	}
	middleware.JSON(w, http.StatusCreated, newDriverResponse(driver))
}

func (h *DriverHandler) Get(w http.ResponseWriter, r *http.Request) {
	tenantID, _, scope, ok := h.requestContext(w, r)
	if !ok {
		return
	}
	id, ok := resourceID(w, r, "driver")
	if !ok {
		return
	}
	driver, err := h.repos.Drivers.GetDetail(r.Context(), tenantID, id, scope)
	if err != nil {
		h.writeError(w, err)
		return
	}
	middleware.JSON(w, http.StatusOK, newDriverResponse(driver))
}

func (h *DriverHandler) Update(w http.ResponseWriter, r *http.Request) {
	tenantID, actorID, scope, ok := h.requestContext(w, r)
	if !ok {
		return
	}
	id, ok := resourceID(w, r, "driver")
	if !ok {
		return
	}
	var req driverUpdateRequest
	if !decodeStrictJSON(w, r, &req) || !validateDriverRequest(w, req.Name, req.Email) {
		return
	}
	expiry, ok := parseDriverLicenseExpiry(w, req.LicenseExpiry)
	if !ok {
		return
	}
	driver, err := h.repos.Drivers.Update(r.Context(), tenantID, actorID, id, repository.DriverUpdate{
		OrgID: req.OrgID, Name: req.Name, Phone: req.Phone, Email: req.Email,
		LicenseNo: req.LicenseNo, LicenseClass: req.LicenseClass, LicenseExpiry: expiry,
	}, scope)
	if err != nil {
		h.writeError(w, err)
		return
	}
	middleware.JSON(w, http.StatusOK, newDriverResponse(driver))
}

func (h *DriverHandler) Disable(w http.ResponseWriter, r *http.Request) {
	h.lifecycle(w, r, h.repos.Drivers.Disable)
}

func (h *DriverHandler) Enable(w http.ResponseWriter, r *http.Request) {
	h.lifecycle(w, r, h.repos.Drivers.Enable)
}

func (h *DriverHandler) Suspend(w http.ResponseWriter, r *http.Request) {
	h.lifecycle(w, r, h.repos.Drivers.Suspend)
}

func (h *DriverHandler) lifecycle(w http.ResponseWriter, r *http.Request, operation func(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, *repository.AccountScope) error) {
	tenantID, actorID, scope, ok := h.requestContext(w, r)
	if !ok {
		return
	}
	id, ok := resourceID(w, r, "driver")
	if !ok {
		return
	}
	if err := operation(r.Context(), tenantID, actorID, id, scope); err != nil {
		h.writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *DriverHandler) requestContext(w http.ResponseWriter, r *http.Request) (uuid.UUID, uuid.UUID, *repository.AccountScope, bool) {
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

func validateDriverRequest(w http.ResponseWriter, name, email string) bool {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 128 {
		middleware.JSONError(w, http.StatusBadRequest, "driver.invalid_name", "Driver name must be between 1 and 128 characters")
		return false
	}
	if !validOptionalEmail(email) {
		middleware.JSONError(w, http.StatusBadRequest, "driver.invalid_email", "Invalid email address")
		return false
	}
	return true
}

func parseDriverLicenseExpiry(w http.ResponseWriter, raw *string) (*time.Time, bool) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, true
	}
	value, err := time.Parse("2006-01-02", strings.TrimSpace(*raw))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "driver.invalid_license_expiry", "License expiry must use YYYY-MM-DD")
		return nil, false
	}
	return &value, true
}

func newDriverResponse(driver *repository.Driver) driverResponse {
	var expiry *string
	if driver.LicenseExpiry != nil {
		value := driver.LicenseExpiry.Format("2006-01-02")
		expiry = &value
	}
	currentAssets := driver.CurrentAssets
	if currentAssets == nil {
		currentAssets = []repository.DriverAssignmentSummary{}
	}
	return driverResponse{
		ID: driver.ID, PersonID: driver.PersonID, TenantID: driver.TenantID,
		OrgID: driver.OrgID, OrgName: driver.OrgName, Name: driver.Name, Phone: driver.Phone,
		Email: driver.Email, EmployeeNo: driver.EmployeeNo, PersonStatus: driver.PersonStatus,
		DriverStatus: driver.DriverStatus, LicenseNo: driver.LicenseNo, LicenseClass: driver.LicenseClass,
		LicenseExpiry: expiry, LicenseStatus: driver.LicenseStatus,
		ActiveAssignmentCount: driver.ActiveAssignmentCount, CurrentAssets: currentAssets,
		CreatedAt: driver.CreatedAt, UpdatedAt: driver.UpdatedAt,
	}
}

func (h *DriverHandler) writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		middleware.JSONError(w, http.StatusNotFound, "driver.not_found", "Driver not found")
	case errors.Is(err, repository.ErrDriverOutOfScope):
		middleware.JSONError(w, http.StatusForbidden, "scope.out_of_scope", "Organization is outside the active scope")
	case errors.Is(err, repository.ErrDriverEmployeeNoConflict):
		middleware.JSONError(w, http.StatusConflict, "driver.employee_no_conflict", "Employee number already exists")
	case errors.Is(err, repository.ErrDriverLicenseNoConflict):
		middleware.JSONError(w, http.StatusConflict, "driver.license_no_conflict", "License number already exists")
	case errors.Is(err, repository.ErrDriverOrganizationInactive):
		middleware.JSONError(w, http.StatusConflict, "driver.organization_inactive", "Organization is not active")
	case errors.Is(err, repository.ErrInvalidDriverStatus):
		middleware.JSONError(w, http.StatusBadRequest, "driver.invalid_status", "Invalid driver status transition")
	case errors.Is(err, repository.ErrInvalidArgument):
		middleware.JSONError(w, http.StatusBadRequest, "driver.invalid_name", "Invalid driver data")
	default:
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Driver operation failed")
	}
}
