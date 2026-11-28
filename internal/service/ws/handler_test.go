package ws

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/openfms-hub/open-fms/internal/service/auth"
)

type stubValidator struct{ err error }

func (v stubValidator) ValidateAccountState(context.Context, *auth.Claims) error { return v.err }

func newWSTestServer(t *testing.T, validator auth.AccountStateValidator) (*httptest.Server, *auth.JWTService) {
	t.Helper()
	jwtSvc := auth.NewJWTService("ws-test-secret")
	h := NewWSHandler(NewHub(nil), jwtSvc, validator)
	srv := httptest.NewServer(http.HandlerFunc(h.ServeWS))
	t.Cleanup(srv.Close)
	return srv, jwtSvc
}

func dialWS(t *testing.T, srv *httptest.Server, query string, header http.Header) (*http.Response, error) {
	t.Helper()
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/api/ws" + query
	conn, resp, err := websocket.DefaultDialer.Dial(url, header)
	if conn != nil {
		_ = conn.Close()
	}
	return resp, err
}

func TestServeWSAcceptsQueryToken(t *testing.T) {
	srv, jwtSvc := newWSTestServer(t, stubValidator{})
	token, _ := jwtSvc.GenerateAccessToken("user-1", "u", "tenant-1", []string{"user"})
	resp, err := dialWS(t, srv, "?token="+token, nil)
	if err != nil {
		t.Fatalf("expected upgrade with query token, got %v", err)
	}
	if resp.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("expected 101, got %d", resp.StatusCode)
	}
}

func TestServeWSAcceptsAuthorizationHeader(t *testing.T) {
	srv, jwtSvc := newWSTestServer(t, stubValidator{})
	token, _ := jwtSvc.GenerateAccessToken("user-1", "u", "tenant-1", []string{"user"})
	resp, err := dialWS(t, srv, "", http.Header{"Authorization": []string{"Bearer " + token}})
	if err != nil {
		t.Fatalf("expected upgrade with Authorization header, got %v", err)
	}
	if resp.StatusCode != http.StatusSwitchingProtocols {
		t.Fatalf("expected 101, got %d", resp.StatusCode)
	}
}

func TestServeWSRejectsBadCredentials(t *testing.T) {
	srv, jwtSvc := newWSTestServer(t, stubValidator{})
	refresh, _ := jwtSvc.GenerateRefreshToken("user-1", "u", "tenant-1")
	tests := []struct {
		name   string
		query  string
		header http.Header
	}{
		{name: "no token"},
		{name: "garbage query token", query: "?token=not-a-jwt"},
		{name: "refresh token is not an access token", query: "?token=" + refresh},
		{name: "malformed authorization header", header: http.Header{"Authorization": []string{"Basic abc"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp, err := dialWS(t, srv, tt.query, tt.header)
			if err == nil {
				t.Fatal("expected handshake to fail")
			}
			if resp == nil || resp.StatusCode != http.StatusUnauthorized {
				t.Fatalf("expected 401, got %#v (err=%v)", resp, err)
			}
		})
	}
}

func TestServeWSRejectsRevokedAccount(t *testing.T) {
	srv, jwtSvc := newWSTestServer(t, stubValidator{err: errors.New("revoked")})
	token, _ := jwtSvc.GenerateAccessToken("user-1", "u", "tenant-1", []string{"user"})
	resp, err := dialWS(t, srv, "?token="+token, nil)
	if err == nil {
		t.Fatal("expected handshake to fail for revoked account")
	}
	if resp == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %#v", resp)
	}
}
