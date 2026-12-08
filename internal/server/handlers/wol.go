package handlers

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"xm-hub/internal/model"
	"xm-hub/internal/server/wol"
)

type WOLHandler struct {
	deps *Deps
}

func NewWOLHandler(deps *Deps) *WOLHandler {
	return &WOLHandler{deps: deps}
}

func (h *WOLHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.deps.Store.ListWOLDevices(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if items == nil {
		items = []model.WOLDevice{}
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *WOLHandler) Create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name        string  `json:"name"`
		MacAddr     string  `json:"mac_addr"`
		BroadcastIP string  `json:"broadcast_ip"`
		Port        int     `json:"port"`
		HostID      *string `json:"host_id"`
	}
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json")
		return
	}
	body.Name = strings.TrimSpace(body.Name)
	if body.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	parsedMAC, err := wol.ParseMAC(body.MacAddr)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	broadcast := strings.TrimSpace(body.BroadcastIP)
	if broadcast == "" {
		broadcast = "255.255.255.255"
	}
	port := body.Port
	if port <= 0 || port > 65535 {
		port = 9
	}

	dev := model.WOLDevice{
		ID:          "wol-" + uuid.NewString()[:8],
		Name:        body.Name,
		MacAddr:     wol.FormatMAC(parsedMAC),
		BroadcastIP: broadcast,
		Port:        port,
		HostID:      body.HostID,
	}
	created, err := h.deps.Store.CreateWOLDevice(r.Context(), dev)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *WOLHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.deps.Store.DeleteWOLDevice(r.Context(), id); err != nil {
		handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *WOLHandler) Wake(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	dev, err := h.deps.Store.GetWOLDevice(r.Context(), id)
	if err != nil {
		handleStoreErr(w, err)
		return
	}
	if err := wol.SendMagicPacket(dev.MacAddr, dev.BroadcastIP, dev.Port); err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"device": dev,
	})
}
