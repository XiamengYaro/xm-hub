package backup

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"xm-hub/internal/db"
	"xm-hub/internal/model"
	"xm-hub/internal/server/assets"
)

func TestBackupJSONExportAndImport(t *testing.T) {
	ctx := context.Background()
	srcDir := t.TempDir()
	srcSQL, err := db.Open(srcDir)
	if err != nil {
		t.Fatalf("db.Open src: %v", err)
	}
	defer srcSQL.Close()
	srcStore := db.NewStore(srcSQL)

	admin, err := srcStore.CreateAdmin(ctx, "admin", "$argon2id$hash")
	if err != nil {
		t.Fatalf("CreateAdmin: %v", err)
	}
	if err := srcStore.CreateSession(ctx, model.Session{
		TokenHash: "secret-sess-hash",
		UserID:    admin.ID,
		ExpiresAt: time.Now().Add(time.Hour),
	}); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	if _, err := srcStore.CreateHost(ctx, model.Host{
		ID:        "h-remote",
		Name:      "PVE",
		Type:      "agent",
		LanIP:     "10.0.0.50",
		TokenHash: "super-secret-agent-token-hash",
	}); err != nil {
		t.Fatalf("CreateHost: %v", err)
	}
	ws, _ := srcStore.CreateWorkspace(ctx, model.Workspace{ID: "ws-1", Name: "Media", Icon: "Film"})
	grp, _ := srcStore.CreateGroup(ctx, model.Group{ID: "grp-1", WorkspaceID: ws.ID, Name: "Apps"})
	hostRef := "h-remote"
	if _, err := srcStore.CreateService(ctx, model.Service{
		ID:          "svc-1",
		GroupID:     grp.ID,
		HostID:      &hostRef,
		Name:        "Jellyfin",
		InternalURL: "http://10.0.0.50:8096",
	}); err != nil {
		t.Fatalf("CreateService: %v", err)
	}
	appBytes, _ := json.Marshal(model.AppearanceSettings{Skin: "cyber-ambient", Theme: "dark", AccentColor: "#06b6d4"})
	_ = srcStore.SetSetting(ctx, "appearance", appBytes)

	srcMgr := NewManager(srcDir, srcStore, "1.0.0")
	snap, err := srcMgr.ExportJSON(ctx)
	if err != nil {
		t.Fatalf("ExportJSON: %v", err)
	}
	rawJSON, _ := json.Marshal(snap)
	if strings.Contains(string(rawJSON), "super-secret-agent-token-hash") || strings.Contains(string(rawJSON), "secret-sess-hash") {
		t.Fatal("exported JSON must never leak token_hash or session secrets")
	}

	// Import into destination DB that already has its own admin & session
	dstDir := t.TempDir()
	dstSQL, err := db.Open(dstDir)
	if err != nil {
		t.Fatalf("db.Open dst: %v", err)
	}
	defer dstSQL.Close()
	dstStore := db.NewStore(dstSQL)
	dstAdmin, _ := dstStore.CreateAdmin(ctx, "dst-admin", "$argon2id$dst")
	_ = dstStore.CreateSession(ctx, model.Session{
		TokenHash: "keep-my-session",
		UserID:    dstAdmin.ID,
		ExpiresAt: time.Now().Add(time.Hour),
	})
	existingWS, _ := dstStore.CreateWorkspace(ctx, model.Workspace{ID: "ws-existing", Name: "Existing"})

	dstMgr := NewManager(dstDir, dstStore, "1.0.0")

	// Merge mode retains ws-existing while adding ws-1
	summary, err := dstMgr.ImportJSON(ctx, snap, "merge")
	if err != nil || summary.Services != 1 {
		t.Fatalf("ImportJSON merge failed: summary=%+v err=%v", summary, err)
	}
	allWS, _ := dstStore.ListWorkspaces(ctx)
	if len(allWS) != 2 {
		t.Fatalf("expected 2 workspaces after merge, got %d (%s)", len(allWS), existingWS.ID)
	}

	// Replace mode replaces workspaces cleanly while keeping dstAdmin and session
	if _, err := dstMgr.ImportJSON(ctx, snap, "replace"); err != nil {
		t.Fatalf("ImportJSON replace failed: %v", err)
	}
	allWS, _ = dstStore.ListWorkspaces(ctx)
	if len(allWS) != 1 || allWS[0].ID != "ws-1" {
		t.Fatalf("expected only ws-1 after replace, got %+v", allWS)
	}
	if _, err := dstStore.GetSessionByTokenHash(ctx, "keep-my-session"); err != nil {
		t.Fatalf("active session should survive restore: %v", err)
	}
}

