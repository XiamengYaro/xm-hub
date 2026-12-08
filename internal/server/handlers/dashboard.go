package handlers

import (
	"encoding/json"
	"net/http"

	"xm-hub/internal/model"
	"xm-hub/internal/protocol"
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

// GuestGet serves a strictly read-only, sanitized dashboard payload when guest_mode is enabled.
func (h *DashboardHandler) GuestGet(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	guest := model.GuestModeSettings{Enabled: false, Title: "XM-Hub"}
	if raw, err := h.deps.Store.GetSetting(ctx, "guest_mode"); err == nil {
		_ = json.Unmarshal(raw, &guest)
	}
	if !guest.Enabled {
		writeError(w, http.StatusForbidden, "guest mode is disabled")
		return
	}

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

	allProbes := h.deps.Hub.GetAllProbes()
	publicServices := make([]model.Service, 0)
	publicProbes := make(map[string]protocol.ProbeResult)
	usedGroupIDs := make(map[string]bool)
	usedWorkspaceIDs := make(map[string]bool)

	for _, svc := range services {
		if !svc.IsPublic {
			continue
		}
		// Never leak notes, frp_stats, or internal host/container/LAN details in guest mode
		if svc.WidgetType == "notes" || svc.WidgetType == "frp_stats" {
			continue
		}
		svc.HostID = nil
		svc.ContainerName = nil
		svc.InternalURL = ""
		if len(svc.WidgetConfig) == 0 {
			svc.WidgetConfig = json.RawMessage("{}")
		}
		publicServices = append(publicServices, svc)
		usedGroupIDs[svc.GroupID] = true
		if p, ok := allProbes[svc.ID]; ok {
			p.Error = ""
			publicProbes[svc.ID] = p
		}
	}

	publicGroups := make([]model.Group, 0)
	for _, g := range groups {
		if usedGroupIDs[g.ID] {
			publicGroups = append(publicGroups, g)
			usedWorkspaceIDs[g.WorkspaceID] = true
		}
	}
	publicWorkspaces := make([]model.Workspace, 0)
	for _, ws := range workspaces {
		if usedWorkspaceIDs[ws.ID] {
			publicWorkspaces = append(publicWorkspaces, ws)
		}
	}

	appearance := model.DefaultAppearanceSettings()
	if raw, err := h.deps.Store.GetSetting(ctx, "appearance"); err == nil {
		_ = json.Unmarshal(raw, &appearance)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"guest":       true,
		"guest_title": guest.Title,
		"workspaces":  publicWorkspaces,
		"groups":      publicGroups,
		"services":    publicServices,
		"probes":      publicProbes,
		"appearance":  appearance,
	})
}
