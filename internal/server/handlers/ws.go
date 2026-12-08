package handlers

import (
	"net/http"
	"strings"

	"github.com/gorilla/websocket"

	"xm-hub/internal/auth"
)

type WSHandler struct {
	deps     *Deps
	upgrader websocket.Upgrader
}

func NewWSHandler(deps *Deps) *WSHandler {
	return &WSHandler{
		deps: deps,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  4096,
			WriteBufferSize: 4096,
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
	}
}

// ClientWS handles authenticated browser live telemetry WebSocket connections.
func (h *WSHandler) ClientWS(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	h.deps.Hub.ServeClientWS(conn)
}

// AgentWS authenticates remote xmhub agents via Bearer token and connects them to Hub.
func (h *WSHandler) AgentWS(w http.ResponseWriter, r *http.Request) {
	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	if !strings.HasPrefix(authHeader, "Bearer ") {
		writeError(w, http.StatusUnauthorized, "missing bearer token")
		return
	}
	rawToken := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	if rawToken == "" {
		writeError(w, http.StatusUnauthorized, "empty bearer token")
		return
	}

	host, err := h.deps.Store.GetHostByTokenHash(r.Context(), auth.HashToken(rawToken))
	if err != nil || host.Type != "agent" {
		writeError(w, http.StatusUnauthorized, "invalid agent token")
		return
	}

	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	h.deps.Hub.ServeAgentWS(r.Context(), host.ID, conn)
}
