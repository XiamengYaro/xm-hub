package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"xm-hub/internal/db"
	"xm-hub/internal/model"
	"xm-hub/internal/server/handlers"
)

func TestGuestDashboardIsolation(t *testing.T) {
	ctx := context.Background()
	sqlDB, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	defer sqlDB.Close()
	store := db.NewStore(sqlDB)

	if err := store.SeedDefaults(ctx, true, "nas", "10.0.0.6"); err != nil {
		t.Fatalf("SeedDefaults: %v", err)
	}
	hub := NewHub(store)
	router := NewRouter(&handlers.Deps{
		Store:    store,
		Hub:      hub,
		AuthMode: "password",
		Version:  "test",
	})

	// Disabled by default -> 403
	req := httptest.NewRequest(http.MethodGet, "/api/guest/dashboard", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when guest disabled, got %d", rec.Code)
	}

	// Enable guest mode and create 1 public + 1 private + 1 notes(is_public=true) service
	rawGuest, _ := json.Marshal(model.GuestModeSettings{Enabled: true, Title: "Public Lab"})
	if err := store.SetSetting(ctx, "guest_mode", rawGuest); err != nil {
		t.Fatalf("SetSetting: %v", err)
	}
	groups, _ := store.ListGroups(ctx)
	gid := groups[0].ID

	hostID := "local"
	cname := "secret-container"
	if _, err := store.CreateService(ctx, model.Service{
		ID:            "svc-public",
		GroupID:       gid,
		Name:          "Public App",
		ExternalURL:   "https://app.example.com",
		InternalURL:   "http://192.168.1.99:8080",
		HostID:        &hostID,
		ContainerName: &cname,
		WidgetType:    "service",
		IsPublic:      true,
	}); err != nil {
		t.Fatalf("create public svc: %v", err)
	}
	if _, err := store.CreateService(ctx, model.Service{
		ID:          "svc-private",
		GroupID:     gid,
		Name:        "Private Admin",
		ExternalURL: "https://admin.example.com",
		WidgetType:  "service",
		IsPublic:    false,
	}); err != nil {
		t.Fatalf("create private svc: %v", err)
	}
	if _, err := store.CreateService(ctx, model.Service{
		ID:           "svc-notes",
		GroupID:      gid,
		Name:         "Secret Notes",
		WidgetType:   "notes",
		WidgetConfig: json.RawMessage(`{"content":"top secret"}`),
		IsPublic:     true,
	}); err != nil {
		t.Fatalf("create notes svc: %v", err)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/guest/dashboard", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 when guest enabled, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Guest      bool            `json:"guest"`
		GuestTitle string          `json:"guest_title"`
		Services   []model.Service `json:"services"`
		Hosts      any             `json:"hosts"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Guest || resp.GuestTitle != "Public Lab" {
		t.Fatalf("unexpected guest header: %+v", resp)
	}
	if resp.Hosts != nil {
		t.Fatalf("expected hosts to be omitted in guest payload")
	}
	if len(resp.Services) != 1 || resp.Services[0].ID != "svc-public" {
		t.Fatalf("expected only svc-public, got %+v", resp.Services)
	}
	if resp.Services[0].InternalURL != "" || resp.Services[0].HostID != nil || resp.Services[0].ContainerName != nil {
		t.Fatalf("expected internal/host/container fields sanitized, got %+v", resp.Services[0])
	}
}
