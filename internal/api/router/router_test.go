package router

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := &routerAuthRepository{permissions: tt.permissions}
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
}

func (r *routerAuthRepository) GetByUsername(context.Context, string) (*auth.User, error) {
	return nil, auth.ErrUserNotFound
}

func (r *routerAuthRepository) GetUserPermissions(context.Context, string) ([]string, error) {
	return r.permissions, nil
}

func (r *routerAuthRepository) CheckPermission(context.Context, string, string) (bool, error) {
	return false, nil
}

func (r *routerAuthRepository) GetPermissions(context.Context, string) ([]string, error) {
	return r.permissions, nil
}
