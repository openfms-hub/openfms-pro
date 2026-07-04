package auth

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	apimiddleware "github.com/openfms-hub/open-fms/internal/api/middleware"
)

type AuthHandler struct {
	authSvc *AuthService
	msgs    *MessageStore
}

func NewAuthHandler(authSvc *AuthService, msgs *MessageStore) *AuthHandler {
	return &AuthHandler{
		authSvc: authSvc,
		msgs:    msgs,
	}
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *AuthHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, r, http.StatusBadRequest, "common.bad_request")
		return
	}

	if req.Username == "" || req.Password == "" {
		h.writeError(w, r, http.StatusBadRequest, "common.bad_request")
		return
	}

	resp, err := h.authSvc.Login(r.Context(), req.Username, req.Password)
	if err != nil {
		slog.Error("login failed", "username", req.Username, "error", err, "errorType", fmt.Sprintf("%T", err))
		if errors.Is(err, ErrInvalidCredentials) {
			h.writeError(w, r, http.StatusUnauthorized, "auth.invalid_credentials")
			return
		}
		h.writeError(w, r, http.StatusInternalServerError, "common.internal_error")
		return
	}

	writeSuccess(w, r, http.StatusOK, resp)
}

func (h *AuthHandler) RefreshHandler(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, r, http.StatusBadRequest, "common.bad_request")
		return
	}

	if req.RefreshToken == "" {
		h.writeError(w, r, http.StatusBadRequest, "common.bad_request")
		return
	}

	resp, err := h.authSvc.Refresh(r.Context(), req.RefreshToken)
	if err != nil {
		if errors.Is(err, ErrInvalidToken) {
			h.writeError(w, r, http.StatusUnauthorized, "auth.token_invalid")
			return
		}
		h.writeError(w, r, http.StatusInternalServerError, "common.internal_error")
		return
	}

	writeSuccess(w, r, http.StatusOK, resp)
}

func (h *AuthHandler) MeHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := ClaimsFromContext(r.Context())
	if !ok {
		h.writeError(w, r, http.StatusUnauthorized, "common.unauthorized")
		return
	}

	roles := claims.Roles
	if roles == nil {
		roles = []string{}
	}

	info := UserInfo{
		ID:       claims.UserID,
		Username: claims.Username,
		Roles:    roles,
	}

	writeSuccess(w, r, http.StatusOK, info)
}

func (h *AuthHandler) writeError(w http.ResponseWriter, r *http.Request, status int, code string) {
	lang := LangFromHeader(r.Header.Get("Accept-Language"))
	message := h.msgs.Get(lang, code)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
		"request_id": apimiddleware.RequestIDFromContext(r.Context()),
	})
}

func writeSuccess(w http.ResponseWriter, r *http.Request, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{
		"data":       data,
		"request_id": apimiddleware.RequestIDFromContext(r.Context()),
	})
}