func TestBackupZIPExportImportAndSecurity(t *testing.T) {
	ctx := context.Background()
	srcDir := t.TempDir()
	srcSQL, err := db.Open(srcDir)
	if err != nil {
		t.Fatalf("db.Open src: %v", err)
	}
	defer srcSQL.Close()
	srcStore := db.NewStore(srcSQL)

	admin, _ := srcStore.CreateAdmin(ctx, "admin", "$argon2id$hash")
	_ = srcStore.CreateSession(ctx, model.Session{
		TokenHash: "leaked-if-present",
		UserID:    admin.ID,
		ExpiresAt: time.Now().Add(time.Hour),
	})
	_ = srcStore.SeedDefaults(ctx, true, "Main-NAS", "192.168.1.10")

	assetMgr := assets.NewManager(srcDir, srcStore)
	savedIcon, err := assetMgr.SaveBytes(ctx, "icon", "logo.svg", "image/svg+xml", []byte(`<svg viewBox="0 0 16 16"><circle cx="8" cy="8" r="6"/></svg>`), nil)
	if err != nil {
		t.Fatalf("SaveBytes: %v", err)
	}

	srcMgr := NewManager(srcDir, srcStore, "1.0.0")
	var zipBuf bytes.Buffer
	if err := srcMgr.ExportZIP(ctx, &zipBuf); err != nil {
		t.Fatalf("ExportZIP: %v", err)
	}

	// Verify exported archive scrubbed sessions inside xmhub.db
	zr, err := zip.NewReader(bytes.NewReader(zipBuf.Bytes()), int64(zipBuf.Len()))
	if err != nil {
		t.Fatalf("open exported zip: %v", err)
	}
	for _, f := range zr.File {
		if f.Name == "xmhub.db" {
			rc, _ := f.Open()
			rawDB, _ := ioReadAllClose(rc)
			chkPath := filepath.Join(t.TempDir(), "chk.db")
			_ = os.WriteFile(chkPath, rawDB, 0o644)
			chkDB, _ := sql.Open("sqlite", chkPath)
			var cnt int
			_ = chkDB.QueryRow(`SELECT COUNT(1) FROM sessions`).Scan(&cnt)
			_ = chkDB.Close()
			if cnt != 0 {
				t.Fatalf("expected 0 sessions in exported xmhub.db, got %d", cnt)
			}
		}
	}

	// Restore ZIP into fresh second instance
	dstDir := t.TempDir()
	dstSQL, err := db.Open(dstDir)
	if err != nil {
		t.Fatalf("db.Open dst: %v", err)
	}
	defer dstSQL.Close()
	dstStore := db.NewStore(dstSQL)
	dstAdmin, _ := dstStore.CreateAdmin(ctx, "dst", "$argon2id$dst")
	_ = dstStore.CreateSession(ctx, model.Session{
		TokenHash: "dst-active-session",
		UserID:    dstAdmin.ID,
		ExpiresAt: time.Now().Add(time.Hour),
	})

	dstMgr := NewManager(dstDir, dstStore, "1.0.0")
	summary, err := dstMgr.ImportZIP(ctx, zipBuf.Bytes())
	if err != nil {
		t.Fatalf("ImportZIP failed: %v", err)
	}
	if summary.Workspaces != 1 || summary.Assets != 1 {
		t.Fatalf("unexpected ZIP restore summary: %+v", summary)
	}
	restoredIconPath := filepath.Join(dstDir, "assets", "icons", savedIcon.Filename)
	if _, err := os.Stat(restoredIconPath); err != nil {
		t.Fatalf("expected restored icon file on disk at %s: %v", restoredIconPath, err)
	}
	if _, err := dstStore.GetSessionByTokenHash(ctx, "dst-active-session"); err != nil {
		t.Fatalf("active destination session should be preserved: %v", err)
	}

	// Reject tampered manifest checksum
	var tamperedBuf bytes.Buffer
	zw := zip.NewWriter(&tamperedBuf)
	for _, f := range zr.File {
		rc, _ := f.Open()
		data, _ := ioReadAllClose(rc)
		if f.Name == "backup.json" {
			data = append(data, []byte("\n// tampered")...)
		}
		w, _ := zw.Create(f.Name)
		_, _ = w.Write(data)
	}
	_ = zw.Close()
	if _, err := dstMgr.ImportZIP(ctx, tamperedBuf.Bytes()); err == nil {
		t.Fatal("expected tampered zip to fail checksum verification")
	}

	// Reject Zip Slip path traversal
	var slipBuf bytes.Buffer
	szw := zip.NewWriter(&slipBuf)
	sw, _ := szw.Create("../../evil.txt")
	_, _ = sw.Write([]byte("pwn"))
	_ = szw.Close()
	if _, err := dstMgr.ImportZIP(ctx, slipBuf.Bytes()); err == nil {
		t.Fatal("expected zip slip entry to be rejected")
	}
}

