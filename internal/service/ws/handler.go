package ws

import (
	"net/http"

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
	hub    *Hub
	jwtSvc *auth.JWTService
}

func NewWSHandler(hub *Hub, jwtSvc *auth.JWTService) *WSHandler {
	return &WSHandler{
		hub:    hub,
		jwtSvc: jwtSvc,
	}
}

func (h *WSHandler) ServeWS(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		tokenStr := r.URL.Query().Get("token")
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
