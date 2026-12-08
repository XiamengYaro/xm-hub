package assets

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"xm-hub/internal/db"
	"xm-hub/internal/model"
)

const (
	MaxIconBytes      = 2 << 20  // 2 MB
	MaxWallpaperBytes = 15 << 20 // 15 MB
	MaxVideoBytes     = 80 << 20 // 80 MB
)

// Manager handles asset persistence, deduplication, SVG sanitization, favicon fetching, and icon library caching.
type Manager struct {
	dataDir        string
	store          *db.Store
	httpClient     *http.Client
	iconLibBaseURL string
}

func NewManager(dataDir string, store *db.Store) *Manager {
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	hc := &http.Client{
		Timeout:   6 * time.Second,
		Transport: tr,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 4 {
				return errors.New("too many redirects")
			}
			scheme := strings.ToLower(req.URL.Scheme)
			if scheme != "http" && scheme != "https" {
				return errors.New("unsupported redirect scheme")
			}
			return nil
		},
	}
	return &Manager{
		dataDir:        dataDir,
		store:          store,
		httpClient:     hc,
		iconLibBaseURL: "",
	}
}

func KindToDir(kind string) (string, bool) {
	switch kind {
	case "icon", "icons":
		return "icons", true
	case "wallpaper", "wallpapers":
		return "wallpapers", true
	case "video", "videos":
		return "videos", true
	default:
		return "", false
	}
}

func AssetURL(kind, filename string) string {
	dir, ok := KindToDir(kind)
	if !ok || filename == "" {
		return ""
	}
	return "/api/assets/" + dir + "/" + filename
}

func (m *Manager) PopulateURLs(a model.Asset) model.Asset {
	a.URL = AssetURL(a.Kind, a.Filename)
	if a.ThumbPath != "" {
		a.ThumbURL = AssetURL(a.Kind, a.ThumbPath)
	}
	return a
}

// SaveBytes validates, sanitizes (if SVG), deduplicates by SHA-256, and writes the asset + optional poster to disk.
func (m *Manager) SaveBytes(
	ctx context.Context,
	kind, origName, mimeHint string,
	data []byte,
	posterBytes []byte,
) (model.Asset, error) {
	dirKind, ok := KindToDir(kind)
	if !ok {
		return model.Asset{}, errors.New("unsupported asset kind")
	}
	if len(data) == 0 {
		return model.Asset{}, errors.New("empty file")
	}

	switch kind {
	case "icon":
		if len(data) > MaxIconBytes {
			return model.Asset{}, errors.New("icon exceeds 2MB limit")
		}
	case "wallpaper":
		if len(data) > MaxWallpaperBytes {
			return model.Asset{}, errors.New("wallpaper exceeds 15MB limit")
		}
	case "video":
		if len(data) > MaxVideoBytes {
			return model.Asset{}, errors.New("video exceeds 80MB limit")
		}
	}

	ext, mimeType, isSVG, err := detectMediaType(kind, origName, mimeHint, data)
	if err != nil {
		return model.Asset{}, err
	}

	if isSVG {
		cleaned, err := SanitizeSVG(data)
		if err != nil {
			return model.Asset{}, fmt.Errorf("svg sanitize failed: %w", err)
		}
		data = cleaned
	}

	sum := sha256.Sum256(data)
	shaHex := hex.EncodeToString(sum[:])

	if existing, err := m.store.GetAssetBySHA256(ctx, shaHex); err == nil {
		fullPath := filepath.Join(m.dataDir, "assets", dirKind, existing.Filename)
		if _, statErr := os.Stat(fullPath); statErr == nil {
			return m.PopulateURLs(existing), nil
		}
	}

	targetDir := filepath.Join(m.dataDir, "assets", dirKind)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return model.Asset{}, err
	}

	filename := shaHex[:16] + "." + ext
	destPath := filepath.Join(targetDir, filename)
	if err := os.WriteFile(destPath, data, 0o644); err != nil {
		return model.Asset{}, err
	}

	thumbName := ""
	if kind == "video" && len(posterBytes) > 0 && len(posterBytes) <= MaxIconBytes {
		pExt := "webp"
		if bytes.HasPrefix(posterBytes, []byte{0x89, 0x50, 0x4e, 0x47}) {
			pExt = "png"
		} else if bytes.HasPrefix(posterBytes, []byte{0xff, 0xd8}) {
			pExt = "jpg"
		}
		thumbName = shaHex[:16] + ".poster." + pExt
		if err := os.WriteFile(filepath.Join(targetDir, thumbName), posterBytes, 0o644); err != nil {
			thumbName = ""
		}
	}

	created, err := m.store.CreateAsset(ctx, model.Asset{
		ID:        uuid.NewString(),
		Kind:      kind,
		SHA256:    shaHex,
		Filename:  filename,
		MimeType:  mimeType,
		SizeBytes: int64(len(data)),
		ThumbPath: thumbName,
	})
	if err != nil {
		// If a concurrent insert hit unique SHA-256, try returning existing row
		if existing, getErr := m.store.GetAssetBySHA256(ctx, shaHex); getErr == nil {
			return m.PopulateURLs(existing), nil
		}
		return model.Asset{}, err
	}
	return m.PopulateURLs(created), nil
}

