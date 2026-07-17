package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	apimiddleware "github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

func TestUnknownDeviceResponseIncludesGovernanceFields(t *testing.T) {
	tenantID := uuid.New()
	unknownID := uuid.New()
	observationID := uuid.New()
	seenAt := time.Now().UTC()

	resp := newUnknownDeviceResponse(&repository.UnknownDevice{
		ID:                  unknownID,
		TenantHint:          &tenantID,
		TenantHintSlug:      "demo",
		Protocol:            "jtt808",
		IdentityType:        "terminal_id",
		RawValue:            " 013812345678 ",
		NormalizedValue:     "013812345678",
		FirstSeenAt:         seenAt.Add(-time.Minute),
		LastSeenAt:          seenAt,
		SeenCount:           2,
		Status:              "new",
		LatestObservationID: &observationID,
		LatestObservationAt: &seenAt,
		LatestGatewayID:     "gw-shanghai-01",
		LatestRemoteAddr:    "127.0.0.1",
	})

	body, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal unknown device response: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("unmarshal unknown device response: %v", err)
	}
	if payload["id"] != unknownID.String() {
		t.Fatalf("expected id %s, got %#v", unknownID, payload["id"])
	}
	if payload["tenant_hint"] != tenantID.String() {
		t.Fatalf("expected tenant_hint %s, got %#v", tenantID, payload["tenant_hint"])
	}
	if payload["protocol"] != "jtt808" || payload["identity_type"] != "terminal_id" {
		t.Fatalf("unexpected identity fields: %#v", payload)
	}
	if payload["seen_count"] != float64(2) || payload["status"] != "new" {
		t.Fatalf("unexpected governance fields: %#v", payload)
	}
	if _, ok := payload["latest_observation_id"]; !ok {
		t.Fatal("expected latest_observation_id field")
	}
}

func TestUnknownDeviceHandlerListReturnsEmptyWithoutUnknownDeviceScope(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	repo := &fakeUnknownDeviceRepository{
		devices: []*repository.UnknownDevice{
			{
				ID:              uuid.New(),
				TenantHint:      &tenantID,
				Protocol:        "jtt808",
				IdentityType:    "terminal_id",
				RawValue:        "013812345678",
				NormalizedValue: "013812345678",
				Status:          "new",
				FirstSeenAt:     time.Now().UTC(),
				LastSeenAt:      time.Now().UTC(),
			},
		},
	}
	scope := &repository.AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{uuid.New()}}

	rec := serveUnknownDeviceRequest(t, repo, scope, tenantID, accountID, http.MethodGet, "/api/unknown-devices", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected list 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	data := body["data"].(map[string]any)
	if got := data["items"].([]any); len(got) != 0 {
		t.Fatalf("expected empty unknown-device list, got %#v", got)
	}
	if repo.listCalled {
		t.Fatalf("expected repository List not to be called without unknown-device scope")
	}
}

