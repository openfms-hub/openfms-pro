package ws

import (
	"net/http"
	"strings"

	"github.com/gorilla/websocket"
	"github.com/openfms-hub/open-fms/internal/service/auth"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type WSHandler struct {
	hub       *Hub
	jwtSvc    *auth.JWTService
	validator auth.AccountStateValidator
}

func NewWSHandler(hub *Hub, jwtSvc *auth.JWTService, validators ...auth.AccountStateValidator) *WSHandler {
	h := &WSHandler{
		hub:    hub,
		jwtSvc: jwtSvc,
	}
	if len(validators) > 0 {
		h.validator = validators[0]
	}
	return h
}

func (h *WSHandler) ServeWS(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		// Browsers cannot set an Authorization header on a WebSocket handshake, so
		// the route is not behind AuthMiddleware; accept either form here.
		tokenStr := bearerToken(r)
		if tokenStr == "" {
			tokenStr = r.URL.Query().Get("token")
		}
		if tokenStr == "" {
			http.Error(w, "missing token", http.StatusUnauthorized)
			return
		}
		c, err := h.jwtSvc.ValidateToken(tokenStr)
		if err != nil {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}
		claims = c
	}
	if claims.TokenType != auth.AccessTokenType {
		http.Error(w, "invalid token type", http.StatusUnauthorized)
		return
	}
	if h.validator != nil {
		if err := h.validator.ValidateAccountState(r.Context(), claims); err != nil {
			http.Error(w, "revoked token", http.StatusUnauthorized)
			return
		}
	}

	if claims.UserID == "" {
		http.Error(w, "invalid token: missing user_id", http.StatusUnauthorized)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	client := newClient(conn, claims.UserID, claims.TenantID, h.hub)
	h.hub.Register(client)

	go client.writePump()
	go client.readPump()
}

func bearerToken(r *http.Request) string {
	parts := strings.SplitN(r.Header.Get("Authorization"), " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}
