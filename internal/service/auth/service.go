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
	ErrAccountInactive    = errors.New("account inactive")
	ErrAuthVersionChanged = errors.New("authentication version changed")
)

type User struct {
	ID           string
	Username     string
	PasswordHash string
	Email        string
	DisplayName  string
	TenantID     string
	TenantUUID   string
	Status       string
	AuthVersion  int
}

type UserRepository interface {
	GetByUsername(ctx context.Context, username string) (*User, error)
	GetByID(ctx context.Context, userID string) (*User, error)
	GetUserPermissions(ctx context.Context, userID string) ([]string, error)
	UpdateLastLogin(ctx context.Context, userID string, occurredAt time.Time) error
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
	if !user.IsActive() {
		return nil, ErrInvalidCredentials
	}
	if err := s.userRepo.UpdateLastLogin(ctx, user.ID, time.Now().UTC()); err != nil {
		return nil, err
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

	user, err := s.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, err
	}
	if err := validateUserClaims(user, claims); err != nil {
		return nil, ErrInvalidToken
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

	authVersion := user.EffectiveAuthVersion()
	accessToken, err := s.jwtSvc.GenerateAccessTokenWithVersion(user.ID, user.Username, tokenTenantID, roles, authVersion)
	if err != nil {
		return nil, err
	}

	refreshToken, err := s.jwtSvc.GenerateRefreshTokenWithVersion(user.ID, user.Username, tokenTenantID, authVersion)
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

func (u *User) EffectiveAuthVersion() int {
	if u.AuthVersion > 0 {
		return u.AuthVersion
	}
	return 1
}
func (u *User) IsActive() bool { return u.Status == "" || u.Status == "active" }

func validateUserClaims(user *User, claims *Claims) error {
	if user == nil || !user.IsActive() {
		return ErrAccountInactive
	}
	if user.ID != claims.UserID || user.TokenTenantID() != claims.TenantID {
		return ErrInvalidToken
	}
	if user.EffectiveAuthVersion() != claims.AuthVersion {
		return ErrAuthVersionChanged
	}
	return nil
}

func (s *AuthService) ValidateAccountState(ctx context.Context, claims *Claims) error {
	user, err := s.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return err
	}
	return validateUserClaims(user, claims)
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
