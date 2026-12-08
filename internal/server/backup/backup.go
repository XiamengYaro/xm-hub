package backup

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"xm-hub/internal/db"
	"xm-hub/internal/model"
)

const (
	SchemaVersion = 1
	MaxZipBytes   = 250 << 20 // 250 MB
)

type Snapshot struct {
	SchemaVersion int                        `json:"schema_version"`
	AppVersion    string                     `json:"app_version"`
	ExportedAt    string                     `json:"exported_at"`
	Workspaces    []model.Workspace          `json:"workspaces"`
	Groups        []model.Group              `json:"groups"`
	Services      []model.Service            `json:"services"`
	Hosts         []model.Host               `json:"hosts"`
	Assets        []model.Asset              `json:"assets"`
	Settings      map[string]json.RawMessage `json:"settings"`
}

type Manifest struct {
	SchemaVersion int               `json:"schema_version"`
	AppVersion    string            `json:"app_version"`
	ExportedAt    string            `json:"exported_at"`
	Files         map[string]string `json:"files"` // zip-relative path -> hex SHA-256
}

type RestoreSummary struct {
	Workspaces int `json:"workspaces"`
	Groups     int `json:"groups"`
	Services   int `json:"services"`
	Hosts      int `json:"hosts"`
	Assets     int `json:"assets"`
}

type Manager struct {
	dataDir string
	store   *db.Store
	version string
}

func NewManager(dataDir string, store *db.Store, version string) *Manager {
	return &Manager{
		dataDir: dataDir,
		store:   store,
		version: version,
	}
}

