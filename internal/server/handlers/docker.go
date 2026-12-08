package handlers

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"xm-hub/internal/protocol"
)

type DockerHandler struct {
	deps *Deps
}

func NewDockerHandler(deps *Deps) *DockerHandler {
	return &DockerHandler{deps: deps}
}

func (h *DockerHandler) ListContainers(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	host, err := h.deps.Store.GetHost(r.Context(), id)
	if err != nil {
		handleStoreErr(w, err)
		return
	}

	snap, ok := h.deps.Hub.GetLiveContainers(id)
	if !ok {
		snap = protocol.DockerSnapshot{
			HostID:         id,
			DockerEnabled:  host.DockerEnabled,
			DockerReadonly: host.DockerReadonly,
			Containers:     []protocol.ContainerInfo{},
		}
	}

	services, err := h.deps.Store.ListServices(r.Context())
	if err == nil {
		adoptedByContainer := make(map[string]string)
		for _, svc := range services {
			if svc.HostID != nil && *svc.HostID == id && svc.ContainerName != nil && *svc.ContainerName != "" {
				adoptedByContainer[*svc.ContainerName] = svc.ID
			}
		}
		enriched := make([]protocol.ContainerInfo, len(snap.Containers))
		copy(enriched, snap.Containers)
		for i := range enriched {
			if sid, found := adoptedByContainer[enriched[i].Name]; found {
				enriched[i].AdoptedServiceID = sid
			}
		}
		snap.Containers = enriched
	}

	writeJSON(w, http.StatusOK, snap)
}

func (h *DockerHandler) ContainerAction(w http.ResponseWriter, r *http.Request) {
	hostID := chi.URLParam(r, "id")
	cid := chi.URLParam(r, "cid")
	action := chi.URLParam(r, "action")

	switch action {
	case "start", "stop", "restart":
	default:
		writeError(w, http.StatusBadRequest, "unsupported action: must be start, stop, or restart")
		return
	}

	if _, err := h.deps.Store.GetHost(r.Context(), hostID); err != nil {
		handleStoreErr(w, err)
		return
	}

	res, err := h.deps.Hub.ExecuteDockerCommand(r.Context(), hostID, cid, action)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	if !res.OK {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error":  res.Error,
			"result": res,
		})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *DockerHandler) ContainerLogs(w http.ResponseWriter, r *http.Request) {
	hostID := chi.URLParam(r, "id")
	cid := chi.URLParam(r, "cid")
	if _, err := h.deps.Store.GetHost(r.Context(), hostID); err != nil {
		handleStoreErr(w, err)
		return
	}
	tail := 200
	if raw := r.URL.Query().Get("tail"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 2000 {
			tail = n
		}
	}
	resp, err := h.deps.Hub.ExecuteDockerLogs(r.Context(), hostID, cid, tail)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *DockerHandler) ContainerStats(w http.ResponseWriter, r *http.Request) {
	hostID := chi.URLParam(r, "id")
	if _, err := h.deps.Store.GetHost(r.Context(), hostID); err != nil {
		handleStoreErr(w, err)
		return
	}
	resp, err := h.deps.Hub.ExecuteDockerStats(r.Context(), hostID)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}