func TestUnknownDeviceHandlerMutationsForbiddenWithoutTenantScope(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	unknownID := uuid.New()
	repo := &fakeUnknownDeviceRepository{
		devices: []*repository.UnknownDevice{
			{
				ID:              unknownID,
				TenantHint:      &tenantID,
				Protocol:        "jtt808",
				IdentityType:    "terminal_id",
				RawValue:        "013812345678",
				NormalizedValue: "013812345678",
				Status:          "new",
				FirstSeenAt:     time.Now().UTC(),
				LastSeenAt:      time.Now().UTC(),
			},
		},
	}
	scope := &repository.AccountScope{TenantID: tenantID, OrganizationIDs: []uuid.UUID{uuid.New()}}

	ignoreRec := serveUnknownDeviceRequest(t, repo, scope, tenantID, accountID, http.MethodPost, "/api/unknown-devices/"+unknownID.String()+"/ignore", nil)
	if ignoreRec.Code != http.StatusForbidden {
		t.Fatalf("expected ignore 403, got %d: %s", ignoreRec.Code, ignoreRec.Body.String())
	}

	blockRec := serveUnknownDeviceRequest(t, repo, scope, tenantID, accountID, http.MethodPost, "/api/unknown-devices/"+unknownID.String()+"/block", nil)
	if blockRec.Code != http.StatusForbidden {
		t.Fatalf("expected block 403, got %d: %s", blockRec.Code, blockRec.Body.String())
	}

	claimRec := serveUnknownDeviceRequest(t, repo, scope, tenantID, accountID, http.MethodPost, "/api/unknown-devices/"+unknownID.String()+"/claim", []byte(`{
		"device_id":"`+uuid.NewString()+`",
		"identity_id":"`+uuid.NewString()+`"
	}`))
	if claimRec.Code != http.StatusForbidden {
		t.Fatalf("expected claim 403, got %d: %s", claimRec.Code, claimRec.Body.String())
	}

	claimNewRec := serveUnknownDeviceRequest(t, repo, scope, tenantID, accountID, http.MethodPost, "/api/unknown-devices/"+unknownID.String()+"/claim-new-device", []byte(`{
		"device":{"name":"Claimed MDVR"},
		"identity":{"status":"verified"}
	}`))
	if claimNewRec.Code != http.StatusForbidden {
		t.Fatalf("expected claim-new-device 403, got %d: %s", claimNewRec.Code, claimNewRec.Body.String())
	}

	claimExistingRec := serveUnknownDeviceRequest(t, repo, scope, tenantID, accountID, http.MethodPost, "/api/unknown-devices/"+unknownID.String()+"/claim-existing-device", []byte(`{
		"device_id":"`+uuid.NewString()+`",
		"identity":{"status":"verified"}
	}`))
	if claimExistingRec.Code != http.StatusForbidden {
		t.Fatalf("expected claim-existing-device 403, got %d: %s", claimExistingRec.Code, claimExistingRec.Body.String())
	}
}

func TestUnknownDeviceHandlerListRejectsInvalidSort(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	repo := &fakeUnknownDeviceRepository{}

	rec := serveUnknownDeviceRequest(t, repo, &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}, tenantID, accountID, http.MethodGet, "/api/unknown-devices?sort=raw_sql:desc", nil)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	errBody := body["error"].(map[string]any)
	if errBody["code"] != "list.invalid_sort" {
		t.Fatalf("expected list.invalid_sort, got %#v", errBody)
	}
	if repo.listCalled {
		t.Fatalf("expected repository not to be called")
	}
}

func TestUnknownDeviceHandlerGuidedClaimsRequireTenantScope(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	unknownID := uuid.New()
	existingDeviceID := uuid.New()
	repo := &fakeUnknownDeviceRepository{
		devices: []*repository.UnknownDevice{
			{
				ID:              unknownID,
				TenantHint:      &tenantID,
				Protocol:        "jtt808",
				IdentityType:    "terminal_id",
				RawValue:        "013812345678",
				NormalizedValue: "013812345678",
				Status:          "new",
				FirstSeenAt:     time.Now().UTC(),
				LastSeenAt:      time.Now().UTC(),
			},
		},
	}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}

	claimNewRec := serveUnknownDeviceRequest(t, repo, scope, tenantID, accountID, http.MethodPost, "/api/unknown-devices/"+unknownID.String()+"/claim-new-device", []byte(`{
		"device":{"name":"Claimed MDVR"},
		"identity":{"status":"verified"}
	}`))
	if claimNewRec.Code != http.StatusOK {
		t.Fatalf("expected claim-new-device 200, got %d: %s", claimNewRec.Code, claimNewRec.Body.String())
	}
	if repo.claimNewInput.DeviceName != "Claimed MDVR" || repo.claimNewInput.TenantID != tenantID || repo.claimNewInput.ActorID != accountID {
		t.Fatalf("unexpected claim-new input: %+v", repo.claimNewInput)
	}

	claimExistingRec := serveUnknownDeviceRequest(t, repo, scope, tenantID, accountID, http.MethodPost, "/api/unknown-devices/"+unknownID.String()+"/claim-existing-device", []byte(`{
		"device_id":"`+existingDeviceID.String()+`",
		"identity":{"status":"verified"}
	}`))
	if claimExistingRec.Code != http.StatusOK {
		t.Fatalf("expected claim-existing-device 200, got %d: %s", claimExistingRec.Code, claimExistingRec.Body.String())
	}
	if repo.claimExistingInput.DeviceID != existingDeviceID || repo.claimExistingInput.TenantID != tenantID || repo.claimExistingInput.ActorID != accountID {
		t.Fatalf("unexpected claim-existing input: %+v", repo.claimExistingInput)
	}
}

