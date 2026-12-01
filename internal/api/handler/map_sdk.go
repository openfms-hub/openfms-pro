package handler

import (
	"errors"
	"time"

	"github.com/openfms-hub/open-fms/internal/service/repository"
)

// AmapProxyPathPrefix is where the AMap SDK proxy is served. AMap's security mode requires the
// first path segment of serviceHost to be exactly "_AMapService" (the SDK alerts on localhost
// otherwise), so the proxy lives at the site root rather than under /api.
const AmapProxyPathPrefix = "/_AMapService/"

// mapSDKResponse is the only place browser-side map keys leave the backend.
// It is built field by field from BrowserCredentials; SecurityCode is never copied.
type mapSDKResponse struct {
	Kind        string     `json:"kind"`
	Key         string     `json:"key"`
	Version     string     `json:"version,omitempty"`
	ServiceHost string     `json:"service_host,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

type mapSettingsResponse struct {
	*repository.MapSettings
	SDK *mapSDKResponse `json:"sdk,omitempty"`
}

func mapSDKKind(provider string) string {
	switch provider {
	case "amap":
		return "amap_js"
	case "baidu":
		return "bmapgl"
	case "google":
		return "google_maps_js"
	default:
		return ""
	}
}

// isMapCredentialUnavailable reports errors that simply mean "no SDK config for this tenant".
func isMapCredentialUnavailable(err error) bool {
	return errors.Is(err, repository.ErrMapProviderCredentialRequired) ||
		errors.Is(err, repository.ErrMapProviderDisabled) ||
		errors.Is(err, repository.ErrNotFound) ||
		errors.Is(err, repository.ErrInvalidArgument)
}

func newMapSDKResponse(provider string, creds repository.BrowserCredentials, proxyToken string, expires time.Time) *mapSDKResponse {
	sdk := &mapSDKResponse{Kind: mapSDKKind(provider), Key: creds.Key}
	if provider == "amap" {
		sdk.Version = "2.0"
		if proxyToken != "" {
			sdk.ServiceHost = AmapProxyPathPrefix + proxyToken
			exp := expires
			sdk.ExpiresAt = &exp
		}
	}
	return sdk
}
