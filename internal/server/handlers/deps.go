package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gorilla/websocket"

	"xm-hub/internal/auth"
	"xm-hub/internal/db"
	"xm-hub/internal/model"
	"xm-hub/internal/protocol"
	"xm-hub/internal/server/assets"
	"xm-hub/internal/server/backup"
	"xm-hub/internal/server/frp"
	"xm-hub/internal/server/notify"
	"xm-hub/internal/server/weather"
)

type HubInterface interface {
	ServeClientWS(conn *websocket.Conn)
	ServeAgentWS(ctx context.Context, hostID string, conn *websocket.Conn)
	EnrichHosts(hosts []model.Host) []model.Host
	GetAllProbes() map[string]protocol.ProbeResult
	GetLiveContainers(hostID string) (protocol.DockerSnapshot, bool)
	ExecuteDockerCommand(ctx context.Context, hostID, containerID, action string) (protocol.CommandResult, error)
	ExecuteDockerLogs(ctx context.Context, hostID, containerID string, tail int) (protocol.DockerLogsResp, error)
	ExecuteDockerStats(ctx context.Context, hostID string) (protocol.DockerStatsResp, error)
	ExecuteLocalHTTP(ctx context.Context, hostID string, req protocol.LocalHTTPReq) (protocol.LocalHTTPResp, error)
	DisconnectAgent(hostID string)
}

type ProberInterface interface {
	ProbeServiceAsync(svc model.Service)
}

type Deps struct {
	Store    *db.Store
	Hub      HubInterface
	Prober   ProberInterface
	Assets   *assets.Manager
	Backup   *backup.Manager
	FRP      *frp.Manager
	Weather  *weather.Service
	Alerts   *notify.Engine
	Limiter  *auth.RateLimiter
	AuthMode string
	Version  string
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func readJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 2<<20))
	return dec.Decode(dst)
}

func handleStoreErr(w http.ResponseWriter, err error) {
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	writeError(w, http.StatusInternalServerError, err.Error())
}