func (m *Manager) ExportJSON(ctx context.Context) (Snapshot, error) {
	workspaces, err := m.store.ListWorkspaces(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	groups, err := m.store.ListGroups(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	services, err := m.store.ListServices(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	hosts, err := m.store.ListHosts(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	assetsList, err := m.store.ListAssets(ctx, "")
	if err != nil {
		return Snapshot{}, err
	}
	settingsMap, err := readAllSettings(ctx, m.store.DB())
	if err != nil {
		return Snapshot{}, err
	}

	return Snapshot{
		SchemaVersion: SchemaVersion,
		AppVersion:    m.version,
		ExportedAt:    time.Now().UTC().Format(time.RFC3339),
		Workspaces:    workspaces,
		Groups:        groups,
		Services:      services,
		Hosts:         hosts,
		Assets:        assetsList,
		Settings:      settingsMap,
	}, nil
}

func (m *Manager) ImportJSON(ctx context.Context, snap Snapshot, mode string) (RestoreSummary, error) {
	if snap.SchemaVersion != SchemaVersion {
		return RestoreSummary{}, fmt.Errorf("unsupported backup schema_version: %d", snap.SchemaVersion)
	}
	if mode == "" {
		mode = "replace"
	}
	if mode != "replace" && mode != "merge" {
		return RestoreSummary{}, errors.New("mode must be replace or merge")
	}

	return applySnapshotTx(ctx, m.store.DB(), snap, nil, mode)
}

func (m *Manager) ExportZIP(ctx context.Context, w io.Writer) error {
	tmpDir, err := os.MkdirTemp("", "xmhub-bak-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	snapDBPath := filepath.Join(tmpDir, "xmhub.db")
	// VACUUM INTO requires a non-existent destination file and generates a WAL-consistent snapshot.
	if _, err := m.store.DB().ExecContext(ctx, `VACUUM INTO ?`, snapDBPath); err != nil {
		return fmt.Errorf("sqlite vacuum into failed: %w", err)
	}

	// Scrub live sessions so exported archives never contain active auth tokens.
	if err := scrubSessions(ctx, snapDBPath); err != nil {
		return err
	}

	snapJSON, err := m.ExportJSON(ctx)
	if err != nil {
		return err
	}
	backupBytes, err := json.MarshalIndent(snapJSON, "", "  ")
	if err != nil {
		return err
	}

	zw := zip.NewWriter(w)
	manifest := Manifest{
		SchemaVersion: SchemaVersion,
		AppVersion:    m.version,
		ExportedAt:    time.Now().UTC().Format(time.RFC3339),
		Files:         make(map[string]string),
	}

	// 1. Write xmhub.db
	if err := addFileToZip(zw, "xmhub.db", snapDBPath, manifest.Files); err != nil {
		_ = zw.Close()
		return err
	}
	// 2. Write backup.json
	if err := addBytesToZip(zw, "backup.json", backupBytes, manifest.Files); err != nil {
		_ = zw.Close()
		return err
	}

	// 3. Write /data/assets/{icons,wallpapers,videos}/*
	for _, dirKind := range []string{"icons", "wallpapers", "videos"} {
		dirPath := filepath.Join(m.dataDir, "assets", dirKind)
		entries, err := os.ReadDir(dirPath)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			relPath := filepath.ToSlash(filepath.Join("assets", dirKind, e.Name()))
			absPath := filepath.Join(dirPath, e.Name())
			if err := addFileToZip(zw, relPath, absPath, manifest.Files); err != nil {
				_ = zw.Close()
				return err
			}
		}
	}

	// 4. Write manifest.json last
	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		_ = zw.Close()
		return err
	}
	mw, err := zw.Create("manifest.json")
	if err != nil {
		_ = zw.Close()
		return err
	}
	if _, err := mw.Write(manifestBytes); err != nil {
		_ = zw.Close()
		return err
	}
	return zw.Close()
}

func (m *Manager) ImportZIP(ctx context.Context, rawZip []byte) (RestoreSummary, error) {
	if len(rawZip) == 0 {
		return RestoreSummary{}, errors.New("empty zip archive")
	}
	if len(rawZip) > MaxZipBytes {
		return RestoreSummary{}, errors.New("zip archive exceeds 250MB limit")
	}

	zr, err := zip.NewReader(bytes.NewReader(rawZip), int64(len(rawZip)))
	if err != nil {
		return RestoreSummary{}, fmt.Errorf("invalid zip archive: %w", err)
	}

	tmpDir, err := os.MkdirTemp("", "xmhub-restore-*")
	if err != nil {
		return RestoreSummary{}, err
	}
	defer os.RemoveAll(tmpDir)

	var manifestBytes []byte
	extracted := make(map[string]string) // relPath -> tmpAbsPath

	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if f.Mode()&os.ModeSymlink != 0 {
			return RestoreSummary{}, errors.New("symlinks are not allowed in backup zip")
		}
		cleanRel := filepath.ToSlash(filepath.Clean(f.Name))
		if cleanRel == "." || cleanRel == "" || strings.HasPrefix(cleanRel, "../") || strings.HasPrefix(cleanRel, "/") || strings.Contains(cleanRel, ":") {
			return RestoreSummary{}, fmt.Errorf("unsafe path in zip: %s", f.Name)
		}

		rc, err := f.Open()
		if err != nil {
			return RestoreSummary{}, err
		}
		data, readErr := io.ReadAll(io.LimitReader(rc, MaxZipBytes+1))
		_ = rc.Close()
		if readErr != nil {
			return RestoreSummary{}, readErr
		}
		if len(data) > MaxZipBytes {
			return RestoreSummary{}, errors.New("extracted file exceeds maximum size")
		}

		if cleanRel == "manifest.json" {
			manifestBytes = data
			continue
		}

		dest := filepath.Join(tmpDir, filepath.FromSlash(cleanRel))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return RestoreSummary{}, err
		}
		if err := os.WriteFile(dest, data, 0o644); err != nil {
			return RestoreSummary{}, err
		}
		extracted[cleanRel] = dest
	}

	if len(manifestBytes) == 0 {
		return RestoreSummary{}, errors.New("missing manifest.json in backup archive")
	}
	var manifest Manifest
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		return RestoreSummary{}, fmt.Errorf("invalid manifest.json: %w", err)
	}
	if manifest.SchemaVersion != SchemaVersion {
		return RestoreSummary{}, fmt.Errorf("unsupported backup schema_version: %d", manifest.SchemaVersion)
	}
	if _, ok := manifest.Files["xmhub.db"]; !ok {
		return RestoreSummary{}, errors.New("manifest missing xmhub.db entry")
	}

	for relPath, expectedSHA := range manifest.Files {
		absPath, ok := extracted[relPath]
		if !ok {
			return RestoreSummary{}, fmt.Errorf("missing file referenced in manifest: %s", relPath)
		}
		actualSHA, err := sha256File(absPath)
		if err != nil {
			return RestoreSummary{}, err
		}
		if !strings.EqualFold(actualSHA, expectedSHA) {
			return RestoreSummary{}, fmt.Errorf("checksum mismatch for %s", relPath)
		}
	}

	// Read verified snapshot from temporary xmhub.db (preserving live DB connection and sessions)
	snapDB, err := sql.Open("sqlite", extracted["xmhub.db"])
	if err != nil {
		return RestoreSummary{}, err
	}
	defer snapDB.Close()

	snap, tokenHashes, err := readSnapshotFromDB(ctx, snapDB)
	if err != nil {
		return RestoreSummary{}, fmt.Errorf("read backup database: %w", err)
	}

	// Copy verified asset files into live /data/assets/{icons,wallpapers,videos}
	for relPath, tmpFile := range extracted {
		if !strings.HasPrefix(relPath, "assets/") {
			continue
		}
		parts := strings.Split(relPath, "/")
		if len(parts) != 3 {
			continue
		}
		dirKind, fname := parts[1], parts[2]
		if dirKind != "icons" && dirKind != "wallpapers" && dirKind != "videos" {
			continue
		}
		targetDir := filepath.Join(m.dataDir, "assets", dirKind)
		if err := os.MkdirAll(targetDir, 0o755); err != nil {
			return RestoreSummary{}, err
		}
		rawAsset, err := os.ReadFile(tmpFile)
		if err != nil {
			return RestoreSummary{}, err
		}
		if err := os.WriteFile(filepath.Join(targetDir, filepath.Base(fname)), rawAsset, 0o644); err != nil {
			return RestoreSummary{}, err
		}
	}

	return applySnapshotTx(ctx, m.store.DB(), snap, tokenHashes, "replace")
}

