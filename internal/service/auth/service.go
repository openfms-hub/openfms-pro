package auth

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserNotFound       = errors.New("user not found")
)

type User struct {
	ID           string
	Username     string
	PasswordHash string
	Email        string
	DisplayName  string
	TenantID     string
	TenantUUID   string
}

type UserRepository interface {
	GetByUsername(ctx context.Context, username string) (*User, error)
	GetUserPermissions(ctx context.Context, userID string) ([]string, error)
}

type LoginResponse struct {
	AccessToken  string   `json:"access_token"`
	RefreshToken string   `json:"refresh_token"`
	ExpiresIn    int64    `json:"expires_in"`
	User         UserInfo `json:"user"`
}

type UserInfo struct {
	ID          string   `json:"id"`
	Username    string   `json:"username"`
	DisplayName string   `json:"display_name"`
	Email       string   `json:"email"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
}

type AuthService struct {
	jwtSvc      *JWTService
	userRepo    UserRepository
	permChecker PermissionChecker
}

func NewAuthService(jwtSvc *JWTService, userRepo UserRepository, permChecker PermissionChecker) *AuthService {
	return &AuthService{
		jwtSvc:      jwtSvc,
		userRepo:    userRepo,
		permChecker: permChecker,
	}
}

func (s *AuthService) Login(ctx context.Context, username, password string) (*LoginResponse, error) {
	user, err := s.userRepo.GetByUsername(ctx, username)
	if err != nil {
		slog.Error("login: user lookup failed", "username", username, "error", err)
		if errors.Is(err, ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	slog.Info("login: user found", "username", username)
	if err := VerifyPassword(user.PasswordHash, password); err != nil {
		slog.Error("login: password verification failed", "username", username, "error", err)
		return nil, ErrInvalidCredentials
	}

	return s.buildLoginResponse(ctx, user)
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*LoginResponse, error) {
	claims, err := s.jwtSvc.ValidateToken(refreshToken)
	if err != nil {
		return nil, err
	}
	if claims.TokenType != RefreshTokenType {
		return nil, ErrInvalidToken
	}

	user, err := s.userRepo.GetByUsername(ctx, claims.Username)
	if err != nil {
		return nil, err
	}

	return s.buildLoginResponse(ctx, user)
}

func (s *AuthService) buildLoginResponse(ctx context.Context, user *User) (*LoginResponse, error) {
	roles, err := s.loadRoles(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	permissions, err := s.userRepo.GetUserPermissions(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	if permissions == nil {
		permissions = []string{}
	}

	tokenTenantID := user.TokenTenantID()

	accessToken, err := s.jwtSvc.GenerateAccessToken(user.ID, user.Username, tokenTenantID, roles)
	if err != nil {
		return nil, err
	}

	refreshToken, err := s.jwtSvc.GenerateRefreshToken(user.ID, user.Username, tokenTenantID)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.jwtSvc.AccessTTL() / time.Second),
		User: UserInfo{
			ID:          user.ID,
			Username:    user.Username,
			DisplayName: user.DisplayName,
			Email:       user.Email,
			Roles:       roles,
			Permissions: permissions,
		},
	}, nil
}

func (u *User) TokenTenantID() string {
	if u.TenantUUID != "" {
		return u.TenantUUID
	}
	return u.TenantID
}

func (s *AuthService) CheckPermission(ctx context.Context, userID string, permission string) (bool, error) {
	return s.permChecker.CheckPermission(ctx, userID, permission)
}

func (s *AuthService) GetPermissions(ctx context.Context, userID string) ([]string, error) {
	return s.userRepo.GetUserPermissions(ctx, userID)
}

func (s *AuthService) loadRoles(ctx context.Context, userID string) ([]string, error) {
	perms, err := s.userRepo.GetUserPermissions(ctx, userID)
	if err != nil {
		return nil, err
	}
	return deriveRoles(perms), nil
}

func deriveRoles(permissions []string) []string {
	permSet := make(map[string]bool, len(permissions))
	for _, p := range permissions {
		permSet[p] = true
	}

	var roles []string
	if permSet["system.admin"] || (permSet["user:write"] && permSet["role:write"]) {
		roles = append(roles, "admin")
	} else {
		roles = append(roles, "user")
	}
	if roles == nil {
		roles = []string{}
	}
	return roles
}
