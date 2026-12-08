package handlers

import (
	"encoding/json"
	"net/http"

	"xm-hub/internal/auth"
	"xm-hub/internal/model"
)

type SystemHandler struct {
	deps *Deps
}

func NewSystemHandler(deps *Deps) *SystemHandler {
	return &SystemHandler{deps: deps}
}

func (h *SystemHandler) Bootstrap(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	initialized, err := h.deps.Store.HasAdmin(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if h.deps.AuthMode == "none" {
		initialized = true
	}

	authenticated, _ := auth.IsRequestAuthenticated(r, h.deps.AuthMode, h.deps.Store)

	appearance := model.DefaultAppearanceSettings()
	if raw, err := h.deps.Store.GetSetting(ctx, "appearance"); err == nil {
		_ = json.Unmarshal(raw, &appearance)
	}

	guest := model.GuestModeSettings{Enabled: false, Title: "XM-Hub"}
	if raw, err := h.deps.Store.GetSetting(ctx, "guest_mode"); err == nil {
		_ = json.Unmarshal(raw, &guest)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"initialized":    initialized,
		"auth_mode":      h.deps.AuthMode,
		"authenticated":  authenticated,
		"version":        h.deps.Version,
		"appearance":     appearance,
		"guest_enabled":  guest.Enabled,
		"guest_title":    guest.Title,
		"safe_mode_hint": "?safe=1",
	})
}

func (h *SystemHandler) GetGuestSettings(w http.ResponseWriter, r *http.Request) {
	guest := model.GuestModeSettings{Enabled: false, Title: "XM-Hub"}
	if raw, err := h.deps.Store.GetSetting(r.Context(), "guest_mode"); err == nil {
		_ = json.Unmarshal(raw, &guest)
	}
	writeJSON(w, http.StatusOK, guest)
}

func (h *SystemHandler) SaveGuestSettings(w http.ResponseWriter, r *http.Request) {
	var body model.GuestModeSettings
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	if body.Title == "" {
		body.Title = "XM-Hub"
	}
	raw, err := json.Marshal(body)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := h.deps.Store.SetSetting(r.Context(), "guest_mode", raw); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, body)
}
