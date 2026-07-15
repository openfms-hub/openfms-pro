package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	AccessTokenType  = "access"
	RefreshTokenType = "refresh"

	defaultAccessTTL  = 15 * time.Minute
	defaultRefreshTTL = 7 * 24 * time.Hour
)

var ErrInvalidToken = errors.New("invalid token")

type Claims struct {
	UserID      string   `json:"user_id"`
	Username    string   `json:"username"`
	TenantID    string   `json:"tenant_id"`
	Roles       []string `json:"roles"`
	TokenType   string   `json:"token_type"`
	AuthVersion int      `json:"auth_version"`
	jwt.RegisteredClaims
}

type JWTService struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
}

func NewJWTService(secret string) *JWTService {
	return &JWTService{
		secret:     []byte(secret),
		accessTTL:  defaultAccessTTL,
		refreshTTL: defaultRefreshTTL,
	}
}

func (s *JWTService) GenerateAccessToken(userID, username, tenantID string, roles []string) (string, error) {
	return s.GenerateAccessTokenWithVersion(userID, username, tenantID, roles, 1)
}

func (s *JWTService) GenerateAccessTokenWithVersion(userID, username, tenantID string, roles []string, authVersion int) (string, error) {
	return s.generateToken(userID, username, tenantID, roles, AccessTokenType, s.accessTTL, authVersion)
}

func (s *JWTService) GenerateRefreshToken(userID, username, tenantID string) (string, error) {
	return s.GenerateRefreshTokenWithVersion(userID, username, tenantID, 1)
}

func (s *JWTService) GenerateRefreshTokenWithVersion(userID, username, tenantID string, authVersion int) (string, error) {
	return s.generateToken(userID, username, tenantID, nil, RefreshTokenType, s.refreshTTL, authVersion)
}

func (s *JWTService) generateToken(userID, username, tenantID string, roles []string, tokenType string, ttl time.Duration, authVersion int) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID:      userID,
		Username:    username,
		TenantID:    tenantID,
		Roles:       roles,
		TokenType:   tokenType,
		AuthVersion: authVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "openfms",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}

func (s *JWTService) ValidateToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("%w: unexpected signing method %v", ErrInvalidToken, t.Header["alg"])
		}
		return s.secret, nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, ErrInvalidToken
	}
	if claims.AuthVersion <= 0 {
		return nil, fmt.Errorf("%w: missing auth version", ErrInvalidToken)
	}
	return claims, nil
}

func (s *JWTService) RefreshAccessToken(refreshTokenString string) (string, error) {
	claims, err := s.ValidateToken(refreshTokenString)
	if err != nil {
		return "", err
	}
	if claims.TokenType != RefreshTokenType {
		return "", fmt.Errorf("%w: expected refresh token", ErrInvalidToken)
	}
	return s.GenerateAccessTokenWithVersion(claims.UserID, claims.Username, claims.TenantID, claims.Roles, claims.AuthVersion)
}

func (s *JWTService) AccessTTL() time.Duration {
	return s.accessTTL
}
