package router

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
	"github.com/openfms-hub/open-fms/internal/service/ws"
)

func TestOrganizationRoutesRequireMatchingPermission(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	jwtSvc := auth.NewJWTService("router-test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "router-user", tenantID.String(), []string{"user"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	tests := []struct {
		name        string
		method      string
		path        string
		body        string
		permissions []string
	}{
		{name: "read requires organization read", method: http.MethodGet, path: "/api/organizations", permissions: []string{"organization:write"}},
		{name: "create requires organization write", method: http.MethodPost, path: "/api/organizations", body: `{}`, permissions: []string{"organization:read"}},
		{name: "account list requires account read", method: http.MethodGet, path: "/api/accounts", permissions: []string{"account:write"}},
		{name: "role list requires role read", method: http.MethodGet, path: "/api/roles", permissions: []string{"role:write"}},
		{name: "driver list requires person read", method: http.MethodGet, path: "/api/drivers", permissions: []string{"person:write"}},
		{name: "driver create requires person write", method: http.MethodPost, path: "/api/drivers", body: `{}`, permissions: []string{"person:read"}},
		{name: "assignment list requires vehicle read", method: http.MethodGet, path: "/api/driver-asset-assignments", permissions: []string{"person:read"}},
		{name: "assignment list requires person read", method: http.MethodGet, path: "/api/driver-asset-assignments", permissions: []string{"vehicle:read"}},
		{name: "assignment create requires vehicle write", method: http.MethodPost, path: "/api/driver-asset-assignments", body: `{}`, permissions: []string{"person:write"}},
		{name: "assignment create requires person write", method: http.MethodPost, path: "/api/driver-asset-assignments", body: `{}`, permissions: []string{"vehicle:write"}},
		{name: "audit list requires audit read", method: http.MethodGet, path: "/api/audit-logs", permissions: []string{"account:read"}},
		{name: "binding replacement requires role write too", method: http.MethodPut, path: "/api/accounts/11111111-1111-1111-1111-111111111111/role-bindings", body: `{"bindings":[]}`, permissions: []string{"account:write"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := &routerAuthRepository{permissions: tt.permissions, user: &auth.User{ID: accountID.String(), Username: "router-user", TenantUUID: tenantID.String(), Status: "active", AuthVersion: 1}}
			authSvc := auth.NewAuthService(jwtSvc, userRepo, userRepo)
			h := New(&Deps{Repos: &repository.Repositories{}, AuthSvc: authSvc, JWTSvc: jwtSvc})
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()

			h.ServeHTTP(rec, req)

			if rec.Code != http.StatusForbidden {
				t.Fatalf("expected 403, got %d: %s", rec.Code, rec.Body.String())
			}
			var body map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("unmarshal response: %v", err)
			}
			if body["error"].(map[string]any)["code"] != "auth.permission_denied" {
				t.Fatalf("unexpected error: %#v", body)
			}
		})
	}
}

