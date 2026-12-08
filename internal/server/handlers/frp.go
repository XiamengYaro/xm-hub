package handlers

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"xm-hub/internal/server/frp"
)

type FRPHandler struct {
	deps *Deps
}

func NewFRPHandler(deps *Deps) *FRPHandler {
	return &FRPHandler{deps: deps}
}

func (h *FRPHandler) ensureReady(w http.ResponseWriter) bool {
	if h.deps.FRP == nil {
		writeError(w, http.StatusServiceUnavailable, "frp manager is not initialized")
		return false
	}
	return true
}

func handleFRPErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, frp.ErrProtected):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, frp.ErrValidation):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, frp.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	default:
		writeError(w, http.StatusBadGateway, err.Error())
	}
}

func (h *FRPHandler) Overview(w http.ResponseWriter, r *http.Request) {
	if !h.ensureReady(w) {
		return
	}
	ov, err := h.deps.FRP.GetOverview(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, ov)
}

func (h *FRPHandler) GetConfig(w http.ResponseWriter, r *http.Request) {
	if !h.ensureReady(w) {
		return
	}
	cfg, err := h.deps.FRP.GetPublicConfig(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (h *FRPHandler) SaveConfig(w http.ResponseWriter, r *http.Request) {
	if !h.ensureReady(w) {
		return
	}
	var req frp.FRPConfigUpdate
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	saved, err := h.deps.FRP.SaveConfig(r.Context(), req)
	if err != nil {
		handleFRPErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (h *FRPHandler) TestConnection(w http.ResponseWriter, r *http.Request) {
	if !h.ensureReady(w) {
		return
	}
	var req frp.FRPConfigUpdate
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	res := h.deps.FRP.TestConnection(r.Context(), req)
	writeJSON(w, http.StatusOK, res)
}

func (h *FRPHandler) CreateProxy(w http.ResponseWriter, r *http.Request) {
	if !h.ensureReady(w) {
		return
	}
	var req frp.ProxyInput
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.deps.FRP.CreateProxy(r.Context(), req); err != nil {
		handleFRPErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]bool{"ok": true})
}

func (h *FRPHandler) UpdateProxy(w http.ResponseWriter, r *http.Request) {
	if !h.ensureReady(w) {
		return
	}
	name := chi.URLParam(r, "name")
	var req frp.ProxyInput
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.deps.FRP.UpdateProxy(r.Context(), name, req); err != nil {
		handleFRPErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *FRPHandler) DeleteProxy(w http.ResponseWriter, r *http.Request) {
	if !h.ensureReady(w) {
		return
	}
	name := chi.URLParam(r, "name")
	if err := h.deps.FRP.DeleteProxy(r.Context(), name); err != nil {
		handleFRPErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *FRPHandler) Traffic(w http.ResponseWriter, r *http.Request) {
	if !h.ensureReady(w) {
		return
	}
	name := chi.URLParam(r, "name")
	res, err := h.deps.FRP.GetTraffic(r.Context(), name)
	if err != nil {
		handleFRPErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *FRPHandler) ClearOffline(w http.ResponseWriter, r *http.Request) {
	if !h.ensureReady(w) {
		return
	}
	if err := h.deps.FRP.ClearOffline(r.Context()); err != nil {
		handleFRPErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *FRPHandler) ListSnapshots(w http.ResponseWriter, r *http.Request) {
	if !h.ensureReady(w) {
		return
	}
	snaps, err := h.deps.FRP.ListSnapshots(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, snaps)
}

func (h *FRPHandler) CreateSnapshot(w http.ResponseWriter, r *http.Request) {
	if !h.ensureReady(w) {
		return
	}
	snap, err := h.deps.FRP.CreateSnapshot(r.Context())
	if err != nil {
		handleFRPErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, snap)
}

func (h *FRPHandler) RestoreSnapshot(w http.ResponseWriter, r *http.Request) {
	if !h.ensureReady(w) {
		return
	}
	filename := chi.URLParam(r, "filename")
	res, err := h.deps.FRP.RestoreSnapshot(r.Context(), filename)
	if err != nil {
		handleFRPErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
