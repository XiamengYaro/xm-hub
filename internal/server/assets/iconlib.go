package assets

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"xm-hub/internal/model"
)

type CatalogEntry struct {
	Slug       string   `json:"slug"`
	Name       string   `json:"name"`
	Category   string   `json:"category"`
	Keywords   []string `json:"keywords"`
	PreviewURL string   `json:"preview_url"`
}

var iconCatalog = []CatalogEntry{
	{Slug: "jellyfin", Name: "Jellyfin", Category: "影音", Keywords: []string{"media", "video", "影音", "媒体"}},
	{Slug: "plex", Name: "Plex", Category: "影音", Keywords: []string{"media", "video", "影音"}},
	{Slug: "emby", Name: "Emby", Category: "影音", Keywords: []string{"media", "video", "影音"}},
	{Slug: "immich", Name: "Immich", Category: "相册", Keywords: []string{"photo", "album", "相册", "照片"}},
	{Slug: "navidrome", Name: "Navidrome", Category: "影音", Keywords: []string{"music", "音乐", "subsonic"}},
	{Slug: "audiobookshelf", Name: "Audiobookshelf", Category: "影音", Keywords: []string{"podcast", "book", "有声书"}},
	{Slug: "qbittorrent", Name: "qBittorrent", Category: "下载", Keywords: []string{"torrent", "pt", "bt", "下载"}},
	{Slug: "transmission", Name: "Transmission", Category: "下载", Keywords: []string{"torrent", "pt", "下载"}},
	{Slug: "aria2", Name: "Aria2", Category: "下载", Keywords: []string{"download", "下载"}},
	{Slug: "sonarr", Name: "Sonarr", Category: "下载", Keywords: []string{"tv", "arr", "剧集"}},
	{Slug: "radarr", Name: "Radarr", Category: "下载", Keywords: []string{"movie", "arr", "电影"}},
	{Slug: "prowlarr", Name: "Prowlarr", Category: "下载", Keywords: []string{"indexer", "arr", "索引"}},
	{Slug: "bazarr", Name: "Bazarr", Category: "下载", Keywords: []string{"subtitle", "字幕"}},
	{Slug: "alist", Name: "AList", Category: "存储", Keywords: []string{"cloud", "drive", "网盘", "文件"}},
	{Slug: "nextcloud", Name: "Nextcloud", Category: "存储", Keywords: []string{"cloud", "drive", "网盘", "同步"}},
	{Slug: "syncthing", Name: "Syncthing", Category: "存储", Keywords: []string{"sync", "同步"}},
	{Slug: "minio", Name: "MinIO", Category: "存储", Keywords: []string{"s3", "storage", "对象存储"}},
	{Slug: "portainer", Name: "Portainer", Category: "容器", Keywords: []string{"docker", "container", "容器"}},
	{Slug: "dockge", Name: "Dockge", Category: "容器", Keywords: []string{"docker", "compose", "容器"}},
	{Slug: "docker", Name: "Docker", Category: "容器", Keywords: []string{"container", "容器"}},
	{Slug: "proxmox", Name: "Proxmox VE", Category: "主机", Keywords: []string{"pve", "vm", "虚拟化"}},
	{Slug: "truenas", Name: "TrueNAS", Category: "主机", Keywords: []string{"nas", "zfs", "存储"}},
	{Slug: "synology", Name: "Synology DSM", Category: "主机", Keywords: []string{"nas", "群晖"}},
	{Slug: "unraid", Name: "Unraid", Category: "主机", Keywords: []string{"nas", "docker"}},
	{Slug: "openwrt", Name: "OpenWrt", Category: "网络", Keywords: []string{"router", "软路由", "网关"}},
	{Slug: "adguard-home", Name: "AdGuard Home", Category: "网络", Keywords: []string{"dns", "adblock", "去广告"}},
	{Slug: "pi-hole", Name: "Pi-hole", Category: "网络", Keywords: []string{"dns", "adblock", "去广告"}},
	{Slug: "traefik", Name: "Traefik", Category: "网络", Keywords: []string{"proxy", "reverse", "反代"}},
	{Slug: "nginx-proxy-manager", Name: "Nginx Proxy Manager", Category: "网络", Keywords: []string{"npm", "proxy", "反代"}},
	{Slug: "caddy", Name: "Caddy", Category: "网络", Keywords: []string{"proxy", "https", "反代"}},
	{Slug: "tailscale", Name: "Tailscale", Category: "网络", Keywords: []string{"vpn", "mesh", "组网"}},
	{Slug: "wireguard", Name: "WireGuard", Category: "网络", Keywords: []string{"vpn", "隧道"}},
	{Slug: "cloudflare", Name: "Cloudflare", Category: "网络", Keywords: []string{"cdn", "tunnel", "dns"}},
	{Slug: "frp", Name: "FRP", Category: "网络", Keywords: []string{"tunnel", "内网穿透"}},
	{Slug: "home-assistant", Name: "Home Assistant", Category: "智能家居", Keywords: []string{"iot", "hass", "智能家居"}},
	{Slug: "vaultwarden", Name: "Vaultwarden", Category: "安全", Keywords: []string{"bitwarden", "password", "密码"}},
	{Slug: "authentik", Name: "Authentik", Category: "安全", Keywords: []string{"sso", "oidc", "鉴权"}},
	{Slug: "authelia", Name: "Authelia", Category: "安全", Keywords: []string{"sso", "2fa", "鉴权"}},
	{Slug: "gitea", Name: "Gitea", Category: "开发", Keywords: []string{"git", "code", "代码"}},
	{Slug: "gitlab", Name: "GitLab", Category: "开发", Keywords: []string{"git", "ci", "代码"}},
	{Slug: "code-server", Name: "Code Server", Category: "开发", Keywords: []string{"vscode", "ide", "开发"}},
	{Slug: "grafana", Name: "Grafana", Category: "监控", Keywords: []string{"metrics", "dashboard", "监控"}},
	{Slug: "prometheus", Name: "Prometheus", Category: "监控", Keywords: []string{"metrics", "监控"}},
	{Slug: "uptime-kuma", Name: "Uptime Kuma", Category: "监控", Keywords: []string{"status", "ping", "探活", "监控"}},
	{Slug: "memos", Name: "Memos", Category: "笔记", Keywords: []string{"note", "memo", "笔记"}},
	{Slug: "paperless-ngx", Name: "Paperless-ngx", Category: "文档", Keywords: []string{"ocr", "pdf", "文档"}},
	{Slug: "stirling-pdf", Name: "Stirling PDF", Category: "工具", Keywords: []string{"pdf", "工具"}},
	{Slug: "it-tools", Name: "IT-Tools", Category: "工具", Keywords: []string{"dev", "工具"}},
	{Slug: "freshrss", Name: "FreshRSS", Category: "阅读", Keywords: []string{"rss", "订阅"}},
	{Slug: "komga", Name: "Komga", Category: "阅读", Keywords: []string{"manga", "comic", "漫画"}},
	{Slug: "calibre-web", Name: "Calibre-Web", Category: "阅读", Keywords: []string{"ebook", "电子书"}},
	{Slug: "n8n", Name: "n8n", Category: "自动化", Keywords: []string{"workflow", "自动化"}},
	{Slug: "ollama", Name: "Ollama", Category: "AI", Keywords: []string{"llm", "ai", "大模型"}},
	{Slug: "open-webui", Name: "Open WebUI", Category: "AI", Keywords: []string{"chat", "llm", "ai"}},
	{Slug: "postgresql", Name: "PostgreSQL", Category: "数据库", Keywords: []string{"db", "sql", "数据库"}},
	{Slug: "mysql", Name: "MySQL", Category: "数据库", Keywords: []string{"db", "sql", "数据库"}},
	{Slug: "redis", Name: "Redis", Category: "数据库", Keywords: []string{"cache", "缓存"}},
}

