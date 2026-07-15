package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// ---------------------------------------------------------------------------
// JWT tests
// ---------------------------------------------------------------------------

func TestJWT_GenerateAccessToken(t *testing.T) {
	svc := NewJWTService("test-secret")
	token, err := svc.GenerateAccessToken("user1", "testuser", "tenant1", []string{"admin"})
	if err != nil {
		t.Fatalf("GenerateAccessToken failed: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}
}

func TestJWT_GenerateRefreshToken(t *testing.T) {
	svc := NewJWTService("test-secret")
	token, err := svc.GenerateRefreshToken("user1", "testuser", "tenant1")
	if err != nil {
		t.Fatalf("GenerateRefreshToken failed: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}
}

func TestJWT_ValidateValidToken(t *testing.T) {
	svc := NewJWTService("test-secret")
	tokenStr, err := svc.GenerateAccessToken("user1", "testuser", "tenant1", []string{"admin"})
	if err != nil {
		t.Fatalf("GenerateAccessToken failed: %v", err)
	}

	claims, err := svc.ValidateToken(tokenStr)
	if err != nil {
		t.Fatalf("ValidateToken failed: %v", err)
	}
	if claims.UserID != "user1" {
		t.Errorf("expected UserID user1, got %s", claims.UserID)
	}
	if claims.Username != "testuser" {
		t.Errorf("expected Username testuser, got %s", claims.Username)
	}
	if claims.TenantID != "tenant1" {
		t.Errorf("expected TenantID tenant1, got %s", claims.TenantID)
	}
	if len(claims.Roles) != 1 || claims.Roles[0] != "admin" {
		t.Errorf("expected Roles [admin], got %v", claims.Roles)
	}
	if claims.TokenType != AccessTokenType {
		t.Errorf("expected TokenType %s, got %s", AccessTokenType, claims.TokenType)
	}
}

func TestJWT_RejectsTokenWithoutAuthVersion(t *testing.T) {
	svc := NewJWTService("test-secret")
	now := time.Now()
	claims := &Claims{UserID: "user1", Username: "testuser", TenantID: "tenant1", TokenType: AccessTokenType, RegisteredClaims: jwt.RegisteredClaims{Subject: "user1", IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)), NotBefore: jwt.NewNumericDate(now), Issuer: "openfms"}}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	raw, err := token.SignedString(svc.secret)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = svc.ValidateToken(raw); err == nil {
		t.Fatal("expected legacy token without auth_version to be rejected")
	}
}

func TestJWT_ValidateExpiredToken(t *testing.T) {
	svc := NewJWTService("test-secret")
	now := time.Now()
	claims := &Claims{
		UserID:    "user1",
		Username:  "testuser",
		TenantID:  "tenant1",
		Roles:     []string{"admin"},
		TokenType: AccessTokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user1",
			IssuedAt:  jwt.NewNumericDate(now.Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(now.Add(-1 * time.Hour)),
			NotBefore: jwt.NewNumericDate(now.Add(-2 * time.Hour)),
			Issuer:    "openfms",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString(svc.secret)
	if err != nil {
		t.Fatalf("failed to sign token: %v", err)
	}

	_, err = svc.ValidateToken(tokenStr)
	if err == nil {
		t.Fatal("expected error for expired token, got nil")
	}
}

func TestJWT_RejectWrongSigningMethod(t *testing.T) {
	svc := NewJWTService("test-secret")
	claims := &Claims{
		UserID:    "user1",
		TokenType: AccessTokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: "openfms",
		},
	}
	// Use RS256 (RSA) which is not HMAC -- the validation code checks for SigningMethodHMAC
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("failed to generate RSA key: %v", err)
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tokenStr, err := token.SignedString(key)
	if err != nil {
		t.Fatalf("failed to sign token: %v", err)
	}

	_, err = svc.ValidateToken(tokenStr)
	if err == nil {
		t.Fatal("expected error for wrong signing method, got nil")
	}
}

func TestJWT_RejectWrongTokenTypeForRefresh(t *testing.T) {
	svc := NewJWTService("test-secret")
	accessToken, err := svc.GenerateAccessToken("user1", "testuser", "tenant1", []string{"admin"})
	if err != nil {
		t.Fatalf("GenerateAccessToken failed: %v", err)
	}

	_, err = svc.RefreshAccessToken(accessToken)
	if err == nil {
		t.Fatal("expected error when using access token for refresh, got nil")
	}
}

func TestJWT_RefreshAccessToken(t *testing.T) {
	svc := NewJWTService("test-secret")
	refreshToken, err := svc.GenerateRefreshToken("user1", "testuser", "tenant1")
	if err != nil {
		t.Fatalf("GenerateRefreshToken failed: %v", err)
	}

	newAccessToken, err := svc.RefreshAccessToken(refreshToken)
	if err != nil {
		t.Fatalf("RefreshAccessToken failed: %v", err)
	}
	if newAccessToken == "" {
		t.Fatal("expected non-empty access token")
	}

	claims, err := svc.ValidateToken(newAccessToken)
	if err != nil {
		t.Fatalf("new access token validation failed: %v", err)
	}
	if claims.TokenType != AccessTokenType {
		t.Errorf("expected TokenType %s, got %s", AccessTokenType, claims.TokenType)
	}
	if claims.UserID != "user1" {
		t.Errorf("expected UserID user1, got %s", claims.UserID)
	}
}

// ---------------------------------------------------------------------------
// Password tests
// ---------------------------------------------------------------------------

func TestPassword_HashAndVerifyRoundTrip(t *testing.T) {
	password := "mySecretPassword123!"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	if hash == "" {
		t.Fatal("expected non-empty hash")
	}

	err = VerifyPassword(hash, password)
	if err != nil {
		t.Errorf("VerifyPassword failed for correct password: %v", err)
	}
}

func TestPassword_WrongPasswordFails(t *testing.T) {
	password := "correctPassword"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}

	err = VerifyPassword(hash, "wrongPassword")
	if err == nil {
		t.Fatal("expected error for wrong password, got nil")
	}
}

// ---------------------------------------------------------------------------
// i18n tests
// ---------------------------------------------------------------------------

func TestMessageStore_GetEn(t *testing.T) {
	store := NewMessageStore()
	msg := store.Get("en", "auth.invalid_credentials")
	expected := "Invalid username or password"
	if msg != expected {
		t.Errorf("expected %q, got %q", expected, msg)
	}
}

func TestMessageStore_GetZh(t *testing.T) {
	store := NewMessageStore()
	msg := store.Get("zh", "auth.invalid_credentials")
	expected := "用户名或密码错误"
	if msg != expected {
		t.Errorf("expected %q, got %q", expected, msg)
	}
}

func TestMessageStore_FallbackToEn(t *testing.T) {
	store := NewMessageStore()
	msg := store.Get("fr", "auth.invalid_credentials")
	expected := "Invalid username or password"
	if msg != expected {
		t.Errorf("expected %q, got %q", expected, msg)
	}
}

func TestMessageStore_UnknownKey(t *testing.T) {
	store := NewMessageStore()
	msg := store.Get("en", "nonexistent.key")
	if msg != "nonexistent.key" {
		t.Errorf("expected key itself %q, got %q", "nonexistent.key", msg)
	}
}

func TestLangFromHeader_zhCN(t *testing.T) {
	lang := LangFromHeader("zh-CN,zh;q=0.9,en;q=0.8")
	if lang != "zh" {
		t.Errorf("expected zh, got %s", lang)
	}
}

func TestLangFromHeader_enUS(t *testing.T) {
	lang := LangFromHeader("en-US,en;q=0.9")
	if lang != "en" {
		t.Errorf("expected en, got %s", lang)
	}
}

func TestLangFromHeader_Empty(t *testing.T) {
	lang := LangFromHeader("")
	if lang != "en" {
		t.Errorf("expected en, got %s", lang)
	}
}

func TestLangFromHeader_MixedNonChinese(t *testing.T) {
	lang := LangFromHeader("fr-CH, fr;q=0.9, en;q=0.8, de;q=0.7, *;q=0.5")
	if lang != "en" {
		t.Errorf("expected en, got %s", lang)
	}
}

func TestLangFromHeader_zhWithWeight(t *testing.T) {
	lang := LangFromHeader("en;q=0.8, zh-CN;q=0.9")
	if lang != "zh" {
		t.Errorf("expected zh, got %s", lang)
	}
}

// ---------------------------------------------------------------------------
// Service tests
// ---------------------------------------------------------------------------

// mockUserRepo implements UserRepository for testing.
type mockUserRepo struct {
	users              map[string]*User
	permissions        map[string][]string
	getByUsernameErr   error
	getPermissionsErr  error
	updateLastLoginErr error
	lastLoginUpdates   int
}

func (m *mockUserRepo) GetByUsername(_ context.Context, username string) (*User, error) {
	if m.getByUsernameErr != nil {
		return nil, m.getByUsernameErr
	}
	user, ok := m.users[username]
	if !ok {
		return nil, ErrUserNotFound
	}
	return user, nil
}

func (m *mockUserRepo) GetByID(_ context.Context, userID string) (*User, error) {
	for _, user := range m.users {
		if user.ID == userID {
			return user, nil
		}
	}
	return nil, ErrUserNotFound
}

func (m *mockUserRepo) UpdateLastLogin(_ context.Context, _ string, _ time.Time) error {
	m.lastLoginUpdates++
	return m.updateLastLoginErr
}

func (m *mockUserRepo) GetUserPermissions(_ context.Context, userID string) ([]string, error) {
	if m.getPermissionsErr != nil {
		return nil, m.getPermissionsErr
	}
	perms, ok := m.permissions[userID]
	if !ok {
		return []string{}, nil
	}
	return perms, nil
}

type mockPermissionChecker struct{}

func (m *mockPermissionChecker) CheckPermission(_ context.Context, _ string, _ string) (bool, error) {
	return false, nil
}

func (m *mockPermissionChecker) GetPermissions(_ context.Context, _ string) ([]string, error) {
	return []string{}, nil
}

func TestService_LoginSuccess(t *testing.T) {
	password := "testpass123"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}

	repo := &mockUserRepo{
		users: map[string]*User{
			"testuser": {
				ID:           "user1",
				Username:     "testuser",
				PasswordHash: hash,
				Email:        "test@example.com",
				DisplayName:  "Test User",
				TenantID:     "tenant1",
			},
		},
		permissions: map[string][]string{
			"user1": {"fleet:read", "device:read"},
		},
	}
	jwtSvc := NewJWTService("test-secret")
	permChecker := &mockPermissionChecker{}
	authSvc := NewAuthService(jwtSvc, repo, permChecker)

	resp, err := authSvc.Login(context.Background(), "testuser", password)
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	if resp.AccessToken == "" {
		t.Error("expected non-empty access token")
	}
	if resp.RefreshToken == "" {
		t.Error("expected non-empty refresh token")
	}
	if resp.ExpiresIn <= 0 {
		t.Errorf("expected positive ExpiresIn, got %d", resp.ExpiresIn)
	}
	if resp.User.ID != "user1" {
		t.Errorf("expected User.ID user1, got %s", resp.User.ID)
	}
	if resp.User.Username != "testuser" {
		t.Errorf("expected User.Username testuser, got %s", resp.User.Username)
	}
	if resp.User.DisplayName != "Test User" {
		t.Errorf("expected User.DisplayName 'Test User', got %s", resp.User.DisplayName)
	}
	if resp.User.Email != "test@example.com" {
		t.Errorf("expected User.Email test@example.com, got %s", resp.User.Email)
	}
	if len(resp.User.Roles) != 1 || resp.User.Roles[0] != "user" {
		t.Errorf("expected Roles [user], got %v", resp.User.Roles)
	}
	if len(resp.User.Permissions) != 2 {
		t.Errorf("expected 2 permissions, got %d", len(resp.User.Permissions))
	}
	if repo.lastLoginUpdates != 1 {
		t.Fatalf("expected successful login to update last_login_at once, got %d", repo.lastLoginUpdates)
	}
}

func TestServiceRefreshRejectsChangedAuthVersion(t *testing.T) {
	repo := &mockUserRepo{users: map[string]*User{"testuser": {ID: "user1", Username: "testuser", TenantID: "tenant1", Status: "active", AuthVersion: 2}}, permissions: map[string][]string{}}
	jwtSvc := NewJWTService("test-secret")
	service := NewAuthService(jwtSvc, repo, &mockPermissionChecker{})
	token, err := jwtSvc.GenerateRefreshTokenWithVersion("user1", "testuser", "tenant1", 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = service.Refresh(context.Background(), token); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected invalid token after auth version change, got %v", err)
	}
}

func TestAuthMiddlewareRejectsInactiveAccount(t *testing.T) {
	repo := &mockUserRepo{users: map[string]*User{"testuser": {ID: "user1", Username: "testuser", TenantID: "tenant1", Status: "disabled", AuthVersion: 1}}, permissions: map[string][]string{}}
	jwtSvc := NewJWTService("test-secret")
	service := NewAuthService(jwtSvc, repo, &mockPermissionChecker{})
	token, err := jwtSvc.GenerateAccessToken("user1", "testuser", "tenant1", nil)
	if err != nil {
		t.Fatal(err)
	}
	h := AuthMiddleware(jwtSvc, service)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for disabled account, got %d", rec.Code)
	}
}