func scrubSessions(ctx context.Context, dbPath string) error {
	tmpDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return err
	}
	defer tmpDB.Close()
	if _, err := tmpDB.ExecContext(ctx, `DELETE FROM sessions;`); err != nil {
		return err
	}
	var rawFRP string
	if err := tmpDB.QueryRowContext(ctx, `SELECT value_json FROM settings WHERE key = 'frp_config'`).Scan(&rawFRP); err == nil {
		scrubbed := sanitizeFRPConfigJSON([]byte(rawFRP))
		if _, err := tmpDB.ExecContext(ctx, `UPDATE settings SET value_json = ? WHERE key = 'frp_config'`, string(scrubbed)); err != nil {
			return err
		}
	}
	var rawAlert string
	if err := tmpDB.QueryRowContext(ctx, `SELECT value_json FROM settings WHERE key = 'alert_config'`).Scan(&rawAlert); err == nil {
		scrubbed := sanitizeAlertConfigJSON([]byte(rawAlert))
		if _, err := tmpDB.ExecContext(ctx, `UPDATE settings SET value_json = ? WHERE key = 'alert_config'`, string(scrubbed)); err != nil {
			return err
		}
	}
	return nil
}

func sanitizeAlertConfigJSON(raw []byte) json.RawMessage {
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return raw
	}
	if channels, ok := root["channels"].(map[string]any); ok {
		for _, chName := range []string{"feishu", "wecom", "bark", "telegram", "webhook"} {
			if ch, ok := channels[chName].(map[string]any); ok {
				for _, secKey := range []string{"webhook_url", "secret", "server_url", "bot_token", "url"} {
					if _, has := ch[secKey]; has {
						ch[secKey] = ""
					}
				}
			}
		}
	}
	b, err := json.Marshal(root)
	if err != nil {
		return raw
	}
	return json.RawMessage(b)
}