// SearchLibrary filters built-in self-hosted app icons by English or Chinese keywords.
func (m *Manager) SearchLibrary(q string) []CatalogEntry {
	query := strings.ToLower(strings.TrimSpace(q))
	out := make([]CatalogEntry, 0, len(iconCatalog))
	for _, entry := range iconCatalog {
		if query != "" && !matchesCatalogEntry(entry, query) {
			continue
		}
		item := entry
		item.PreviewURL = m.previewURLForSlug(entry.Slug)
		out = append(out, item)
	}
	return out
}

// CacheLibraryIcon downloads an icon from CDN (or injected test base URL) and saves it into /data/assets/icons/.
func (m *Manager) CacheLibraryIcon(ctx context.Context, slug string) (model.Asset, error) {
	cleanSlug := strings.ToLower(strings.TrimSpace(slug))
	if cleanSlug == "" || strings.ContainsAny(cleanSlug, `/\.`) {
		return model.Asset{}, errors.New("invalid icon slug")
	}

	urls := m.candidateLibraryURLs(cleanSlug)
	var lastErr error
	for _, u := range urls {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			lastErr = err
			continue
		}
		resp, err := m.httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode >= 400 {
			_ = resp.Body.Close()
			lastErr = fmt.Errorf("status %d for %s", resp.StatusCode, u)
			continue
		}
		data, readErr := io.ReadAll(io.LimitReader(resp.Body, MaxIconBytes+1))
		_ = resp.Body.Close()
		if readErr != nil || len(data) == 0 || len(data) > MaxIconBytes {
			lastErr = errors.New("failed reading icon body")
			continue
		}

		ext := "svg"
		if strings.HasSuffix(u, ".png") {
			ext = "png"
		}
		saved, err := m.SaveBytes(ctx, "icon", cleanSlug+"."+ext, resp.Header.Get("Content-Type"), data, nil)
		if err != nil {
			lastErr = err
			continue
		}
		return saved, nil
	}

	if lastErr != nil {
		return model.Asset{}, lastErr
	}
	return model.Asset{}, errors.New("icon not found in remote library")
}

func (m *Manager) previewURLForSlug(slug string) string {
	if m.iconLibBaseURL != "" {
		return strings.TrimRight(m.iconLibBaseURL, "/") + "/svg/" + slug + ".svg"
	}
	return "https://cdn.jsdelivr.net/gh/selfhst/icons/svg/" + slug + ".svg"
}

func (m *Manager) candidateLibraryURLs(slug string) []string {
	if m.iconLibBaseURL != "" {
		base := strings.TrimRight(m.iconLibBaseURL, "/")
		return []string{
			base + "/svg/" + slug + ".svg",
			base + "/png/" + slug + ".png",
		}
	}
	return []string{
		"https://cdn.jsdelivr.net/gh/selfhst/icons/svg/" + slug + ".svg",
		"https://cdn.jsdelivr.net/gh/walkxcode/dashboard-icons/svg/" + slug + ".svg",
		"https://cdn.jsdelivr.net/gh/selfhst/icons/png/" + slug + ".png",
		"https://cdn.jsdelivr.net/gh/walkxcode/dashboard-icons/png/" + slug + ".png",
	}
}

func matchesCatalogEntry(e CatalogEntry, q string) bool {
	if strings.Contains(strings.ToLower(e.Slug), q) ||
		strings.Contains(strings.ToLower(e.Name), q) ||
		strings.Contains(strings.ToLower(e.Category), q) {
		return true
	}
	for _, kw := range e.Keywords {
		if strings.Contains(strings.ToLower(kw), q) {
			return true
		}
	}
	return false
}
