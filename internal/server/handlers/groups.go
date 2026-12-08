package handlers

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"xm-hub/internal/model"
)

type GroupHandler struct {
	deps *Deps
}

func NewGroupHandler(deps *Deps) *GroupHandler {
	return &GroupHandler{deps: deps}
}

type groupReq struct {
	WorkspaceID string `json:"workspace_id"`
	Name        string `json:"name"`
	Collapsed   bool   `json:"collapsed"`
	SortOrder   int    `json:"sort_order"`
}

func (h *GroupHandler) List(w http.ResponseWriter, r *http.Request) {
	list, err := h.deps.Store.ListGroups(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *GroupHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req groupReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || strings.TrimSpace(req.WorkspaceID) == "" {
		writeError(w, http.StatusBadRequest, "workspace_id and name are required")
		return
	}
	g, err := h.deps.Store.CreateGroup(r.Context(), model.Group{
		WorkspaceID: req.WorkspaceID,
		Name:        name,
		Collapsed:   req.Collapsed,
		SortOrder:   req.SortOrder,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, g)
}

func (h *GroupHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req groupReq
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	g, err := h.deps.Store.UpdateGroup(r.Context(), id, name, req.Collapsed, req.SortOrder)
	if err != nil {
		handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

func (h *GroupHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.deps.Store.DeleteGroup(r.Context(), id); err != nil {
		handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
