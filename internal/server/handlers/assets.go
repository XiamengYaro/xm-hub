package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-chi/chi/v5"

	"xm-hub/internal/server/assets"
)

type AssetsHandler struct {
	deps *Deps
}

func NewAssetsHandler(deps *Deps) *AssetsHandler {
	return &AssetsHandler{deps: deps}
}

func (h *AssetsHandler) List(w http.ResponseWriter, r *http.Request) {
	if h.deps.Assets == nil {
		writeError(w, http.StatusServiceUnavailable, "assets manager unavailable")
		return
	}
	kind := strings.TrimSpace(r.URL.Query().Get("kind"))
	items, err := h.deps.Assets.List(r.Context(), kind)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *AssetsHandler) Upload(w http.ResponseWriter, r *http.Request) {
	if h.deps.Assets == nil {
		writeError(w, http.StatusServiceUnavailable, "assets manager unavailable")
		return
	}
	const maxBody = 85 << 20 // 85 MB
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "failed to parse upload form (max 85MB)")
		return
	}

	kind := strings.TrimSpace(r.FormValue("kind"))
	if kind == "" {
		kind = "icon"
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing file field")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxBody))
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed reading uploaded file")
		return
	}

	var posterBytes []byte
	if posterFile, _, pErr := r.FormFile("poster"); pErr == nil {
		defer posterFile.Close()
		posterBytes, _ = io.ReadAll(io.LimitReader(posterFile, assets.MaxIconBytes))
	}

	saved, err := h.deps.Assets.SaveBytes(
		r.Context(),
		kind,
		header.Filename,
		header.Header.Get("Content-Type"),
		data,
		posterBytes,
	)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (h *AssetsHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if h.deps.Assets == nil {
		writeError(w, http.StatusServiceUnavailable, "assets manager unavailable")
		return
	}
	id := chi.URLParam(r, "id")
	if err := h.deps.Assets.Delete(r.Context(), id); err != nil {
		handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *AssetsHandler) Serve(w http.ResponseWriter, r *http.Request) {
	if h.deps.Assets == nil {
		http.NotFound(w, r)
		return
	}
	kind := chi.URLParam(r, "kind")
	filename := chi.URLParam(r, "filename")

	fullPath, err := h.deps.Assets.ResolveAssetPath(kind, filename)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	stat, err := os.Stat(fullPath)
	if err != nil || stat.IsDir() {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	if strings.EqualFold(filepath.Ext(filename), ".svg") {
		w.Header().Set("Content-Type", "image/svg+xml")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	}
	http.ServeFile(w, r, fullPath)
}

func (h *AssetsHandler) FetchFavicon(w http.ResponseWriter, r *http.Request) {
	if h.deps.Assets == nil {
		writeError(w, http.StatusServiceUnavailable, "assets manager unavailable")
		return
	}
	var req struct {
		URL string `json:"url"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	saved, err := h.deps.Assets.FetchFavicon(r.Context(), req.URL)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (h *AssetsHandler) SearchLibrary(w http.ResponseWriter, r *http.Request) {
	if h.deps.Assets == nil {
		writeError(w, http.StatusServiceUnavailable, "assets manager unavailable")
		return
	}
	q := r.URL.Query().Get("q")
	writeJSON(w, http.StatusOK, h.deps.Assets.SearchLibrary(q))
}

func (h *AssetsHandler) CacheLibraryIcon(w http.ResponseWriter, r *http.Request) {
	if h.deps.Assets == nil {
		writeError(w, http.StatusServiceUnavailable, "assets manager unavailable")
		return
	}
	var req struct {
		Slug string `json:"slug"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	saved, err := h.deps.Assets.CacheLibraryIcon(r.Context(), req.Slug)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, saved)
}