func mergeExistingAlertSecrets(ctx context.Context, tx *sql.Tx, incoming json.RawMessage) json.RawMessage {
	var existingRaw string
	if err := tx.QueryRowContext(ctx, `SELECT value_json FROM settings WHERE key = 'alert_config'`).Scan(&existingRaw); err != nil {
		return incoming
	}
	var existingRoot, nextRoot map[string]any
	if json.Unmarshal([]byte(existingRaw), &existingRoot) != nil || json.Unmarshal(incoming, &nextRoot) != nil {
		return incoming
	}
	nextCh, okN := nextRoot["channels"].(map[string]any)
	exCh, okE := existingRoot["channels"].(map[string]any)
	if okN && okE {
		for _, chName := range []string{"feishu", "wecom", "bark", "telegram", "webhook"} {
			nc, ok1 := nextCh[chName].(map[string]any)
			ec, ok2 := exCh[chName].(map[string]any)
			if !ok1 || !ok2 {
				continue
			}
			for _, secKey := range []string{"webhook_url", "secret", "server_url", "bot_token", "url"} {
				nv, _ := nc[secKey].(string)
				ev, _ := ec[secKey].(string)
				if nv == "" && ev != "" {
					nc[secKey] = ev
				}
			}
		}
	}
	b, err := json.Marshal(nextRoot)
	if err != nil {
		return incoming
	}
	return json.RawMessage(b)
}

func sanitizeFRPConfigJSON(raw []byte) json.RawMessage {
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return raw
	}
	for _, epKey := range []string{"frpc", "frps"} {
		if ep, ok := root[epKey].(map[string]any); ok {
			if _, hasPass := ep["password"]; hasPass {
				ep["password"] = ""
			}
		}
	}
	b, err := json.Marshal(root)
	if err != nil {
		return raw
	}
	return json.RawMessage(b)
}

func mergeExistingFRPPasswords(ctx context.Context, tx *sql.Tx, incoming json.RawMessage) json.RawMessage {
	var existingRaw string
	if err := tx.QueryRowContext(ctx, `SELECT value_json FROM settings WHERE key = 'frp_config'`).Scan(&existingRaw); err != nil {
		return incoming
	}
	var existingRoot, nextRoot map[string]any
	if json.Unmarshal([]byte(existingRaw), &existingRoot) != nil || json.Unmarshal(incoming, &nextRoot) != nil {
		return incoming
	}
	for _, epKey := range []string{"frpc", "frps"} {
		nextEP, okN := nextRoot[epKey].(map[string]any)
		exEP, okE := existingRoot[epKey].(map[string]any)
		if !okN || !okE {
			continue
		}
		nextPass, _ := nextEP["password"].(string)
		exPass, _ := exEP["password"].(string)
		if nextPass == "" && exPass != "" {
			nextEP["password"] = exPass
		}
	}
	b, err := json.Marshal(nextRoot)
	if err != nil {
		return incoming
	}
	return json.RawMessage(b)
}

