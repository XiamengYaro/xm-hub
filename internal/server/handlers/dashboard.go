package handlers

import (
	"encoding/json"
	"net/http"

	"xm-hub/internal/model"
)

type DashboardHandler struct {
	deps *Deps
}

func NewDashboardHandler(deps *Deps) *DashboardHandler {
	return &DashboardHandler{deps: deps}
}

func (h *DashboardHandler) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	workspaces, err := h.deps.Store.ListWorkspaces(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	groups, err := h.deps.Store.ListGroups(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	services, err := h.deps.Store.ListServices(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	hosts, err := h.deps.Store.ListHosts(ctx)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	hosts = h.deps.Hub.EnrichHosts(hosts)

	appearance := model.DefaultAppearanceSettings()
	if raw, err := h.deps.Store.GetSetting(ctx, "appearance"); err == nil {
		_ = json.Unmarshal(raw, &appearance)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"workspaces": workspaces,
		"groups":     groups,
		"services":   services,
		"probes":     h.deps.Hub.GetAllProbes(),
		"hosts":      hosts,
		"appearance": appearance,
	})
}
