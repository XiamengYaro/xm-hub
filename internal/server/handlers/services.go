package handlers

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"xm-hub/internal/model"
)

type ServiceHandler struct {
	deps *Deps
}

func NewServiceHandler(deps *Deps) *ServiceHandler {
	return &ServiceHandler{deps: deps}
}

func (h *ServiceHandler) List(w http.ResponseWriter, r *http.Request) {
	list, err := h.deps.Store.ListServices(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *ServiceHandler) Create(w http.ResponseWriter, r *http.Request) {
	var svc model.Service
	if err := readJSON(r, &svc); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	svc.ID = ""
	svc.Name = strings.TrimSpace(svc.Name)
	if svc.Name == "" || strings.TrimSpace(svc.GroupID) == "" {
		writeError(w, http.StatusBadRequest, "group_id and name are required")
		return
	}
	if svc.HostID != nil && strings.TrimSpace(*svc.HostID) == "" {
		svc.HostID = nil
	}
	if svc.ContainerName != nil && strings.TrimSpace(*svc.ContainerName) == "" {
		svc.ContainerName = nil
	}

	created, err := h.deps.Store.CreateService(r.Context(), svc)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.deps.Prober.ProbeServiceAsync(created)
	writeJSON(w, http.StatusCreated, created)
}

func (h *ServiceHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var svc model.Service
	if err := readJSON(r, &svc); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	svc.ID = id
	svc.Name = strings.TrimSpace(svc.Name)
	if svc.Name == "" || strings.TrimSpace(svc.GroupID) == "" {
		writeError(w, http.StatusBadRequest, "group_id and name are required")
		return
	}
	if svc.HostID != nil && strings.TrimSpace(*svc.HostID) == "" {
		svc.HostID = nil
	}
	if svc.ContainerName != nil && strings.TrimSpace(*svc.ContainerName) == "" {
		svc.ContainerName = nil
	}

	updated, err := h.deps.Store.UpdateService(r.Context(), svc)
	if err != nil {
		handleStoreErr(w, err)
		return
	}
	h.deps.Prober.ProbeServiceAsync(updated)
	writeJSON(w, http.StatusOK, updated)
}

func (h *ServiceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.deps.Store.DeleteService(r.Context(), id); err != nil {
		handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

type reorderReq struct {
	Items []model.ReorderItem `json:"items"`
}

func (h *ServiceHandler) Reorder(w http.ResponseWriter, r *http.Request) {
	var req reorderReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.deps.Store.ReorderServices(r.Context(), req.Items); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