func readAllSettings(ctx context.Context, sqlDB *sql.DB) (map[string]json.RawMessage, error) {
	rows, err := sqlDB.QueryContext(ctx, `SELECT key, value_json FROM settings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(map[string]json.RawMessage)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		if k == "frp_config" {
			out[k] = sanitizeFRPConfigJSON([]byte(v))
		} else if k == "alert_config" {
			out[k] = sanitizeAlertConfigJSON([]byte(v))
		} else {
			out[k] = json.RawMessage(v)
		}
	}
	return out, rows.Err()
}

func readSnapshotFromDB(ctx context.Context, sqlDB *sql.DB) (Snapshot, map[string]string, error) {
	st := db.NewStore(sqlDB)
	workspaces, err := st.ListWorkspaces(ctx)
	if err != nil {
		return Snapshot{}, nil, err
	}
	groups, err := st.ListGroups(ctx)
	if err != nil {
		return Snapshot{}, nil, err
	}
	services, err := st.ListServices(ctx)
	if err != nil {
		return Snapshot{}, nil, err
	}
	hosts, err := st.ListHosts(ctx)
	if err != nil {
		return Snapshot{}, nil, err
	}
	assetsList, err := st.ListAssets(ctx, "")
	if err != nil {
		return Snapshot{}, nil, err
	}
	settingsMap, err := readAllSettings(ctx, sqlDB)
	if err != nil {
		return Snapshot{}, nil, err
	}

	tokenHashes := make(map[string]string)
	rows, err := sqlDB.QueryContext(ctx, `SELECT id, token_hash FROM hosts`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var id, th string
			if rows.Scan(&id, &th) == nil {
				tokenHashes[id] = th
			}
		}
	}

	return Snapshot{
		SchemaVersion: SchemaVersion,
		Workspaces:    workspaces,
		Groups:        groups,
		Services:      services,
		Hosts:         hosts,
		Assets:        assetsList,
		Settings:      settingsMap,
	}, tokenHashes, nil
}

func applySnapshotTx(
	ctx context.Context,
	sqlDB *sql.DB,
	snap Snapshot,
	tokenHashes map[string]string,
	mode string,
) (RestoreSummary, error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return RestoreSummary{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if mode == "replace" {
		for _, stmt := range []string{
			`DELETE FROM services`,
			`DELETE FROM groups`,
			`DELETE FROM workspaces`,
		} {
			if _, err := tx.ExecContext(ctx, stmt); err != nil {
				return RestoreSummary{}, err
			}
		}
	}

	// Upsert hosts (never overwriting existing token_hash if host already exists)
	hostExists := make(map[string]bool)
	for _, h := range snap.Hosts {
		metaBytes, _ := json.Marshal(h.Meta)
		th := ""
		if tokenHashes != nil {
			th = tokenHashes[h.ID]
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO hosts (id, name, type, lan_ip, token_hash, status, docker_enabled, docker_readonly, meta_json)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(id) DO UPDATE SET
				name = excluded.name,
				lan_ip = CASE WHEN excluded.lan_ip != '' THEN excluded.lan_ip ELSE hosts.lan_ip END
		`, h.ID, h.Name, h.Type, h.LanIP, th, "offline", boolInt(h.DockerEnabled), boolInt(h.DockerReadonly), string(metaBytes))
		if err != nil {
			return RestoreSummary{}, err
		}
		hostExists[h.ID] = true
	}

	// Also mark any pre-existing host rows in DB as valid FK targets
	if rows, err := tx.QueryContext(ctx, `SELECT id FROM hosts`); err == nil {
		for rows.Next() {
			var id string
			if rows.Scan(&id) == nil {
				hostExists[id] = true
			}
		}
		_ = rows.Close()
	}

	for _, w := range snap.Workspaces {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO workspaces (id, name, icon, sort_order) VALUES (?, ?, ?, ?)
			ON CONFLICT(id) DO UPDATE SET name = excluded.name, icon = excluded.icon, sort_order = excluded.sort_order
		`, w.ID, w.Name, w.Icon, w.SortOrder)
		if err != nil {
			return RestoreSummary{}, err
		}
	}

	for _, g := range snap.Groups {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO groups (id, workspace_id, name, collapsed, sort_order) VALUES (?, ?, ?, ?, ?)
			ON CONFLICT(id) DO UPDATE SET workspace_id = excluded.workspace_id, name = excluded.name, collapsed = excluded.collapsed, sort_order = excluded.sort_order
		`, g.ID, g.WorkspaceID, g.Name, boolInt(g.Collapsed), g.SortOrder)
		if err != nil {
			return RestoreSummary{}, err
		}
	}

	for _, svc := range snap.Services {
		var hostID any = nil
		if svc.HostID != nil && *svc.HostID != "" && hostExists[*svc.HostID] {
			hostID = *svc.HostID
		}
		widgetCfg := string(svc.WidgetConfig)
		if widgetCfg == "" {
			widgetCfg = "{}"
		}
		iconStyleBytes, _ := json.Marshal(svc.IconStyle)
		tagsBytes, _ := json.Marshal(svc.Tags)
		if svc.CardSize == "" {
			svc.CardSize = "2x1"
		}
		if svc.WidgetType == "" {
			svc.WidgetType = "service"
		}
		if svc.IconType == "" {
			svc.IconType = "lucide"
		}
		if svc.IconValue == "" {
			svc.IconValue = "Globe"
		}
		if svc.ProbeType == "" {
			svc.ProbeType = "none"
		}

		_, err := tx.ExecContext(ctx, `
			INSERT INTO services (
				id, group_id, host_id, container_name, name, description,
				internal_url, external_url, card_size, widget_type, widget_config_json,
				icon_type, icon_value, icon_style_json, probe_type, probe_target,
				tags_json, is_public, sort_order
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(id) DO UPDATE SET
				group_id = excluded.group_id, host_id = excluded.host_id, container_name = excluded.container_name,
				name = excluded.name, description = excluded.description, internal_url = excluded.internal_url,
				external_url = excluded.external_url, card_size = excluded.card_size, widget_type = excluded.widget_type,
				widget_config_json = excluded.widget_config_json, icon_type = excluded.icon_type, icon_value = excluded.icon_value,
				icon_style_json = excluded.icon_style_json, probe_type = excluded.probe_type, probe_target = excluded.probe_target,
				tags_json = excluded.tags_json, is_public = excluded.is_public, sort_order = excluded.sort_order, updated_at = CURRENT_TIMESTAMP
		`,
			svc.ID, svc.GroupID, hostID, svc.ContainerName, svc.Name, svc.Description,
			svc.InternalURL, svc.ExternalURL, svc.CardSize, svc.WidgetType, widgetCfg,
			svc.IconType, svc.IconValue, string(iconStyleBytes), svc.ProbeType, svc.ProbeTarget,
			string(tagsBytes), boolInt(svc.IsPublic), svc.SortOrder,
		)
		if err != nil {
			return RestoreSummary{}, err
		}
	}

	for _, a := range snap.Assets {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO assets (id, kind, sha256, filename, mime_type, size_bytes, thumb_path)
			VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(sha256) DO UPDATE SET
				filename = excluded.filename, thumb_path = excluded.thumb_path
		`, a.ID, a.Kind, a.SHA256, a.Filename, a.MimeType, a.SizeBytes, a.ThumbPath)
		if err != nil {
			return RestoreSummary{}, err
		}
	}

	for k, v := range snap.Settings {
		val := v
		if k == "frp_config" {
			val = mergeExistingFRPPasswords(ctx, tx, val)
		} else if k == "alert_config" {
			val = mergeExistingAlertSecrets(ctx, tx, val)
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO settings (key, value_json, updated_at) VALUES (?, ?, CURRENT_TIMESTAMP)
			ON CONFLICT(key) DO UPDATE SET value_json = excluded.value_json, updated_at = CURRENT_TIMESTAMP
		`, k, string(val))
		if err != nil {
			return RestoreSummary{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return RestoreSummary{}, err
	}

	return RestoreSummary{
		Workspaces: len(snap.Workspaces),
		Groups:     len(snap.Groups),
		Services:   len(snap.Services),
		Hosts:      len(snap.Hosts),
		Assets:     len(snap.Assets),
	}, nil
}

func addFileToZip(zw *zip.Writer, relPath, absPath string, files map[string]string) error {
	data, err := os.ReadFile(absPath)
	if err != nil {
		return err
	}
	return addBytesToZip(zw, relPath, data, files)
}

func addBytesToZip(zw *zip.Writer, relPath string, data []byte, files map[string]string) error {
	sum := sha256.Sum256(data)
	files[relPath] = hex.EncodeToString(sum[:])
	fw, err := zw.Create(relPath)
	if err != nil {
		return err
	}
	_, err = fw.Write(data)
	return err
}

func sha256File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