func TestUnknownDeviceHandlerClaimNewDevicePassesAssetBindingRole(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	unknownID := uuid.New()
	assetID := uuid.New()
	repo := &fakeUnknownDeviceRepository{
		devices: []*repository.UnknownDevice{
			{
				ID:              unknownID,
				TenantHint:      &tenantID,
				Protocol:        "jtt808",
				IdentityType:    "terminal_id",
				RawValue:        "013812345678",
				NormalizedValue: "013812345678",
				Status:          "new",
				FirstSeenAt:     time.Now().UTC(),
				LastSeenAt:      time.Now().UTC(),
			},
		},
	}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}
	body := []byte(`{"device":{"name":"Claimed Auxiliary","model_code":"demo-jtt808-tracker","protocol_hint":"jtt808"},"identity":{"status":"verified"},"asset_binding":{"asset_id":"` + assetID.String() + `","binding_role":"auxiliary_tracker"}}`)

	rec := serveUnknownDeviceRequest(t, repo, scope, tenantID, accountID, http.MethodPost, "/api/unknown-devices/"+unknownID.String()+"/claim-new-device", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if repo.claimNewInput.AssetID == nil || *repo.claimNewInput.AssetID != assetID {
		t.Fatalf("expected asset id %s, got %#v", assetID, repo.claimNewInput.AssetID)
	}
	if repo.claimNewInput.BindingRole != "auxiliary_tracker" {
		t.Fatalf("expected auxiliary_tracker binding role, got %q", repo.claimNewInput.BindingRole)
	}
}