func ioReadAllClose(rc interface{ Read([]byte) (int, error); Close() error }) ([]byte, error) {
	defer rc.Close()
	var buf bytes.Buffer
	_, err := buf.ReadFrom(rc)
	return buf.Bytes(), err
}

func TestBackupSanitizesAndPreservesFRPPasswords(t *testing.T) {
	ctx := context.Background()
	srcDir := t.TempDir()
	srcSQL, err := db.Open(srcDir)
	if err != nil {
		t.Fatalf("db.Open src: %v", err)
	}
	defer srcSQL.Close()
	srcStore := db.NewStore(srcSQL)

	_ = srcStore.SeedDefaults(ctx, true, "NAS", "10.0.0.6")
	_ = srcStore.SetSetting(ctx, "frp_config", json.RawMessage(`{
		"enabled": true,
		"frpc": {"enabled": true, "host_id": "local", "url": "http://127.0.0.1:7400", "username": "Xiameng", "password": "enc:v1:secretfrpc"},
		"frps": {"enabled": true, "host_id": "host-aliyun", "url": "http://127.0.0.1:7500", "username": "root", "password": "enc:v1:secretfrps"}
	}`))

	srcMgr := NewManager(srcDir, srcStore, "1.0.0")
	snap, err := srcMgr.ExportJSON(ctx)
	if err != nil {
		t.Fatalf("ExportJSON: %v", err)
	}
	rawJSON, _ := json.Marshal(snap)
	if strings.Contains(string(rawJSON), "secretfrpc") || strings.Contains(string(rawJSON), "secretfrps") {
		t.Fatal("ExportJSON leaked frp_config passwords")
	}

	var zipBuf bytes.Buffer
	if err := srcMgr.ExportZIP(ctx, &zipBuf); err != nil {
		t.Fatalf("ExportZIP: %v", err)
	}
	zr, _ := zip.NewReader(bytes.NewReader(zipBuf.Bytes()), int64(zipBuf.Len()))
	for _, f := range zr.File {
		if f.Name == "xmhub.db" {
			rc, _ := f.Open()
			rawDB, _ := ioReadAllClose(rc)
			chkPath := filepath.Join(t.TempDir(), "chkfrp.db")
			_ = os.WriteFile(chkPath, rawDB, 0o644)
			chkDB, _ := sql.Open("sqlite", chkPath)
			var val string
			_ = chkDB.QueryRow(`SELECT value_json FROM settings WHERE key = 'frp_config'`).Scan(&val)
			_ = chkDB.Close()
			if strings.Contains(val, "secretfrpc") || strings.Contains(val, "secretfrps") {
				t.Fatalf("ExportZIP xmhub.db leaked frp_config passwords: %s", val)
			}
		}
	}

	// Destination already has local encrypted FRP password; importing sanitized JSON must keep existing passwords
	dstDir := t.TempDir()
	dstSQL, _ := db.Open(dstDir)
	defer dstSQL.Close()
	dstStore := db.NewStore(dstSQL)
	_ = dstStore.SetSetting(ctx, "frp_config", json.RawMessage(`{
		"enabled": true,
		"frpc": {"enabled": true, "url": "http://127.0.0.1:7400", "password": "enc:v1:localfrpc"},
		"frps": {"enabled": true, "url": "http://127.0.0.1:7500", "password": "enc:v1:localfrps"}
	}`))

	dstMgr := NewManager(dstDir, dstStore, "1.0.0")
	if _, err := dstMgr.ImportJSON(ctx, snap, "replace"); err != nil {
		t.Fatalf("ImportJSON: %v", err)
	}
	gotRaw, err := dstStore.GetSetting(ctx, "frp_config")
	if err != nil {
		t.Fatalf("GetSetting: %v", err)
	}
	if !strings.Contains(string(gotRaw), "enc:v1:localfrpc") || !strings.Contains(string(gotRaw), "enc:v1:localfrps") {
		t.Fatalf("expected existing local FRP passwords to be preserved, got %s", string(gotRaw))
	}
}
