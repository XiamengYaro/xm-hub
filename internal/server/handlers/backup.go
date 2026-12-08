package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"xm-hub/internal/server/backup"
)

type BackupHandler struct {
	deps *Deps
}

func NewBackupHandler(deps *Deps) *BackupHandler {
	return &BackupHandler{deps: deps}
}

func (h *BackupHandler) ExportJSON(w http.ResponseWriter, r *http.Request) {
	if h.deps.Backup == nil {
		writeError(w, http.StatusServiceUnavailable, "backup manager unavailable")
		return
	}
	snap, err := h.deps.Backup.ExportJSON(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	filename := fmt.Sprintf("xmhub-backup-%s.json", time.Now().Format("20060102-150405"))
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.WriteHeader(http.StatusOK)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(snap)
}

func (h *BackupHandler) ImportJSON(w http.ResponseWriter, r *http.Request) {
	if h.deps.Backup == nil {
		writeError(w, http.StatusServiceUnavailable, "backup manager unavailable")
		return
	}
	var snap backup.Snapshot
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<20))
	if err := dec.Decode(&snap); err != nil {
		writeError(w, http.StatusBadRequest, "invalid backup json")
		return
	}
	mode := r.URL.Query().Get("mode")
	summary, err := h.deps.Backup.ImportJSON(r.Context(), snap, mode)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"summary": summary,
	})
}

func (h *BackupHandler) ExportZIP(w http.ResponseWriter, r *http.Request) {
	if h.deps.Backup == nil {
		writeError(w, http.StatusServiceUnavailable, "backup manager unavailable")
		return
	}
	filename := fmt.Sprintf("xmhub-full-backup-%s.zip", time.Now().Format("20060102-150405"))
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	if err := h.deps.Backup.ExportZIP(r.Context(), w); err != nil {
		// Response headers may already be written; log/abort cleanly if possible
		return
	}
}

func (h *BackupHandler) ImportZIP(w http.ResponseWriter, r *http.Request) {
	if h.deps.Backup == nil {
		writeError(w, http.StatusServiceUnavailable, "backup manager unavailable")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, backup.MaxZipBytes)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "failed to parse backup zip upload (max 250MB)")
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing file field")
		return
	}
	defer file.Close()

	raw, err := io.ReadAll(io.LimitReader(file, backup.MaxZipBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed reading uploaded zip")
		return
	}

	summary, err := h.deps.Backup.ImportZIP(r.Context(), raw)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"summary": summary,
	})
}
