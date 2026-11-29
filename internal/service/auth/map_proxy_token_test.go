package auth

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func newTestMapProxySigner(secret string, now time.Time) *MapProxyTokenSigner {
	s := NewJWTService(secret).MapProxyTokenSigner()
	s.now = func() time.Time { return now }
	return s
}

func TestMapProxyTokenRoundTrip(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	signer := newTestMapProxySigner("secret-a", now)

	token, expires := signer.Issue("tenant-1", "amap")
	if !expires.Equal(now.Add(time.Hour)) {
		t.Fatalf("expected 1h expiry, got %s", expires)
	}
	tenant, err := signer.Verify(token, "amap")
	if err != nil || tenant != "tenant-1" {
		t.Fatalf("expected tenant-1, got %q err=%v", tenant, err)
	}
}

func TestMapProxyTokenRejectsInvalid(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	signer := newTestMapProxySigner("secret-a", now)
	token, _ := signer.Issue("tenant-1", "amap")
	parts := strings.Split(token, ".")

	other := newTestMapProxySigner("secret-b", now)
	later := newTestMapProxySigner("secret-a", now.Add(time.Hour))

	cases := map[string]struct {
		signer   *MapProxyTokenSigner
		token    string
		provider string
	}{
		"wrong provider":      {signer, token, "baidu"},
		"expired at boundary": {later, token, "amap"},
		"different secret":    {other, token, "amap"},
		"tampered payload":    {signer, parts[0] + "x." + parts[1], "amap"},
		"tampered signature":  {signer, parts[0] + "." + parts[1] + "x", "amap"},
		"empty":               {signer, "", "amap"},
		"no signature":        {signer, parts[0], "amap"},
		"three parts":         {signer, token + ".x", "amap"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if tenant, err := tc.signer.Verify(tc.token, tc.provider); !errors.Is(err, ErrInvalidMapProxyToken) || tenant != "" {
				t.Fatalf("expected ErrInvalidMapProxyToken, got tenant=%q err=%v", tenant, err)
			}
		})
	}
}

func TestMapProxyTokenIsNotALoginToken(t *testing.T) {
	jwtSvc := NewJWTService("secret-a")
	token, _ := jwtSvc.MapProxyTokenSigner().Issue("tenant-1", "amap")
	if _, err := jwtSvc.ValidateToken(token); err == nil {
		t.Fatal("a map proxy token must not validate as a JWT")
	}
	login, err := jwtSvc.GenerateAccessToken("u", "n", "tenant-1", nil)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if _, err := jwtSvc.MapProxyTokenSigner().Verify(login, "amap"); err == nil {
		t.Fatal("a login JWT must not verify as a map proxy token")
	}
}
