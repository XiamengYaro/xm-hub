package handlers

import (
	"net/http"

	"xm-hub/internal/server/notify"
)

type AlertHandler struct {
	deps *Deps
}

func NewAlertHandler(deps *Deps) *AlertHandler {
	return &AlertHandler{deps: deps}
}

func (h *AlertHandler) ensureReady(w http.ResponseWriter) bool {
	if h.deps.Alerts == nil {
		writeError(w, http.StatusServiceUnavailable, "alert engine is not initialized")
		return false
	}
	return true
}

func (h *AlertHandler) GetConfig(w http.ResponseWriter, r *http.Request) {
	if !h.ensureReady(w) {
		return
	}
	cfg, err := h.deps.Alerts.GetPublicConfig(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

func (h *AlertHandler) SaveConfig(w http.ResponseWriter, r *http.Request) {
	if !h.ensureReady(w) {
		return
	}
	var req notify.AlertConfigUpdate
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	saved, err := h.deps.Alerts.SaveConfig(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (h *AlertHandler) Test(w http.ResponseWriter, r *http.Request) {
	if !h.ensureReady(w) {
		return
	}
	var req notify.AlertConfigUpdate
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	res := h.deps.Alerts.TestNotification(r.Context(), req)
	writeJSON(w, http.StatusOK, res)
}

func (h *AlertHandler) Events(w http.ResponseWriter, r *http.Request) {
	events, err := h.deps.Store.ListAlertEvents(r.Context(), 100)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, events)
}
