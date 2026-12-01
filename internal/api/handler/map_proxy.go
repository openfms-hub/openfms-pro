package handler

import (
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

const (
	amapProxyProvider  = "amap"
	amapUpstreamOrigin = "https://restapi.amap.com"
	amapProxyMaxBody   = 8 << 20
	amapProxyTimeout   = 10 * time.Second

	// Per-tenant limits. Tokens are re-issued on every /map-settings call, so the
	// tenant (not the token) is the stable identity to limit on.
	amapProxyRatePerSecond = 30
	amapProxyBurst         = 100
)

// amapProxyAllowedPaths lists the upstream paths the AMap JS API 2.0 SDK is
// expected to call through serviceHost. An entry ending in "/" is a prefix; any
// other entry must match exactly.
//
// UNVERIFIED: this list comes from AMap's documented proxy setup, not from a
// capture of real SDK traffic. Rejected paths are logged so it can be corrected
// once a real key is available.
var amapProxyAllowedPaths = []string{
	"/v4/map/styles",
	"/v3/place/",
	"/v3/geocode/",
	"/v3/config/",
	"/v3/assistant/",
	"/v3/log/",
	"/v3/weather/",
	"/v3/direction/",
	"/v3/bus/",
	"/v3/ip",
}

func amapProxyPathAllowed(p string) bool {
	if p == "" || p[0] != '/' || strings.Contains(p, "//") || strings.Contains(p, "..") || strings.Contains(p, "\\") {
		return false
	}
	// The caller passes the decoded path: a remaining '%' means double encoding,
	// and '?' or '#' would change meaning once the path is rebuilt into a URL.
	for i := 0; i < len(p); i++ {
		if c := p[i]; c < 0x20 || c == 0x7f || c == '%' || c == '?' || c == '#' {
			return false
		}
	}
	for _, allowed := range amapProxyAllowedPaths {
		if strings.HasSuffix(allowed, "/") {
			if strings.HasPrefix(p, allowed) {
				return true
			}
		} else if p == allowed {
			return true
		}
	}
	return false
}

// MapProxyHandler forwards AMap SDK requests and appends the tenant's security
// code (jscode) server-side, so the code never reaches the browser.
type MapProxyHandler struct {
	repos    *repository.Repositories
	signer   *auth.MapProxyTokenSigner
	upstream *url.URL
	client   *http.Client
	limiter  *tenantLimiter
}

func NewMapProxyHandler(repos *repository.Repositories, signer *auth.MapProxyTokenSigner) *MapProxyHandler {
	upstream, _ := url.Parse(amapUpstreamOrigin)
	return &MapProxyHandler{
		repos:    repos,
		signer:   signer,
		upstream: upstream,
		client: &http.Client{
			Timeout: amapProxyTimeout,
			// Never follow redirects: a redirect target could carry jscode elsewhere.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		limiter: newTenantLimiter(amapProxyRatePerSecond, amapProxyBurst),
	}
}

func (h *MapProxyHandler) forbidden(w http.ResponseWriter) {
	middleware.JSONError(w, http.StatusForbidden, "map_proxy.forbidden", "Map proxy request is not allowed")
}

// ServeAmap handles GET /_AMapService/{token}/* (see AmapProxyPathPrefix). It is registered outside
// the login middleware because the SDK cannot send a login token; the signed
// path token identifies the tenant instead.
func (h *MapProxyHandler) ServeAmap(w http.ResponseWriter, r *http.Request) {
	tenant, err := h.signer.Verify(chi.URLParam(r, "token"), amapProxyProvider)
	if err != nil {
		h.forbidden(w)
		return
	}
	tenantID, err := uuid.Parse(tenant)
	if err != nil || tenantID == uuid.Nil {
		h.forbidden(w)
		return
	}

	// chi returns the wildcard still percent-encoded when the request has a RawPath,
	// so decode first and validate the exact path that will be forwarded.
	decoded, decodeErr := url.PathUnescape(chi.URLParam(r, "*"))
	upstreamPath := "/" + decoded
	if decodeErr != nil || !amapProxyPathAllowed(upstreamPath) {
		// Path only: the query string may carry keys and is never logged.
		log.Printf("event=map_proxy_path_rejected tenant=%s path=%q", tenantID, upstreamPath)
		h.forbidden(w)
		return
	}

	if !h.limiter.allow(tenantID.String()) {
		w.Header().Set("Retry-After", "1")
		middleware.JSONError(w, http.StatusTooManyRequests, "map_proxy.rate_limited", "Too many map proxy requests")
		return
	}

	creds, err := h.repos.MapSettings.ResolveBrowserCredentials(r.Context(), tenantID, amapProxyProvider)
	if err != nil {
		if isMapCredentialUnavailable(err) {
			h.forbidden(w)
			return
		}
		log.Printf("event=map_proxy_credentials_error tenant=%s", tenantID)
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Map proxy unavailable")
		return
	}
	if creds.SecurityCode == "" {
		h.forbidden(w)
		return
	}

	query := r.URL.Query()
	query.Set("jscode", creds.SecurityCode) // replaces any client-supplied jscode
	target := *h.upstream
	target.Path = upstreamPath
	target.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, target.String(), nil)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Map proxy unavailable")
		return
	}
	// Only Accept is forwarded: no cookies, login token, Referer or client IP.
	if accept := r.Header.Get("Accept"); accept != "" {
		req.Header.Set("Accept", accept)
	}
	req.Header.Set("User-Agent", "openfms-map-proxy")

	resp, err := h.client.Do(req)
	if err != nil {
		// url.Error embeds the full URL, which includes jscode: log the cause only.
		cause := error(err)
		if ue, ok := err.(*url.Error); ok {
			cause = ue.Err
		}
		log.Printf("event=map_proxy_upstream_error tenant=%s cause=%v", tenantID, cause)
		middleware.JSONError(w, http.StatusBadGateway, "map_proxy.upstream_error", "Map service unavailable")
		return
	}
	defer resp.Body.Close()

	if ct := resp.Header.Get("Content-Type"); ct != "" {
		w.Header().Set("Content-Type", ct)
	}
	// The response depends on the tenant's key, so shared caches must not keep it.
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, io.LimitReader(resp.Body, amapProxyMaxBody))
}

// tenantLimiter is a small in-memory token bucket keyed by tenant. State is per
// Backend process, which is enough as an abuse guard for a single-node deployment.
type tenantLimiter struct {
	mu      sync.Mutex
	rate    float64
	burst   float64
	buckets map[string]*limiterBucket
	now     func() time.Time
}

type limiterBucket struct {
	tokens float64
	last   time.Time
}

const (
	limiterPruneThreshold = 1024
	limiterIdleTTL        = 10 * time.Minute
)

func newTenantLimiter(ratePerSecond, burst float64) *tenantLimiter {
	return &tenantLimiter{rate: ratePerSecond, burst: burst, buckets: map[string]*limiterBucket{}, now: time.Now}
}

func (l *tenantLimiter) allow(key string) bool {
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()
	b, ok := l.buckets[key]
	if !ok {
		if len(l.buckets) >= limiterPruneThreshold {
			for k, v := range l.buckets {
				if now.Sub(v.last) > limiterIdleTTL {
					delete(l.buckets, k)
				}
			}
		}
		b = &limiterBucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	b.tokens = math.Min(l.burst, b.tokens+now.Sub(b.last).Seconds()*l.rate)
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}
