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

	writeJSON(w, http.StatusOK, map[string]any{
		"initialized":    initialized,
		"auth_mode":      h.deps.AuthMode,
		"authenticated":  authenticated,
		"version":        h.deps.Version,
		"appearance":     appearance,
		"safe_mode_hint": "?safe=1",
	})
}
