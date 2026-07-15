package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	apimiddleware "github.com/openfms-hub/open-fms/internal/api/middleware"
)

type contextKey int

const (
	claimsKey contextKey = iota
	permissionsKey
)

type PermissionChecker interface {
	CheckPermission(ctx context.Context, userID string, permission string) (bool, error)
	GetPermissions(ctx context.Context, userID string) ([]string, error)
}

type AccountStateValidator interface {
	ValidateAccountState(context.Context, *Claims) error
}

func AuthMiddleware(jwtSvc *JWTService, validators ...AccountStateValidator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" {
				writeAuthError(w, r, http.StatusUnauthorized, "common.unauthorized", "Missing Authorization header")
				return
			}

			parts := strings.SplitN(header, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") || parts[1] == "" {
				writeAuthError(w, r, http.StatusUnauthorized, "auth.token_invalid", "Invalid Authorization header format")
				return
			}

			claims, err := jwtSvc.ValidateToken(parts[1])
			if err != nil {
				writeAuthError(w, r, http.StatusUnauthorized, "auth.token_invalid", "Token validation failed")
				return
			}

			if claims.TokenType != AccessTokenType {
				writeAuthError(w, r, http.StatusUnauthorized, "auth.token_invalid", "Invalid token type")
				return
			}
			if len(validators) > 0 && validators[0] != nil {
				if err := validators[0].ValidateAccountState(r.Context(), claims); err != nil {
					writeAuthError(w, r, http.StatusUnauthorized, "auth.token_revoked", "Account session is no longer valid")
					return
				}
			}

			ctx := context.WithValue(r.Context(), claimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func PermissionMiddleware(permChecker PermissionChecker) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok {
				writeAuthError(w, r, http.StatusUnauthorized, "common.unauthorized", "Authentication required")
				return
			}

			permissions, err := loadPermissions(r.Context(), permChecker, claims.UserID)
			if err != nil {
				writeAuthError(w, r, http.StatusInternalServerError, "common.internal_error", "Failed to load permissions")
				return
			}

			ctx := context.WithValue(r.Context(), permissionsKey, permissions)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequirePermission(perm string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			permissions, ok := PermissionsFromContext(r.Context())
			if !ok {
				writeAuthError(w, r, http.StatusForbidden, "auth.permission_denied", "No permissions loaded")
				return
			}

			for _, p := range permissions {
				if p == perm {
					next.ServeHTTP(w, r)
					return
				}
			}

			writeAuthError(w, r, http.StatusForbidden, "auth.permission_denied", "Insufficient permissions")
		})
	}
}

func ClaimsFromContext(ctx context.Context) (*Claims, bool) {
	claims, ok := ctx.Value(claimsKey).(*Claims)
	return claims, ok
}

func PermissionsFromContext(ctx context.Context) ([]string, bool) {
	perms, ok := ctx.Value(permissionsKey).([]string)
	return perms, ok
}

func TenantIDFromContext(ctx context.Context) string {
	if claims, ok := ClaimsFromContext(ctx); ok {
		return claims.TenantID
	}
	return ""
}

func loadPermissions(ctx context.Context, checker PermissionChecker, userID string) ([]string, error) {
	granted, err := checker.GetPermissions(ctx, userID)
	if err != nil {
		return nil, err
	}
	if granted == nil {
		return []string{}, nil
	}
	return granted, nil
}

func writeAuthError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
		"request_id": apimiddleware.RequestIDFromContext(r.Context()),
	})
}
