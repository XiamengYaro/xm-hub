package server

import (
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"xm-hub/internal/auth"
	"xm-hub/internal/server/handlers"
	"xm-hub/internal/webui"
)

// NewRouter constructs the HTTP router with API endpoints, WebSocket gateways, and embedded SPA assets.
func NewRouter(deps *handlers.Deps) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)

	sysH := handlers.NewSystemHandler(deps)
	authH := handlers.NewAuthHandler(deps)
	dashH := handlers.NewDashboardHandler(deps)
	wsH := handlers.NewWorkspaceHandler(deps)
	grpH := handlers.NewGroupHandler(deps)
	svcH := handlers.NewServiceHandler(deps)
	hostH := handlers.NewHostHandler(deps)
	dockerH := handlers.NewDockerHandler(deps)
	setH := handlers.NewSettingsHandler(deps)
	sockH := handlers.NewWSHandler(deps)
	assetH := handlers.NewAssetsHandler(deps)
	backupH := handlers.NewBackupHandler(deps)
	weatherH := handlers.NewWeatherHandler(deps)
	frpH := handlers.NewFRPHandler(deps)
	alertH := handlers.NewAlertHandler(deps)
	wolH := handlers.NewWOLHandler(deps)

	r.Route("/api", func(api chi.Router) {
		// Public endpoints
		api.Get("/system/bootstrap", sysH.Bootstrap)
		api.Get("/guest/dashboard", dashH.GuestGet)
		api.Post("/auth/setup", authH.Setup)
		api.Post("/auth/login", authH.Login)
		api.Post("/auth/logout", authH.Logout)
		api.Get("/agent/ws", sockH.AgentWS)
		api.Get("/assets/{kind}/{filename}", assetH.Serve)

		// Protected endpoints (bypassed automatically if XM_AUTH_MODE=none)
		api.Group(func(priv chi.Router) {
			priv.Use(auth.RequireAuth(deps.AuthMode, deps.Store))

			priv.Get("/ws", sockH.ClientWS)
			priv.Get("/dashboard", dashH.Get)

			priv.Get("/workspaces", wsH.List)
			priv.Post("/workspaces", wsH.Create)
			priv.Patch("/workspaces/{id}", wsH.Update)
			priv.Delete("/workspaces/{id}", wsH.Delete)

			priv.Get("/groups", grpH.List)
			priv.Post("/groups", grpH.Create)
			priv.Patch("/groups/{id}", grpH.Update)
			priv.Delete("/groups/{id}", grpH.Delete)

			priv.Get("/services", svcH.List)
			priv.Post("/services", svcH.Create)
			priv.Put("/services/reorder", svcH.Reorder)
			priv.Patch("/services/{id}", svcH.Update)
			priv.Delete("/services/{id}", svcH.Delete)
			priv.Get("/services/{id}/uptime", svcH.Uptime)

			priv.Get("/hosts", hostH.List)
			priv.Post("/hosts", hostH.Create)
			priv.Patch("/hosts/{id}", hostH.Update)
			priv.Delete("/hosts/{id}", hostH.Delete)
			priv.Post("/hosts/{id}/rotate-token", hostH.RotateToken)
			priv.Get("/hosts/{id}/metrics", hostH.Metrics)

			priv.Get("/hosts/{id}/containers", dockerH.ListContainers)
			priv.Get("/hosts/{id}/containers/stats", dockerH.ContainerStats)
			priv.Get("/hosts/{id}/containers/{cid}/logs", dockerH.ContainerLogs)
			priv.Post("/hosts/{id}/containers/{cid}/{action}", dockerH.ContainerAction)

			priv.Get("/assets", assetH.List)
			priv.Post("/assets/upload", assetH.Upload)
			priv.Delete("/assets/{id}", assetH.Delete)
			priv.Post("/icons/fetch-favicon", assetH.FetchFavicon)
			priv.Get("/icons/library", assetH.SearchLibrary)
			priv.Post("/icons/library/cache", assetH.CacheLibraryIcon)

			priv.Get("/weather", weatherH.Get)
			priv.Get("/weather/geocode", weatherH.Geocode)

			priv.Get("/backup/json", backupH.ExportJSON)
			priv.Post("/backup/json", backupH.ImportJSON)
			priv.Get("/backup/zip", backupH.ExportZIP)
			priv.Post("/backup/zip", backupH.ImportZIP)

			priv.Get("/settings/appearance", setH.GetAppearance)
			priv.Put("/settings/appearance", setH.UpdateAppearance)
			priv.Get("/settings/guest", sysH.GetGuestSettings)
			priv.Put("/settings/guest", sysH.SaveGuestSettings)

			priv.Get("/alerts/config", alertH.GetConfig)
			priv.Put("/alerts/config", alertH.SaveConfig)
			priv.Post("/alerts/test", alertH.Test)
			priv.Get("/alerts/events", alertH.Events)

			priv.Get("/wol/devices", wolH.List)
			priv.Post("/wol/devices", wolH.Create)
			priv.Delete("/wol/devices/{id}", wolH.Delete)
			priv.Post("/wol/devices/{id}/wake", wolH.Wake)

			priv.Get("/frp/overview", frpH.Overview)
			priv.Get("/frp/config", frpH.GetConfig)
			priv.Put("/frp/config", frpH.SaveConfig)
			priv.Post("/frp/test", frpH.TestConnection)
			priv.Post("/frp/proxies", frpH.CreateProxy)
			priv.Put("/frp/proxies/{name}", frpH.UpdateProxy)
			priv.Delete("/frp/proxies/{name}", frpH.DeleteProxy)
			priv.Get("/frp/traffic/{name}", frpH.Traffic)
			priv.Delete("/frp/frps/offline", frpH.ClearOffline)
			priv.Get("/frp/snapshots", frpH.ListSnapshots)
			priv.Post("/frp/snapshots", frpH.CreateSnapshot)
			priv.Post("/frp/snapshots/{filename}/restore", frpH.RestoreSnapshot)
		})

		api.NotFound(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"endpoint not found"}`))
		})
	})

	dist := webui.DistFS()
	fileServer := http.FileServer(http.FS(dist))

	r.Get("/*", func(w http.ResponseWriter, r *http.Request) {
		cleanPath := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if cleanPath == "" || cleanPath == "." {
			serveIndexHTML(w, dist)
			return
		}
		if f, err := dist.Open(cleanPath); err == nil {
			stat, statErr := f.Stat()
			_ = f.Close()
			if statErr == nil && !stat.IsDir() {
				if strings.HasPrefix(cleanPath, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				}
				fileServer.ServeHTTP(w, r)
				return
			}
		}
		serveIndexHTML(w, dist)
	})

	return r
}

func serveIndexHTML(w http.ResponseWriter, dist fs.FS) {
	f, err := dist.Open("index.html")
	if err != nil {
		http.Error(w, "UI bundle not found", http.StatusNotFound)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = io.Copy(w, f)
}
