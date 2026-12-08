package handlers

import (
	"encoding/json"
	"net/http"

	"xm-hub/internal/model"
)

type SettingsHandler struct {
	deps *Deps
}

func NewSettingsHandler(deps *Deps) *SettingsHandler {
	return &SettingsHandler{deps: deps}
}

func (h *SettingsHandler) GetAppearance(w http.ResponseWriter, r *http.Request) {
	app := model.DefaultAppearanceSettings()
	if raw, err := h.deps.Store.GetSetting(r.Context(), "appearance"); err == nil {
		_ = json.Unmarshal(raw, &app)
	}
	writeJSON(w, http.StatusOK, app)
}

func (h *SettingsHandler) UpdateAppearance(w http.ResponseWriter, r *http.Request) {
	var app model.AppearanceSettings
	if err := readJSON(r, &app); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	switch app.Skin {
	case "minimal-bento", "pure-clean", "swiss-compact", "liquid-glass", "cyber-ambient":
	default:
		app.Skin = "minimal-bento"
	}
	switch app.Theme {
	case "dark", "light", "auto":
	default:
		app.Theme = "dark"
	}
	switch app.BgType {
	case "skin", "gradient", "image", "slideshow", "video", "shader":
	default:
		app.BgType = "skin"
	}
	if app.BgSlideshowMinutes < 1 {
		app.BgSlideshowMinutes = 5
	} else if app.BgSlideshowMinutes > 1440 {
		app.BgSlideshowMinutes = 1440
	}
	if app.ShaderSpeed < 0.1 {
		app.ShaderSpeed = 1.0
	} else if app.ShaderSpeed > 3.0 {
		app.ShaderSpeed = 3.0
	}
	if app.BgSlideshowURLs == nil {
		app.BgSlideshowURLs = []string{}
	}
	if len(app.ShaderColors) == 0 {
		app.ShaderColors = []string{"#38bdf8", "#6366f1", "#10b981"}
	}
	if app.GlassBlur < 0 {
		app.GlassBlur = 0
	} else if app.GlassBlur > 40 {
		app.GlassBlur = 40
	}
	if app.CardOpacity < 0.1 {
		app.CardOpacity = 0.1
	} else if app.CardOpacity > 1 {
		app.CardOpacity = 1
	}
	if app.ScrimOpacity < 0 {
		app.ScrimOpacity = 0
	} else if app.ScrimOpacity > 0.85 {
		app.ScrimOpacity = 0.85
	}

	b, err := json.Marshal(app)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := h.deps.Store.SetSetting(r.Context(), "appearance", b); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, app)
}
