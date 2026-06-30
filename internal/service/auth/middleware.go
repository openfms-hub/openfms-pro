package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
)

type contextKey int

const (
	claimsKey contextKey = iota
	permissionsKey
)

type PermissionChecker interface {
	CheckPermission(ctx context.Context, userID string, permission string) (bool, error)
}

func AuthMiddleware(jwtSvc *JWTService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" {
				writeAuthError(w, http.StatusUnauthorized, "common.unauthorized", "Missing Authorization header")
				return
			}

			parts := strings.SplitN(header, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") || parts[1] == "" {
				writeAuthError(w, http.StatusUnauthorized, "auth.token_invalid", "Invalid Authorization header format")
				return
			}

			claims, err := jwtSvc.ValidateToken(parts[1])
			if err != nil {
				writeAuthError(w, http.StatusUnauthorized, "auth.token_invalid", "Token validation failed")
				return
			}

			if claims.TokenType != AccessTokenType {
				writeAuthError(w, http.StatusUnauthorized, "auth.token_invalid", "Invalid token type")
				return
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
				writeAuthError(w, http.StatusUnauthorized, "common.unauthorized", "Authentication required")
				return
			}

			permissions, err := loadPermissions(r.Context(), permChecker, claims.UserID)
			if err != nil {
				writeAuthError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load permissions")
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
				writeAuthError(w, http.StatusForbidden, "auth.permission_denied", "No permissions loaded")
				return
			}

			for _, p := range permissions {
				if p == perm {
					next.ServeHTTP(w, r)
					return
				}
			}

			writeAuthError(w, http.StatusForbidden, "auth.permission_denied", "Insufficient permissions")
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
	knownPermissions := []string{
		"fleet.view", "fleet.manage",
		"device.view", "device.manage",
		"user.view", "user.manage",
		"report.view", "report.manage",
		"alert.view", "alert.manage",
		"system.admin",
	}

	var granted []string
	for _, perm := range knownPermissions {
		ok, err := checker.CheckPermission(ctx, userID, perm)
		if err != nil {
			return nil, err
		}
		if ok {
			granted = append(granted, perm)
		}
	}
	if granted == nil {
		granted = []string{}
	}
	return granted, nil
}

func writeAuthError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}