func TestService_LoginUsesTargetTenantUUIDInToken(t *testing.T) {
	password := "testpass123"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}

	tenantUUID := "11111111-1111-1111-1111-111111111111"
	repo := &mockUserRepo{
		users: map[string]*User{
			"testuser": {
				ID:           "user1",
				Username:     "testuser",
				PasswordHash: hash,
				TenantID:     "default",
				TenantUUID:   tenantUUID,
			},
		},
		permissions: map[string][]string{
			"user1": {"device:read"},
		},
	}
	jwtSvc := NewJWTService("test-secret")
	authSvc := NewAuthService(jwtSvc, repo, &mockPermissionChecker{})

	resp, err := authSvc.Login(context.Background(), "testuser", password)
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}

	claims, err := jwtSvc.ValidateToken(resp.AccessToken)
	if err != nil {
		t.Fatalf("ValidateToken failed: %v", err)
	}
	if claims.TenantID != tenantUUID {
		t.Fatalf("expected token tenant_id %s, got %s", tenantUUID, claims.TenantID)
	}
}

func TestService_LoginWrongPassword(t *testing.T) {
	hash, err := HashPassword("correctpass")
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}

	repo := &mockUserRepo{
		users: map[string]*User{
			"testuser": {
				ID:           "user1",
				Username:     "testuser",
				PasswordHash: hash,
				TenantID:     "tenant1",
			},
		},
		permissions: map[string][]string{
			"user1": {},
		},
	}
	jwtSvc := NewJWTService("test-secret")
	permChecker := &mockPermissionChecker{}
	authSvc := NewAuthService(jwtSvc, repo, permChecker)

	_, err = authSvc.Login(context.Background(), "testuser", "wrongpass")
	if err != ErrInvalidCredentials {
		t.Errorf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestService_LoginUserNotFound(t *testing.T) {
	repo := &mockUserRepo{
		users:       map[string]*User{},
		permissions: map[string][]string{},
	}
	jwtSvc := NewJWTService("test-secret")
	permChecker := &mockPermissionChecker{}
	authSvc := NewAuthService(jwtSvc, repo, permChecker)

	_, err := authSvc.Login(context.Background(), "nonexistent", "password")
	if err != ErrInvalidCredentials {
		t.Errorf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestService_LoginRepoError(t *testing.T) {
	repo := &mockUserRepo{
		users:            map[string]*User{},
		permissions:      map[string][]string{},
		getByUsernameErr: context.DeadlineExceeded,
	}
	jwtSvc := NewJWTService("test-secret")
	permChecker := &mockPermissionChecker{}
	authSvc := NewAuthService(jwtSvc, repo, permChecker)

	_, err := authSvc.Login(context.Background(), "testuser", "password")
	if err != context.DeadlineExceeded {
		t.Errorf("expected context.DeadlineExceeded, got %v", err)
	}
}

func TestService_RefreshSuccess(t *testing.T) {
	repo := &mockUserRepo{
		users: map[string]*User{
			"testuser": {
				ID:           "user1",
				Username:     "testuser",
				PasswordHash: "irrelevant",
				Email:        "test@example.com",
				DisplayName:  "Test User",
				TenantID:     "tenant1",
			},
		},
		permissions: map[string][]string{
			"user1": {"fleet.view"},
		},
	}
	jwtSvc := NewJWTService("test-secret")
	permChecker := &mockPermissionChecker{}
	authSvc := NewAuthService(jwtSvc, repo, permChecker)

	refreshToken, err := jwtSvc.GenerateRefreshToken("user1", "testuser", "tenant1")
	if err != nil {
		t.Fatalf("GenerateRefreshToken failed: %v", err)
	}

	resp, err := authSvc.Refresh(context.Background(), refreshToken)
	if err != nil {
		t.Fatalf("Refresh failed: %v", err)
	}
	if resp.AccessToken == "" {
		t.Error("expected non-empty access token in refresh response")
	}
	if resp.RefreshToken == "" {
		t.Error("expected non-empty refresh token in refresh response")
	}
	// Verify the new tokens are valid
	accessClaims, err := jwtSvc.ValidateToken(resp.AccessToken)
	if err != nil {
		t.Errorf("new access token invalid: %v", err)
	}
	if accessClaims.TokenType != AccessTokenType {
		t.Errorf("expected access token type, got %s", accessClaims.TokenType)
	}
	if accessClaims.UserID != "user1" {
		t.Errorf("expected user1, got %s", accessClaims.UserID)
	}
}

func TestService_RefreshWithAccessTokenFails(t *testing.T) {
	repo := &mockUserRepo{
		users:       map[string]*User{},
		permissions: map[string][]string{},
	}
	jwtSvc := NewJWTService("test-secret")
	permChecker := &mockPermissionChecker{}
	authSvc := NewAuthService(jwtSvc, repo, permChecker)

	accessToken, err := jwtSvc.GenerateAccessToken("user1", "testuser", "tenant1", []string{"user"})
	if err != nil {
		t.Fatalf("GenerateAccessToken failed: %v", err)
	}

	_, err = authSvc.Refresh(context.Background(), accessToken)
	if err == nil {
		t.Fatal("expected error when refreshing with access token, got nil")
	}
}

func TestService_RefreshUserNotFound(t *testing.T) {
	repo := &mockUserRepo{
		users:       map[string]*User{}, // no users
		permissions: map[string][]string{},
	}
	jwtSvc := NewJWTService("test-secret")
	permChecker := &mockPermissionChecker{}
	authSvc := NewAuthService(jwtSvc, repo, permChecker)

	refreshToken, err := jwtSvc.GenerateRefreshToken("user1", "nonexistent", "tenant1")
	if err != nil {
		t.Fatalf("GenerateRefreshToken failed: %v", err)
	}

	_, err = authSvc.Refresh(context.Background(), refreshToken)
	if err == nil {
		t.Fatal("expected error when user not found after refresh, got nil")
	}
}

func TestService_CheckPermission(t *testing.T) {
	repo := &mockUserRepo{
		users:       map[string]*User{},
		permissions: map[string][]string{},
	}
	jwtSvc := NewJWTService("test-secret")
	permChecker := &mockPermissionChecker{}
	authSvc := NewAuthService(jwtSvc, repo, permChecker)

	ok, err := authSvc.CheckPermission(context.Background(), "user1", "fleet.view")
	if err != nil {
		t.Fatalf("CheckPermission failed: %v", err)
	}
	if ok {
		t.Error("expected CheckPermission to return false from mock")
	}
}

// ---------------------------------------------------------------------------
// deriveRoles tests (unexported function, tested white-box)
// ---------------------------------------------------------------------------

func TestDeriveRoles_AdminPerm(t *testing.T) {
	roles := deriveRoles([]string{"system.admin", "fleet.view"})
	if len(roles) != 1 || roles[0] != "admin" {
		t.Errorf("expected [admin], got %v", roles)
	}
}

func TestDeriveRoles_AdminFromCurrentPermissions(t *testing.T) {
	roles := deriveRoles([]string{"user:write", "role:write"})
	if len(roles) != 1 || roles[0] != "admin" {
		t.Errorf("expected [admin], got %v", roles)
	}
}

func TestDeriveRoles_WithoutAdminPerm(t *testing.T) {
	roles := deriveRoles([]string{"fleet:read", "device:write"})
	if len(roles) != 1 || roles[0] != "user" {
		t.Errorf("expected [user], got %v", roles)
	}
}

func TestDeriveRoles_EmptyPerms(t *testing.T) {
	roles := deriveRoles([]string{})
	if len(roles) != 1 || roles[0] != "user" {
		t.Errorf("expected [user], got %v", roles)
	}
}

func TestDeriveRoles_NilPerms(t *testing.T) {
	roles := deriveRoles(nil)
	if len(roles) != 1 || roles[0] != "user" {
		t.Errorf("expected [user], got %v", roles)
	}
}

// ---------------------------------------------------------------------------
// Middleware context helpers
// ---------------------------------------------------------------------------

func TestClaimsFromContext(t *testing.T) {
	claims := &Claims{
		UserID:   "user1",
		Username: "testuser",
		TenantID: "tenant1",
		Roles:    []string{"admin"},
	}
	ctx := context.WithValue(context.Background(), claimsKey, claims)

	got, ok := ClaimsFromContext(ctx)
	if !ok {
		t.Fatal("ClaimsFromContext returned ok=false")
	}
	if got.UserID != "user1" {
		t.Errorf("expected UserID user1, got %s", got.UserID)
	}
	if got.Username != "testuser" {
		t.Errorf("expected Username testuser, got %s", got.Username)
	}
	if got.TenantID != "tenant1" {
		t.Errorf("expected TenantID tenant1, got %s", got.TenantID)
	}
	if len(got.Roles) != 1 || got.Roles[0] != "admin" {
		t.Errorf("expected Roles [admin], got %v", got.Roles)
	}
}

func TestClaimsFromContext_NoClaims(t *testing.T) {
	_, ok := ClaimsFromContext(context.Background())
	if ok {
		t.Fatal("expected ok=false for context without claims")
	}
}

func TestPermissionsFromContext(t *testing.T) {
	perms := []string{"fleet.view", "device.manage"}
	ctx := context.WithValue(context.Background(), permissionsKey, perms)

	got, ok := PermissionsFromContext(ctx)
	if !ok {
		t.Fatal("PermissionsFromContext returned ok=false")
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 permissions, got %d", len(got))
	}
	if got[0] != "fleet.view" || got[1] != "device.manage" {
		t.Errorf("expected [fleet.view device.manage], got %v", got)
	}
}

func TestPermissionsFromContext_NoPermissions(t *testing.T) {
	_, ok := PermissionsFromContext(context.Background())
	if ok {
		t.Fatal("expected ok=false for context without permissions")
	}
}

func TestTenantIDFromContext(t *testing.T) {
	claims := &Claims{
		UserID:   "user1",
		TenantID: "tenant1",
	}
	ctx := context.WithValue(context.Background(), claimsKey, claims)

	tenantID := TenantIDFromContext(ctx)
	if tenantID != "tenant1" {
		t.Errorf("expected tenant1, got %s", tenantID)
	}
}

func TestTenantIDFromContext_NoClaims(t *testing.T) {
	tenantID := TenantIDFromContext(context.Background())
	if tenantID != "" {
		t.Errorf("expected empty string, got %s", tenantID)
	}
}
