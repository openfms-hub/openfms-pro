package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

const (
	// mapProxyKeyLabel domain-separates the derived key from JWT signing, so a map
	// proxy token can never be accepted as a login token and vice versa.
	mapProxyKeyLabel     = "openfms/map-proxy/v1"
	mapProxyTokenVersion = 1

	DefaultMapProxyTokenTTL = time.Hour
)

var ErrInvalidMapProxyToken = errors.New("invalid map proxy token")

type mapProxyPayload struct {
	Version  int    `json:"v"`
	TenantID string `json:"t"`
	Provider string `json:"p"`
	Expires  int64  `json:"exp"`
}

// MapProxyTokenSigner issues and verifies short-lived tokens that identify a tenant
// on the map SDK proxy, where the SDK cannot send a login token.
type MapProxyTokenSigner struct {
	key []byte
	ttl time.Duration
	now func() time.Time
}

// MapProxyTokenSigner derives the token key as HMAC-SHA256(JWT_SECRET, label).
// No new secret configuration is introduced.
func (s *JWTService) MapProxyTokenSigner() *MapProxyTokenSigner {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(mapProxyKeyLabel))
	return &MapProxyTokenSigner{key: mac.Sum(nil), ttl: DefaultMapProxyTokenTTL, now: time.Now}
}

func (s *MapProxyTokenSigner) sign(encodedPayload string) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(encodedPayload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// Issue returns a token for the tenant and provider, and its expiry time.
func (s *MapProxyTokenSigner) Issue(tenantID string, provider string) (string, time.Time) {
	expires := s.now().Add(s.ttl)
	raw, _ := json.Marshal(mapProxyPayload{
		Version:  mapProxyTokenVersion,
		TenantID: tenantID,
		Provider: provider,
		Expires:  expires.Unix(),
	})
	encoded := base64.RawURLEncoding.EncodeToString(raw)
	return encoded + "." + s.sign(encoded), expires
}

// Verify checks signature, version, provider and expiry, and returns the tenant ID.
func (s *MapProxyTokenSigner) Verify(token string, provider string) (string, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", ErrInvalidMapProxyToken
	}
	if !hmac.Equal([]byte(s.sign(parts[0])), []byte(parts[1])) {
		return "", ErrInvalidMapProxyToken
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", ErrInvalidMapProxyToken
	}
	var payload mapProxyPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return "", ErrInvalidMapProxyToken
	}
	if payload.Version != mapProxyTokenVersion || payload.Provider != provider || payload.TenantID == "" {
		return "", ErrInvalidMapProxyToken
	}
	if s.now().Unix() >= payload.Expires {
		return "", ErrInvalidMapProxyToken
	}
	return payload.TenantID, nil
}