func TestOrganizationScopeRequiresAuthenticationButNotOrganizationRead(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	orgID := uuid.New()
	jwtSvc := auth.NewJWTService("router-test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "scope-user", tenantID.String(), []string{"user"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	userRepo := &routerAuthRepository{
		permissions: []string{"vehicle:read"},
		user:        &auth.User{ID: accountID.String(), Username: "scope-user", TenantUUID: tenantID.String(), Status: "active", AuthVersion: 1},
	}
	authSvc := auth.NewAuthService(jwtSvc, userRepo, userRepo)
	h := New(&Deps{
		Repos: &repository.Repositories{Orgs: &routerOrganizationScopeRepository{scope: &repository.AccountScope{
			TenantID:            tenantID,
			RootOrganizationIDs: []uuid.UUID{orgID},
			OrganizationIDs:     []uuid.UUID{orgID},
			Organizations: []*repository.Organization{{
				ID:       orgID,
				TenantID: tenantID,
				Name:     "Scoped Fleet",
				Code:     "SCOPED",
				Type:     "fleet",
				Status:   "active",
				Path:     "/root/scoped",
			}},
		}}},
		AuthSvc: authSvc,
		JWTSvc:  jwtSvc,
	})
	req := httptest.NewRequest(http.MethodGet, "/api/organization-scope", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	data := body["data"].(map[string]any)
	if data["has_tenant_scope"].(bool) {
		t.Fatalf("expected organization scope, got %#v", data)
	}
	if len(data["organizations"].([]any)) != 1 {
		t.Fatalf("expected one scoped organization, got %#v", data)
	}
}

func TestDashboardOverviewRequiresAuthenticationButNoDashboardPermission(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	jwtSvc := auth.NewJWTService("router-test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "dashboard-user", tenantID.String(), []string{"user"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	userRepo := &routerAuthRepository{
		permissions: []string{"vehicle:read"},
		user:        &auth.User{ID: accountID.String(), Username: "dashboard-user", TenantUUID: tenantID.String(), Status: "active", AuthVersion: 1},
	}
	authSvc := auth.NewAuthService(jwtSvc, userRepo, userRepo)
	dashboardRepo := &routerDashboardRepository{overview: &repository.DashboardOverview{
		Assets: repository.DashboardAssetSummary{Total: 3, Online: 2, Offline: 1, Alerting: 1},
	}}
	h := New(&Deps{
		Repos: &repository.Repositories{
			Orgs: &routerOrganizationScopeRepository{scope: &repository.AccountScope{
				TenantID:       tenantID,
				HasTenantScope: true,
			}},
			Dashboard: dashboardRepo,
		},
		AuthSvc: authSvc,
		JWTSvc:  jwtSvc,
	})
	req := httptest.NewRequest(http.MethodGet, "/api/dashboard/overview?recent_limit=3", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if !dashboardRepo.called {
		t.Fatalf("expected dashboard repository to be called")
	}
	if dashboardRepo.filter.AccountID != accountID || dashboardRepo.filter.RecentLimit != 3 {
		t.Fatalf("unexpected dashboard filter: %+v", dashboardRepo.filter)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	data := body["data"].(map[string]any)
	if _, ok := data["scope_summary"].(map[string]any); !ok {
		t.Fatalf("expected scope_summary in dashboard response: %#v", data)
	}
	sections := data["sections"].(map[string]any)
	assets := sections["assets"].(map[string]any)
	if !assets["visible"].(bool) || assets["total"].(float64) != 3 {
		t.Fatalf("unexpected asset section: %#v", assets)
	}
	metrics := data["metrics"].([]any)
	if len(metrics) == 0 {
		t.Fatalf("expected dashboard metrics, got %#v", data)
	}
	firstMetric := metrics[0].(map[string]any)
	if firstMetric["key"] != "assets_total" {
		t.Fatalf("unexpected first metric: %#v", firstMetric)
	}
	link := firstMetric["link"].(map[string]any)
	if link["resource"] != "vehicles" || link["href"] != "/vehicles" {
		t.Fatalf("unexpected metric link: %#v", link)
	}
	quickActions := data["quick_actions"].([]any)
	if len(quickActions) == 0 {
		t.Fatalf("expected quick actions, got %#v", data)
	}
	devices := sections["devices"].(map[string]any)
	if devices["visible"].(bool) {
		t.Fatalf("expected device section hidden without device:read, got %#v", devices)
	}
}

func TestDashboardOverviewRejectsNoBusinessScope(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	jwtSvc := auth.NewJWTService("router-test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "dashboard-user", tenantID.String(), []string{"user"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	userRepo := &routerAuthRepository{
		permissions: []string{"vehicle:read"},
		user:        &auth.User{ID: accountID.String(), Username: "dashboard-user", TenantUUID: tenantID.String(), Status: "active", AuthVersion: 1},
	}
	authSvc := auth.NewAuthService(jwtSvc, userRepo, userRepo)
	dashboardRepo := &routerDashboardRepository{}
	h := New(&Deps{
		Repos: &repository.Repositories{
			Orgs:      &routerOrganizationScopeRepository{scope: &repository.AccountScope{TenantID: tenantID}},
			Dashboard: dashboardRepo,
		},
		AuthSvc: authSvc,
		JWTSvc:  jwtSvc,
	})
	req := httptest.NewRequest(http.MethodGet, "/api/dashboard/overview", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", rec.Code, rec.Body.String())
	}
	if dashboardRepo.called {
		t.Fatalf("expected dashboard repository not to be called without business scope")
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if body["error"].(map[string]any)["code"] != "scope.required" {
		t.Fatalf("unexpected error: %#v", body)
	}
}

func TestDashboardOverviewRejectsOutOfScopeOrganization(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	visibleOrgID := uuid.New()
	outsideOrgID := uuid.New()
	jwtSvc := auth.NewJWTService("router-test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "dashboard-user", tenantID.String(), []string{"user"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	userRepo := &routerAuthRepository{
		permissions: []string{"vehicle:read"},
		user:        &auth.User{ID: accountID.String(), Username: "dashboard-user", TenantUUID: tenantID.String(), Status: "active", AuthVersion: 1},
	}
	authSvc := auth.NewAuthService(jwtSvc, userRepo, userRepo)
	dashboardRepo := &routerDashboardRepository{}
	h := New(&Deps{
		Repos: &repository.Repositories{
			Orgs: &routerOrganizationScopeRepository{scope: &repository.AccountScope{
				TenantID:            tenantID,
				RootOrganizationIDs: []uuid.UUID{visibleOrgID},
				OrganizationIDs:     []uuid.UUID{visibleOrgID},
			}},
			Dashboard: dashboardRepo,
		},
		AuthSvc: authSvc,
		JWTSvc:  jwtSvc,
	})
	req := httptest.NewRequest(http.MethodGet, "/api/dashboard/overview?organization_id="+outsideOrgID.String(), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", rec.Code, rec.Body.String())
	}
	if dashboardRepo.called {
		t.Fatalf("expected dashboard repository not to be called for out-of-scope organization")
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if body["error"].(map[string]any)["code"] != "scope.out_of_scope" {
		t.Fatalf("unexpected error: %#v", body)
	}
}

func TestGlobalSearchRequiresAuthenticationButNoSearchPermission(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	assetID := uuid.New()
	jwtSvc := auth.NewJWTService("router-test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "search-user", tenantID.String(), []string{"user"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	userRepo := &routerAuthRepository{
		permissions: []string{"vehicle:read"},
		user:        &auth.User{ID: accountID.String(), Username: "search-user", TenantUUID: tenantID.String(), Status: "active", AuthVersion: 1},
	}
	authSvc := auth.NewAuthService(jwtSvc, userRepo, userRepo)
	searchRepo := &routerSearchRepository{result: &repository.SearchResult{
		Query: "沪A1002",
		Items: []repository.SearchItem{{
			Type:         repository.SearchTypeAsset,
			ID:           assetID,
			Title:        "沪A1002",
			Subtitle:     "VH-SH-A1002",
			Status:       "online",
			MatchedField: "plate_no",
			Href:         "/assets/" + assetID.String(),
		}},
	}}
	h := New(&Deps{
		Repos: &repository.Repositories{
			Orgs: &routerOrganizationScopeRepository{scope: &repository.AccountScope{
				TenantID:       tenantID,
				HasTenantScope: true,
			}},
			Search: searchRepo,
		},
		AuthSvc: authSvc,
		JWTSvc:  jwtSvc,
	})
	req := httptest.NewRequest(http.MethodGet, "/api/search?q=%E6%B2%AAA1002&types=asset,device&limit=5", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if !searchRepo.called {
		t.Fatalf("expected search repository to be called")
	}
	if searchRepo.filter.Query != "沪A1002" || searchRepo.filter.Limit != 5 {
		t.Fatalf("unexpected search filter: %+v", searchRepo.filter)
	}
	if len(searchRepo.filter.Types) != 1 || searchRepo.filter.Types[0] != repository.SearchTypeAsset {
		t.Fatalf("expected only asset type after permission filtering, got %+v", searchRepo.filter.Types)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	data := body["data"].(map[string]any)
	items := data["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["href"] != "/assets/"+assetID.String() {
		t.Fatalf("unexpected search response: %#v", data)
	}
}

func TestGlobalSearchRejectsShortQuery(t *testing.T) {
	tenantID := uuid.New()
	accountID := uuid.New()
	jwtSvc := auth.NewJWTService("router-test-secret")
	token, err := jwtSvc.GenerateAccessToken(accountID.String(), "search-user", tenantID.String(), []string{"user"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	userRepo := &routerAuthRepository{
		permissions: []string{"vehicle:read"},
		user:        &auth.User{ID: accountID.String(), Username: "search-user", TenantUUID: tenantID.String(), Status: "active", AuthVersion: 1},
	}
	authSvc := auth.NewAuthService(jwtSvc, userRepo, userRepo)
	searchRepo := &routerSearchRepository{}
	h := New(&Deps{
		Repos: &repository.Repositories{
			Orgs: &routerOrganizationScopeRepository{scope: &repository.AccountScope{
				TenantID:       tenantID,
				HasTenantScope: true,
			}},
			Search: searchRepo,
		},
		AuthSvc: authSvc,
		JWTSvc:  jwtSvc,
	})
	req := httptest.NewRequest(http.MethodGet, "/api/search?q=A", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", rec.Code, rec.Body.String())
	}
	if searchRepo.called {
		t.Fatalf("expected search repository not to be called")
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if body["error"].(map[string]any)["code"] != "search.query_too_short" {
		t.Fatalf("unexpected error: %#v", body)
	}
}

type routerAuthRepository struct {
	permissions []string
	user        *auth.User
}

func (r *routerAuthRepository) GetByUsername(context.Context, string) (*auth.User, error) {
	return nil, auth.ErrUserNotFound
}

func (r *routerAuthRepository) GetByID(context.Context, string) (*auth.User, error) {
	if r.user == nil {
		return nil, auth.ErrUserNotFound
	}
	return r.user, nil
}
func (r *routerAuthRepository) UpdateLastLogin(context.Context, string, time.Time) error { return nil }

func (r *routerAuthRepository) GetUserPermissions(context.Context, string) ([]string, error) {
	return r.permissions, nil
}

func (r *routerAuthRepository) CheckPermission(context.Context, string, string) (bool, error) {
	return false, nil
}

func (r *routerAuthRepository) GetPermissions(context.Context, string) ([]string, error) {
	return r.permissions, nil
}

type routerOrganizationScopeRepository struct {
	scope *repository.AccountScope
}

func (r *routerOrganizationScopeRepository) List(context.Context, uuid.UUID, *string) ([]*repository.Organization, error) {
	return nil, nil
}
func (r *routerOrganizationScopeRepository) ListAll(context.Context, uuid.UUID) ([]*repository.Organization, error) {
	return nil, nil
}
func (r *routerOrganizationScopeRepository) ListByPathPrefix(context.Context, uuid.UUID, string) ([]*repository.Organization, error) {
	return nil, nil
}
func (r *routerOrganizationScopeRepository) ListFleets(context.Context, uuid.UUID) ([]*repository.Organization, error) {
	return nil, nil
}
func (r *routerOrganizationScopeRepository) GetByID(context.Context, uuid.UUID, uuid.UUID) (*repository.Organization, error) {
	return nil, repository.ErrNotFound
}
func (r *routerOrganizationScopeRepository) ResolveAccountScope(context.Context, uuid.UUID, uuid.UUID) (*repository.AccountScope, error) {
	return r.scope, nil
}
func (r *routerOrganizationScopeRepository) CreateFleet(context.Context, *repository.Organization) error {
	return nil
}
func (r *routerOrganizationScopeRepository) UpdateFleet(context.Context, *repository.Organization) error {
	return nil
}
func (r *routerOrganizationScopeRepository) DeleteFleet(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}
func (r *routerOrganizationScopeRepository) ListManagement(context.Context, uuid.UUID, repository.OrganizationListFilter, *repository.AccountScope) (*repository.PagedResult[repository.Organization], error) {
	return nil, nil
}
func (r *routerOrganizationScopeRepository) GetDetail(context.Context, uuid.UUID, uuid.UUID, *repository.AccountScope) (*repository.OrganizationDetail, error) {
	return nil, repository.ErrNotFound
}
func (r *routerOrganizationScopeRepository) CreateOrganization(context.Context, *repository.Organization) error {
	return nil
}
func (r *routerOrganizationScopeRepository) UpdateOrganization(context.Context, *repository.Organization) error {
	return nil
}
func (r *routerOrganizationScopeRepository) ArchiveOrganization(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

type routerDashboardRepository struct {
	overview *repository.DashboardOverview
	filter   repository.DashboardOverviewFilter
	called   bool
}

func (r *routerDashboardRepository) GetOverview(_ context.Context, _ uuid.UUID, filter repository.DashboardOverviewFilter, _ *repository.AccountScope) (*repository.DashboardOverview, error) {
	r.called = true
	r.filter = filter
	if r.overview != nil {
		return r.overview, nil
	}
	return &repository.DashboardOverview{}, nil
}

type routerSearchRepository struct {
	result *repository.SearchResult
	filter repository.SearchFilter
	called bool
}

func (r *routerSearchRepository) Search(_ context.Context, _ uuid.UUID, filter repository.SearchFilter, _ *repository.AccountScope) (*repository.SearchResult, error) {
	r.called = true
	r.filter = filter
	if r.result != nil {
		return r.result, nil
	}
	return &repository.SearchResult{Query: filter.Query, Items: []repository.SearchItem{}}, nil
}

func TestWebSocketRouteIsReachableWithQueryToken(t *testing.T) {
	jwtSvc := auth.NewJWTService("router-test-secret")
	token, err := jwtSvc.GenerateAccessToken(uuid.NewString(), "router-user", uuid.NewString(), []string{"user"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	h := New(&Deps{Repos: &repository.Repositories{}, JWTSvc: jwtSvc, WSHandler: ws.NewWSHandler(ws.NewHub(nil), jwtSvc)})

	// No credentials: rejected by the WebSocket handler itself.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/ws", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", rec.Code)
	}

	// Valid query token but not an upgrade request: it must get past authentication
	// (the upgrader then answers 400), not be stopped with 401 by AuthMiddleware.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/ws?token="+token, nil))
	if rec.Code == http.StatusUnauthorized {
		t.Fatalf("query token was rejected before reaching the WebSocket handler: %s", rec.Body.String())
	}
}
