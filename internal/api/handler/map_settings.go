package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type MapSettingsHandler struct {
	repos       *repository.Repositories
	msgs        *auth.MessageStore
	proxySigner *auth.MapProxyTokenSigner
}

func NewMapSettingsHandler(repos *repository.Repositories, msgs *auth.MessageStore) *MapSettingsHandler {
	return &MapSettingsHandler{repos: repos, msgs: msgs}
}

// WithProxyTokenSigner enables the AMap proxy service_host in /map-settings.
func (h *MapSettingsHandler) WithProxyTokenSigner(signer *auth.MapProxyTokenSigner) *MapSettingsHandler {
	h.proxySigner = signer
	return h
}

func (h *MapSettingsHandler) Get(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return
	}

	settings, err := h.repos.MapSettings.Get(r.Context(), tenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to get map settings")
		return
	}
	out := mapSettingsResponse{MapSettings: settings}
	if mapSDKKind(settings.Provider) != "" {
		creds, credErr := h.repos.MapSettings.ResolveBrowserCredentials(r.Context(), tenantID, settings.Provider)
		switch {
		case credErr == nil:
			// The SDK config is available and the client has an adapter for it, so report native
			// rendering. The client still falls back to OSM if the SDK fails to load.
			if kind := repository.MapProviderNativeAdapterKind(settings.Provider); kind != "" && settings.RenderMode == "placeholder" {
				native := *settings
				native.RenderMode = "native"
				native.AdapterKind = kind
				native.RuntimeWarning = ""
				out.MapSettings = &native
			}
			var token string
			var expires time.Time
			if settings.Provider == "amap" && h.proxySigner != nil {
				token, expires = h.proxySigner.Issue(tenantID.String(), "amap")
			}
			out.SDK = newMapSDKResponse(settings.Provider, creds, token, expires)
		case isMapCredentialUnavailable(credErr):
			// No usable SDK config: respond without sdk so the client falls back to OSM.
		default:
			middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to get map settings")
			return
		}
	}
	middleware.JSON(w, http.StatusOK, out)
}

func (h *MapSettingsHandler) ListProviders(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return
	}

	providers, err := h.repos.MapSettings.ListProviders(r.Context(), tenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to list map providers")
		return
	}
	middleware.JSON(w, http.StatusOK, providers)
}

func (h *MapSettingsHandler) SetDefaultProvider(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return
	}
	providerID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid map provider ID")
		return
	}

	settings, err := h.repos.MapSettings.SetDefaultProvider(r.Context(), tenantID, providerID)
	if err != nil {
		if errors.Is(err, repository.ErrMapProviderDisabled) {
			middleware.JSONError(w, http.StatusBadRequest, "map_provider.disabled", "Map provider is disabled")
			return
		}
		if errors.Is(err, repository.ErrMapProviderCredentialRequired) {
			middleware.JSONError(w, http.StatusBadRequest, "map_provider.credential_required", "Map provider credential is required")
			return
		}
		if errors.Is(err, repository.ErrMapProviderNotRenderable) {
			middleware.JSONError(w, http.StatusBadRequest, "map_provider.not_renderable", "Map provider is not renderable")
			return
		}
		if errors.Is(err, repository.ErrMapProviderDefaultLayerMissing) {
			middleware.JSONError(w, http.StatusBadRequest, "map_provider.default_layer_missing", "Map provider default layer is missing")
			return
		}
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Map provider not found")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to set default map provider")
		return
	}
	middleware.JSON(w, http.StatusOK, settings)
}

func (h *MapSettingsHandler) UpdateProviderConfig(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return
	}
	actorID, err := uuid.Parse(claims.UserID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid account ID")
		return
	}
	providerID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid map provider ID")
		return
	}

	var req struct {
		Enabled         bool                   `json:"enabled"`
		PublicConfig    map[string]interface{} `json:"public_config"`
		SecretConfig    map[string]string      `json:"secret_config"`
		ClearSecretKeys []string               `json:"clear_secret_keys"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid request body")
		return
	}
	provider, err := h.repos.MapSettings.UpdateProviderConfig(r.Context(), repository.MapProviderConfigInput{
		TenantID:        tenantID,
		ProviderID:      providerID,
		Enabled:         req.Enabled,
		PublicConfig:    req.PublicConfig,
		SecretConfig:    req.SecretConfig,
		ClearSecretKeys: req.ClearSecretKeys,
		ActorID:         actorID,
	})
	if err != nil {
		if errors.Is(err, repository.ErrMapProviderCredentialRequired) {
			middleware.JSONError(w, http.StatusBadRequest, "map_provider.credential_required", "Map provider credential is required")
			return
		}
		if errors.Is(err, repository.ErrInvalidArgument) {
			middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid map provider config")
			return
		}
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Map provider not found")
			return
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to update map provider config")
		return
	}
	middleware.JSON(w, http.StatusOK, provider)
}