func TestUnknownDeviceHandlerIgnoreWritesAudit(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	unknownID := uuid.New()
	repo := &fakeUnknownDeviceRepository{
		devices: []*repository.UnknownDevice{
			{
				ID:              unknownID,
				TenantHint:      &tenantID,
				Protocol:        "jtt808",
				IdentityType:    "terminal_id",
				RawValue:        "013812345678",
				NormalizedValue: "013812345678",
				Status:          "new",
				FirstSeenAt:     time.Now().UTC(),
				LastSeenAt:      time.Now().UTC(),
			},
		},
	}
	audits := &fakeAuditRepository{}
	scope := &repository.AccountScope{TenantID: tenantID, HasTenantScope: true}
	rec := serveUnknownDeviceRequestWithRepos(t, &repository.Repositories{
		Unknowns: repo,
		Audits:   audits,
		Orgs:     &fakeOrganizationScopeRepository{scope: scope},
	}, tenantID, accountID, http.MethodPost, "/api/unknown-devices/"+unknownID.String()+"/ignore", nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if len(audits.writes) != 1 || audits.writes[0].action != "unknown_device.ignored" || audits.writes[0].resourceType != "unknown_device" {
		t.Fatalf("expected unknown_device.ignored audit, got %#v", audits.writes)
	}
	if audits.writes[0].after["status"] != "ignored" {
		t.Fatalf("expected ignored status in audit after data, got %#v", audits.writes[0].after)
	}
}

func serveUnknownDeviceRequest(t *testing.T, unknowns repository.UnknownDeviceRepository, scope *repository.AccountScope, tenantID uuid.UUID, accountID uuid.UUID, method string, path string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	return serveUnknownDeviceRequestWithRepos(t, &repository.Repositories{Unknowns: unknowns, Orgs: &fakeOrganizationScopeRepository{scope: scope}}, tenantID, accountID, method, path, body)
}

func serveUnknownDeviceRequestWithRepos(t *testing.T, repos *repository.Repositories, tenantID uuid.UUID, accountID uuid.UUID, method string, path string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	jwtSvc := auth.NewJWTService("test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "unknown-device-user", tenantID.String(), []string{"admin"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	h := NewUnknownDeviceHandler(repos, nil)
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", "unknown-device-test-request-id")
	rec := httptest.NewRecorder()

	router := chi.NewRouter()
	router.Get("/api/unknown-devices", h.List)
	router.Post("/api/unknown-devices/{id}/ignore", h.Ignore)
	router.Post("/api/unknown-devices/{id}/block", h.Block)
	router.Post("/api/unknown-devices/{id}/claim", h.Claim)
	router.Post("/api/unknown-devices/{id}/claim-new-device", h.ClaimNewDevice)
	router.Post("/api/unknown-devices/{id}/claim-existing-device", h.ClaimExistingDevice)
	handler := apimiddleware.RequestID(auth.AuthMiddleware(jwtSvc)(router))
	handler.ServeHTTP(rec, req)
	return rec
}

type fakeUnknownDeviceRepository struct {
	devices    []*repository.UnknownDevice
	listCalled bool
	ignoredID  uuid.UUID
	blockedID  uuid.UUID
	claimedID  uuid.UUID

	claimNewInput      repository.UnknownDeviceClaimNewDevice
	claimExistingInput repository.UnknownDeviceClaimExistingDevice
}

func (r *fakeUnknownDeviceRepository) UpsertSeen(ctx context.Context, seen repository.UnknownDeviceSeen) (*repository.UnknownDevice, error) {
	return nil, nil
}

func (r *fakeUnknownDeviceRepository) List(ctx context.Context, tenantHint *uuid.UUID, status *string) ([]*repository.UnknownDevice, error) {
	r.listCalled = true
	return r.devices, nil
}

func (r *fakeUnknownDeviceRepository) ListUnknownDevicesWorkspace(ctx context.Context, tenantID uuid.UUID, filter repository.UnknownDeviceListFilter) (*repository.PagedResult[*repository.UnknownDevice], error) {
	r.listCalled = true
	return &repository.PagedResult[*repository.UnknownDevice]{
		Items:      r.devices,
		Pagination: repository.NewPagination(filter.Page.Normalize(), len(r.devices)),
	}, nil
}

func (r *fakeUnknownDeviceRepository) GetByID(ctx context.Context, id uuid.UUID) (*repository.UnknownDevice, error) {
	for _, device := range r.devices {
		if device.ID == id {
			return device, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (r *fakeUnknownDeviceRepository) GetDetail(ctx context.Context, id uuid.UUID, observationLimit int) (*repository.UnknownDeviceDetail, error) {
	device, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &repository.UnknownDeviceDetail{UnknownDevice: device}, nil
}

func (r *fakeUnknownDeviceRepository) Ignore(ctx context.Context, id uuid.UUID) error {
	r.ignoredID = id
	return nil
}

func (r *fakeUnknownDeviceRepository) Block(ctx context.Context, id uuid.UUID) error {
	r.blockedID = id
	return nil
}

func (r *fakeUnknownDeviceRepository) Claim(ctx context.Context, id uuid.UUID, deviceID uuid.UUID, identityID uuid.UUID, actorID uuid.UUID) error {
	r.claimedID = id
	return nil
}

func (r *fakeUnknownDeviceRepository) ClaimNewDevice(ctx context.Context, input repository.UnknownDeviceClaimNewDevice) (*repository.UnknownDeviceClaimResult, error) {
	r.claimNewInput = input
	for _, device := range r.devices {
		if device.ID == input.UnknownDeviceID {
			device.Status = "claimed"
			deviceID := uuid.New()
			identityID := uuid.New()
			device.ClaimedDeviceID = &deviceID
			device.ClaimedIdentityID = &identityID
			return &repository.UnknownDeviceClaimResult{UnknownDevice: device, DeviceID: deviceID, IdentityID: identityID}, nil
		}
	}
	return nil, repository.ErrNotFound
}

func (r *fakeUnknownDeviceRepository) ClaimExistingDevice(ctx context.Context, input repository.UnknownDeviceClaimExistingDevice) (*repository.UnknownDeviceClaimResult, error) {
	r.claimExistingInput = input
	for _, device := range r.devices {
		if device.ID == input.UnknownDeviceID {
			device.Status = "claimed"
			identityID := uuid.New()
			device.ClaimedDeviceID = &input.DeviceID
			device.ClaimedIdentityID = &identityID
			return &repository.UnknownDeviceClaimResult{UnknownDevice: device, DeviceID: input.DeviceID, IdentityID: identityID}, nil
		}
	}
	return nil, repository.ErrNotFound
}
