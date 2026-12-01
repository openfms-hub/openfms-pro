package handler

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type proxyFixture struct {
	h        *MapProxyHandler
	router   http.Handler
	signer   *auth.MapProxyTokenSigner
	repo     *fakeMapSettingsRepository
	tenantID uuid.UUID
	hits     *atomic.Int32
	gotReq   *http.Request
}

func newProxyFixture(t *testing.T) *proxyFixture {
	t.Helper()
	f := &proxyFixture{tenantID: uuid.New(), hits: &atomic.Int32{}}
	f.signer = auth.NewJWTService("test-secret").MapProxyTokenSigner()
	f.repo = &fakeMapSettingsRepository{
		credentials: repository.BrowserCredentials{Key: "BROWSER-KEY", SecurityCode: "SECRET-JSCODE", Source: "tenant"},
	}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.hits.Add(1)
		f.gotReq = r
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"1"}`))
	}))
	t.Cleanup(upstream.Close)

	f.h = NewMapProxyHandler(&repository.Repositories{MapSettings: f.repo}, f.signer)
	f.h.upstream, _ = url.Parse(upstream.URL)
	r := chi.NewRouter()
	r.Get("/api/map-proxy/amap/{token}/*", f.h.ServeAmap)
	f.router = r
	return f
}

func (f *proxyFixture) do(method, token, path string, header map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/api/map-proxy/amap/"+token+path, nil)
	for k, v := range header {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	f.router.ServeHTTP(rec, req)
	return rec
}

func (f *proxyFixture) token() string {
	token, _ := f.signer.Issue(f.tenantID.String(), "amap")
	return token
}

func TestMapProxyForwardsWithJSCodeAndStripsClientCredentials(t *testing.T) {
	f := newProxyFixture(t)
	rec := f.do(http.MethodGet, f.token(), "/v3/place/text?key=BROWSER-KEY&keywords=depot&jscode=CLIENT-FORGED",
		map[string]string{"Authorization": "Bearer login", "Cookie": "sid=1", "Referer": "http://x", "Accept": "application/json"})
	if rec.Code != http.StatusOK || rec.Body.String() != `{"status":"1"}` {
		t.Fatalf("unexpected response %d %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected headers %v", rec.Header())
	}
	if strings.Contains(rec.Body.String(), "SECRET-JSCODE") || strings.Contains(rec.Header().Get("Location"), "SECRET-JSCODE") {
		t.Fatalf("security code leaked to the client")
	}
	got := f.gotReq
	if got == nil || got.URL.Path != "/v3/place/text" {
		t.Fatalf("unexpected upstream request %#v", got)
	}
	q := got.URL.Query()
	if q.Get("jscode") != "SECRET-JSCODE" || len(q["jscode"]) != 1 {
		t.Fatalf("jscode must be the tenant's code exactly once, got %v", q["jscode"])
	}
	if q.Get("key") != "BROWSER-KEY" || q.Get("keywords") != "depot" {
		t.Fatalf("other query params must be forwarded, got %v", q)
	}
	for _, name := range []string{"Authorization", "Cookie", "Referer"} {
		if got.Header.Get(name) != "" {
			t.Fatalf("%s must not be forwarded", name)
		}
	}
	if f.repo.gotTenantID != f.tenantID || len(f.repo.credentialCalls) != 1 || f.repo.credentialCalls[0] != "amap" {
		t.Fatalf("expected one amap lookup for the token's tenant, got %v", f.repo.credentialCalls)
	}
}

func TestMapProxyRejectsBadTokensWithoutTouchingUpstreamOrDB(t *testing.T) {
	f := newProxyFixture(t)
	other := auth.NewJWTService("other-secret").MapProxyTokenSigner()
	foreign, _ := other.Issue(f.tenantID.String(), "amap")
	wrongProvider, _ := f.signer.Issue(f.tenantID.String(), "baidu")
	badTenant, _ := f.signer.Issue("not-a-uuid", "amap")
	for name, token := range map[string]string{"garbage": "abc", "foreign secret": foreign, "wrong provider": wrongProvider, "bad tenant": badTenant} {
		rec := f.do(http.MethodGet, token, "/v3/place/text", nil)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s: expected 403, got %d", name, rec.Code)
		}
	}
	if f.hits.Load() != 0 || len(f.repo.credentialCalls) != 0 {
		t.Fatalf("rejected tokens must not reach upstream or the database")
	}
}

func TestMapProxyRejectsPathsOutsideAllowList(t *testing.T) {
	f := newProxyFixture(t)
	for _, p := range []string{"/v1/secret", "/v3/place/../../admin", "/v3/place/%2e%2e/%2e%2e/admin", "/v3//place/text", "/", "/v4/map/styles/extra"} {
		if rec := f.do(http.MethodGet, f.token(), p, nil); rec.Code != http.StatusForbidden {
			t.Fatalf("%s: expected 403, got %d", p, rec.Code)
		}
	}
	if f.hits.Load() != 0 {
		t.Fatalf("rejected paths must not reach upstream")
	}
	if rec := f.do(http.MethodGet, f.token(), "/v4/map/styles?key=k", nil); rec.Code != http.StatusOK {
		t.Fatalf("styles path should be allowed, got %d", rec.Code)
	}
}

func TestMapProxyOnlyAllowsGET(t *testing.T) {
	f := newProxyFixture(t)
	for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		if rec := f.do(m, f.token(), "/v3/place/text", nil); rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s: expected 405, got %d", m, rec.Code)
		}
	}
	if f.hits.Load() != 0 {
		t.Fatalf("non-GET must not reach upstream")
	}
}

func TestMapProxyCredentialStates(t *testing.T) {
	for name, err := range map[string]error{"missing": repository.ErrMapProviderCredentialRequired, "disabled": repository.ErrMapProviderDisabled} {
		f := newProxyFixture(t)
		f.repo.credentialsErr = err
		if rec := f.do(http.MethodGet, f.token(), "/v3/place/text", nil); rec.Code != http.StatusForbidden {
			t.Fatalf("%s: expected 403, got %d", name, rec.Code)
		}
		if f.hits.Load() != 0 {
			t.Fatalf("%s: must not reach upstream", name)
		}
	}

	f := newProxyFixture(t)
	f.repo.credentials.SecurityCode = ""
	if rec := f.do(http.MethodGet, f.token(), "/v3/place/text", nil); rec.Code != http.StatusForbidden || f.hits.Load() != 0 {
		t.Fatalf("empty security code must be rejected, got %d", rec.Code)
	}

	f = newProxyFixture(t)
	f.repo.credentialsErr = http.ErrAbortHandler
	if rec := f.do(http.MethodGet, f.token(), "/v3/place/text", nil); rec.Code != http.StatusInternalServerError {
		t.Fatalf("lookup failure should be 500, got %d", rec.Code)
	}
}

func TestMapProxyRateLimitsPerTenant(t *testing.T) {
	f := newProxyFixture(t)
	now := time.Unix(1_700_000_000, 0)
	f.h.limiter = newTenantLimiter(1, 2)
	f.h.limiter.now = func() time.Time { return now }

	for i := 0; i < 2; i++ {
		if rec := f.do(http.MethodGet, f.token(), "/v3/place/text", nil); rec.Code != http.StatusOK {
			t.Fatalf("request %d within burst should pass, got %d", i, rec.Code)
		}
	}
	rec := f.do(http.MethodGet, f.token(), "/v3/place/text", nil)
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("expected 429 with Retry-After, got %d", rec.Code)
	}

	// A different tenant has its own bucket.
	other, _ := f.signer.Issue(uuid.NewString(), "amap")
	if rec := f.do(http.MethodGet, other, "/v3/place/text", nil); rec.Code != http.StatusOK {
		t.Fatalf("other tenant should not be limited, got %d", rec.Code)
	}

	now = now.Add(2 * time.Second)
	if rec := f.do(http.MethodGet, f.token(), "/v3/place/text", nil); rec.Code != http.StatusOK {
		t.Fatalf("tokens should refill over time, got %d", rec.Code)
	}
}

func TestMapProxyUpstreamFailureDoesNotLeakJSCode(t *testing.T) {
	f := newProxyFixture(t)
	f.h.upstream, _ = url.Parse("http://127.0.0.1:1") // nothing listens here
	rec := f.do(http.MethodGet, f.token(), "/v3/place/text", nil)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "SECRET-JSCODE") {
		t.Fatalf("security code must not appear in error responses: %s", rec.Body.String())
	}
}

func TestMapProxyDoesNotFollowRedirects(t *testing.T) {
	f := newProxyFixture(t)
	var followed atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { followed.Add(1) }))
	t.Cleanup(target.Close)
	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/?"+r.URL.RawQuery, http.StatusFound)
	}))
	t.Cleanup(redirector.Close)
	f.h.upstream, _ = url.Parse(redirector.URL)

	rec := f.do(http.MethodGet, f.token(), "/v3/place/text", nil)
	if followed.Load() != 0 {
		t.Fatalf("redirect must not be followed (it would carry jscode to another host)")
	}
	if rec.Code != http.StatusFound {
		t.Fatalf("redirect status should pass through, got %d", rec.Code)
	}
}