func (m *Manager) List(ctx context.Context, kind string) ([]model.Asset, error) {
	items, err := m.store.ListAssets(ctx, kind)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i] = m.PopulateURLs(items[i])
	}
	return items, nil
}

func (m *Manager) Delete(ctx context.Context, id string) error {
	deleted, err := m.store.DeleteAsset(ctx, id)
	if err != nil {
		return err
	}
	dirKind, ok := KindToDir(deleted.Kind)
	if !ok {
		return nil
	}
	baseDir := filepath.Join(m.dataDir, "assets", dirKind)
	_ = os.Remove(filepath.Join(baseDir, filepath.Base(deleted.Filename)))
	if deleted.ThumbPath != "" {
		_ = os.Remove(filepath.Join(baseDir, filepath.Base(deleted.ThumbPath)))
	}
	return nil
}

// ResolveAssetPath safely resolves a requested asset path without path traversal.
func (m *Manager) ResolveAssetPath(dirKind, filename string) (string, error) {
	dir, ok := KindToDir(dirKind)
	if !ok {
		return "", errors.New("invalid asset kind")
	}
	base := filepath.Base(filename)
	if base == "" || base == "." || base == ".." || base != filename || strings.ContainsAny(base, `/\`) {
		return "", errors.New("invalid asset filename")
	}
	return filepath.Join(m.dataDir, "assets", dir, base), nil
}

func detectMediaType(kind, origName, mimeHint string, data []byte) (ext, mimeType string, isSVG bool, err error) {
	origExt := strings.ToLower(strings.TrimPrefix(filepath.Ext(origName), "."))
	sniffed := strings.ToLower(http.DetectContentType(data))
	hint := strings.ToLower(strings.TrimSpace(mimeHint))
	trimmed := strings.TrimSpace(string(data[:minInt(len(data), 512)]))

	looksLikeSVG := origExt == "svg" ||
		strings.Contains(hint, "svg") ||
		strings.Contains(strings.ToLower(trimmed), "<svg")

	switch kind {
	case "icon":
		if looksLikeSVG {
			return "svg", "image/svg+xml", true, nil
		}
		if strings.HasPrefix(sniffed, "image/png") || origExt == "png" {
			return "png", "image/png", false, nil
		}
		if strings.HasPrefix(sniffed, "image/webp") || origExt == "webp" {
			return "webp", "image/webp", false, nil
		}
		if strings.HasPrefix(sniffed, "image/jpeg") || origExt == "jpg" || origExt == "jpeg" {
			return "jpg", "image/jpeg", false, nil
		}
		if strings.HasPrefix(sniffed, "image/gif") || origExt == "gif" {
			return "gif", "image/gif", false, nil
		}
		if strings.Contains(sniffed, "icon") || origExt == "ico" || (len(data) >= 4 && data[0] == 0 && data[1] == 0 && data[2] == 1 && data[3] == 0) {
			return "ico", "image/x-icon", false, nil
		}
		return "", "", false, errors.New("unsupported icon format (allowed: svg, png, webp, ico, jpg, gif)")

	case "wallpaper":
		if looksLikeSVG {
			return "svg", "image/svg+xml", true, nil
		}
		if strings.HasPrefix(sniffed, "image/png") || origExt == "png" {
			return "png", "image/png", false, nil
		}
		if strings.HasPrefix(sniffed, "image/webp") || origExt == "webp" {
			return "webp", "image/webp", false, nil
		}
		if strings.HasPrefix(sniffed, "image/jpeg") || origExt == "jpg" || origExt == "jpeg" {
			return "jpg", "image/jpeg", false, nil
		}
		if strings.HasPrefix(sniffed, "image/gif") || origExt == "gif" {
			return "gif", "image/gif", false, nil
		}
		return "", "", false, errors.New("unsupported wallpaper format (allowed: png, jpg, webp, gif, svg)")

	case "video":
		if strings.HasPrefix(sniffed, "video/mp4") || origExt == "mp4" || strings.Contains(hint, "mp4") {
			return "mp4", "video/mp4", false, nil
		}
		if strings.HasPrefix(sniffed, "video/webm") || origExt == "webm" || strings.Contains(hint, "webm") {
			return "webm", "video/webm", false, nil
		}
		return "", "", false, errors.New("unsupported video format (allowed: mp4, webm)")
	}

	return "", "", false, errors.New("unsupported asset kind")
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
