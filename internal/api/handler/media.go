package handler

import (
	"errors"
	"mime"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/openfms-hub/open-fms/internal/api/middleware"
	"github.com/openfms-hub/open-fms/internal/service/auth"
	mediaservice "github.com/openfms-hub/open-fms/internal/service/media"
	"github.com/openfms-hub/open-fms/internal/service/repository"
)

type MediaHandler struct {
	repos   *repository.Repositories
	msgs    *auth.MessageStore
	preview mediaservice.PreviewResolver
}

func NewMediaHandler(repos *repository.Repositories, msgs *auth.MessageStore, preview mediaservice.PreviewResolver) *MediaHandler {
	return &MediaHandler{repos: repos, msgs: msgs, preview: preview}
}

func (h *MediaHandler) Get(w http.ResponseWriter, r *http.Request) {
	media, ok := h.loadScopedMedia(w, r)
	if !ok {
		return
	}
	middleware.JSON(w, http.StatusOK, newMediaEvidenceResponse(media))
}

func (h *MediaHandler) Preview(w http.ResponseWriter, r *http.Request) {
	media, ok := h.loadScopedMedia(w, r)
	if !ok {
		return
	}
	content, err := h.preview.Resolve(r.Context(), media)
	if err != nil {
		switch {
		case errors.Is(err, mediaservice.ErrPreviewUnavailable):
			middleware.JSONError(w, http.StatusNotFound, "media.preview_unavailable", "Media preview is unavailable")
		case errors.Is(err, mediaservice.ErrPreviewUnsupported):
			middleware.JSONError(w, http.StatusUnsupportedMediaType, "media.preview_unsupported", "Media preview is unsupported")
		default:
			middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load media preview")
		}
		return
	}
	w.Header().Set("Content-Type", content.ContentType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": content.Filename}))
	w.Header().Set("Cache-Control", "private, max-age=300")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(content.Data)
}

func (h *MediaHandler) loadScopedMedia(w http.ResponseWriter, r *http.Request) (*repository.MediaObject, bool) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid tenant ID")
		return nil, false
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		middleware.JSONError(w, http.StatusBadRequest, "common.bad_request", "Invalid media ID")
		return nil, false
	}
	scope, ok := resolveHandlerAccountScope(w, r, h.repos, tenantID, claims.UserID)
	if !ok {
		return nil, false
	}
	media, err := h.repos.Media.GetByIDScoped(r.Context(), id, scope)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			middleware.JSONError(w, http.StatusNotFound, "common.not_found", "Media not found")
			return nil, false
		}
		middleware.JSONError(w, http.StatusInternalServerError, "common.internal_error", "Failed to load media")
		return nil, false
	}
	return media, true
}
