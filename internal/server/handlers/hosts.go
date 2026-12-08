package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"xm-hub/internal/auth"
	"xm-hub/internal/model"
)

type HostHandler struct {
	deps *Deps
}

func NewHostHandler(deps *Deps) *HostHandler {
	return &HostHandler{deps: deps}
}

type hostReq struct {
	Name  string `json:"name"`
	Type  string `json:"type"` // agent | probe_only
	LanIP string `json:"lan_ip"`
}

func (h *HostHandler) List(w http.ResponseWriter, r *http.Request) {
	hosts, err := h.deps.Store.ListHosts(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, h.deps.Hub.EnrichHosts(hosts))
}

func (h *HostHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req hostReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	hostType := strings.TrimSpace(req.Type)
	if hostType == "" {
		hostType = "agent"
	}
	if hostType != "agent" && hostType != "probe_only" {
		writeError(w, http.StatusBadRequest, "type must be agent or probe_only")
		return
	}

	var rawToken, tokenHash string
	if hostType == "agent" {
		var err error
		rawToken, err = auth.GenerateToken()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		tokenHash = auth.HashToken(rawToken)
	}

	created, err := h.deps.Store.CreateHost(r.Context(), model.Host{
		Name:      name,
		Type:      hostType,
		LanIP:     strings.TrimSpace(req.LanIP),
		TokenHash: tokenHash,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	resp := map[string]any{
		"host": created,
	}
	if rawToken != "" {
		resp["token"] = rawToken
		resp["install_commands"] = buildInstallCommands(r, rawToken)
	}
	writeJSON(w, http.StatusCreated, resp)
}

func (h *HostHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req hostReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	updated, err := h.deps.Store.UpdateHost(r.Context(), id, name, strings.TrimSpace(req.LanIP))
	if err != nil {
		handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *HostHandler) RotateToken(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	rawToken, err := auth.GenerateToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := h.deps.Store.RotateHostToken(r.Context(), id, auth.HashToken(rawToken)); err != nil {
		handleStoreErr(w, err)
		return
	}
	h.deps.Hub.DisconnectAgent(id)

	writeJSON(w, http.StatusOK, map[string]any{
		"token":            rawToken,
		"install_commands": buildInstallCommands(r, rawToken),
	})
}

func (h *HostHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "local" {
		writeError(w, http.StatusBadRequest, "cannot delete local host")
		return
	}
	h.deps.Hub.DisconnectAgent(id)
	if err := h.deps.Store.DeleteHost(r.Context(), id); err != nil {
		handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *HostHandler) Metrics(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if _, err := h.deps.Store.GetHost(r.Context(), id); err != nil {
		handleStoreErr(w, err)
		return
	}

	dur := time.Hour
	if r.URL.Query().Get("range") == "24h" {
		dur = 24 * time.Hour
	}
	since := time.Now().Add(-dur).Unix()
	samples, err := h.deps.Store.QueryMetricSamples(r.Context(), id, since)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, samples)
}

func buildInstallCommands(r *http.Request, token string) map[string]string {
	scheme := "ws"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "wss"
	}
	host := r.Host
	if host == "" {
		host = "127.0.0.1:8080"
	}
	wsURL := fmt.Sprintf("%s://%s", scheme, host)

	return map[string]string{
		"docker": fmt.Sprintf(
			"docker run -d --name xmhub-agent --restart unless-stopped --network host \\\n  -e XM_SERVER_URL=%s \\\n  -e XM_AGENT_TOKEN=%s \\\n  -v /var/run/docker.sock:/var/run/docker.sock \\\n  -v /proc:/host/proc:ro -v /sys:/host/sys:ro \\\n  xm-hub:latest agent",
			wsURL, token,
		),
		"linux": fmt.Sprintf(
			"./xmhub agent install --server %s --token %s && ./xmhub agent start",
			wsURL, token,
		),
		"macos": fmt.Sprintf(
			"./xmhub agent install --server %s --token %s && ./xmhub agent start",
			wsURL, token,
		),
		"windows": fmt.Sprintf(
			".\\xmhub.exe agent install --server %s --token %s && .\\xmhub.exe agent start",
			wsURL, token,
		),
	}
}
