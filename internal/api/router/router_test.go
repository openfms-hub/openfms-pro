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
