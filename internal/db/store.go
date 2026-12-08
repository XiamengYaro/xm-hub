package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"xm-hub/internal/model"
	"xm-hub/internal/protocol"
)

var ErrNotFound = errors.New("not found")

// Store wraps all database operations over SQLite.
type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) DB() *sql.DB {
	return s.db
}

// SeedDefaults populates initial workspace, groups, appearance settings, and local host widget on a fresh DB.
func (s *Store) SeedDefaults(ctx context.Context, localHostEnabled bool, localHostName, localHostIP string) error {
	var wsCount int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM workspaces`).Scan(&wsCount); err != nil {
		return err
	}
	if wsCount > 0 {
		return nil
	}

	if localHostEnabled {
		if err := s.UpsertLocalHost(ctx, localHostName, localHostIP, false); err != nil {
			return err
		}
	}

	// Ensure default appearance setting exists
	var appCount int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM settings WHERE key = 'appearance'`).Scan(&appCount); err != nil {
		return err
	}
	if appCount == 0 {
		b, err := json.Marshal(model.DefaultAppearanceSettings())
		if err != nil {
			return err
		}
		if err := s.SetSetting(ctx, "appearance", b); err != nil {
			return err
		}
	}

	wsID := uuid.NewString()
	if _, err := s.CreateWorkspace(ctx, model.Workspace{
		ID:        wsID,
		Name:      "总览",
		Icon:      "LayoutGrid",
		SortOrder: 0,
	}); err != nil {
		return err
	}

	if _, err := s.CreateGroup(ctx, model.Group{
		ID:          uuid.NewString(),
		WorkspaceID: wsID,
		Name:        "核心服务",
		SortOrder:   0,
	}); err != nil {
		return err
	}

	infraID := uuid.NewString()
	if _, err := s.CreateGroup(ctx, model.Group{
		ID:          infraID,
		WorkspaceID: wsID,
		Name:        "基础设施",
		SortOrder:   1,
	}); err != nil {
		return err
	}

	if localHostEnabled {
		hostID := "local"
		widgetCfg, _ := json.Marshal(map[string]any{"host_id": hostID})
		if _, err := s.CreateService(ctx, model.Service{
			ID:           uuid.NewString(),
			GroupID:      infraID,
			HostID:       &hostID,
			Name:         localHostName,
			Description:  "本机实时硬件监控",
			CardSize:     "2x2",
			WidgetType:   "host_stats",
			WidgetConfig: widgetCfg,
			IconType:     "lucide",
			IconValue:    "Server",
			ProbeType:    "none",
			Tags:         []string{"本机", "监控"},
			SortOrder:    0,
		}); err != nil {
			return err
		}
	}

	return nil
}

// --- Auth & Sessions ---

func (s *Store) HasAdmin(ctx context.Context) (bool, error) {
	var cnt int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM admin_users`).Scan(&cnt); err != nil {
		return false, err
	}
	return cnt > 0, nil
}

func (s *Store) CreateAdmin(ctx context.Context, username, passwordHash string) (model.AdminUser, error) {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO admin_users (username, password_hash) VALUES (?, ?)`,
		username, passwordHash,
	)
	if err != nil {
		return model.AdminUser{}, err
	}
	id, _ := res.LastInsertId()
	return model.AdminUser{
		ID:           id,
		Username:     username,
		PasswordHash: passwordHash,
		CreatedAt:    time.Now().UTC(),
	}, nil
}

func (s *Store) GetAdminByUsername(ctx context.Context, username string) (model.AdminUser, error) {
	var u model.AdminUser
	err := s.db.QueryRowContext(ctx,
		`SELECT id, username, password_hash, created_at FROM admin_users WHERE username = ?`,
		username,
	).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.AdminUser{}, ErrNotFound
	}
	return u, err
}

func (s *Store) CreateSession(ctx context.Context, sess model.Session) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO sessions (token_hash, user_id, user_agent, ip_addr, expires_at) VALUES (?, ?, ?, ?, ?)`,
		sess.TokenHash, sess.UserID, sess.UserAgent, sess.IPAddr, sess.ExpiresAt.UTC(),
	)
	return err
}

func (s *Store) GetSessionByTokenHash(ctx context.Context, tokenHash string) (model.Session, error) {
	var sess model.Session
	err := s.db.QueryRowContext(ctx,
		`SELECT token_hash, user_id, user_agent, ip_addr, expires_at, created_at FROM sessions WHERE token_hash = ? AND expires_at > ?`,
		tokenHash, time.Now().UTC(),
	).Scan(&sess.TokenHash, &sess.UserID, &sess.UserAgent, &sess.IPAddr, &sess.ExpiresAt, &sess.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Session{}, ErrNotFound
	}
	return sess, err
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = ?`, tokenHash)
	return err
}

func (s *Store) DeleteExpiredSessions(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at <= ?`, time.Now().UTC())
	return err
}

// --- Hosts ---

func (s *Store) UpsertLocalHost(ctx context.Context, name, lanIP string, dockerReadonly bool) error {
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO hosts (id, name, type, lan_ip, token_hash, status, docker_readonly, last_seen_at)
		VALUES ('local', ?, 'local', ?, '', 'online', ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			lan_ip = CASE WHEN hosts.lan_ip = '' THEN excluded.lan_ip ELSE hosts.lan_ip END,
			docker_readonly = excluded.docker_readonly,
			status = 'online',
			last_seen_at = excluded.last_seen_at
	`, name, lanIP, boolToInt(dockerReadonly), now)
	return err
}

func (s *Store) ListHosts(ctx context.Context) ([]model.Host, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, type, lan_ip, token_hash, status, docker_enabled, docker_readonly, meta_json, last_seen_at, created_at
		FROM hosts
		ORDER BY CASE WHEN id = 'local' THEN 0 ELSE 1 END, created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hosts []model.Host
	for rows.Next() {
		h, err := scanHost(rows)
		if err != nil {
			return nil, err
		}
		hosts = append(hosts, h)
	}
	if hosts == nil {
		hosts = []model.Host{}
	}
	return hosts, rows.Err()
}

func (s *Store) GetHost(ctx context.Context, id string) (model.Host, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, name, type, lan_ip, token_hash, status, docker_enabled, docker_readonly, meta_json, last_seen_at, created_at
		FROM hosts WHERE id = ?
	`, id)
	h, err := scanHost(row)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Host{}, ErrNotFound
	}
	return h, err
}

func (s *Store) GetHostByTokenHash(ctx context.Context, tokenHash string) (model.Host, error) {
	if tokenHash == "" {
		return model.Host{}, ErrNotFound
	}
	row := s.db.QueryRowContext(ctx, `
		SELECT id, name, type, lan_ip, token_hash, status, docker_enabled, docker_readonly, meta_json, last_seen_at, created_at
		FROM hosts WHERE token_hash = ?
	`, tokenHash)
	h, err := scanHost(row)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Host{}, ErrNotFound
	}
	return h, err
}

func (s *Store) CreateHost(ctx context.Context, h model.Host) (model.Host, error) {
	if h.ID == "" {
		h.ID = uuid.NewString()
	}
	metaBytes, err := json.Marshal(h.Meta)
	if err != nil {
		return model.Host{}, err
	}
	if h.Status == "" {
		h.Status = "offline"
	}
	if h.Type == "probe_only" {
		h.Status = "online"
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO hosts (id, name, type, lan_ip, token_hash, status, docker_enabled, docker_readonly, meta_json)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, h.ID, h.Name, h.Type, h.LanIP, h.TokenHash, h.Status, boolToInt(h.DockerEnabled), boolToInt(h.DockerReadonly), string(metaBytes))
	if err != nil {
		return model.Host{}, err
	}
	return s.GetHost(ctx, h.ID)
}

func (s *Store) UpdateHost(ctx context.Context, id, name, lanIP string) (model.Host, error) {
	res, err := s.db.ExecContext(ctx, `UPDATE hosts SET name = ?, lan_ip = ? WHERE id = ?`, name, lanIP, id)
	if err != nil {
		return model.Host{}, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.Host{}, ErrNotFound
	}
	return s.GetHost(ctx, id)
}

func (s *Store) RotateHostToken(ctx context.Context, id, newTokenHash string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE hosts SET token_hash = ? WHERE id = ? AND type = 'agent'`, newTokenHash, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) DeleteHost(ctx context.Context, id string) error {
	if id == "local" {
		return fmt.Errorf("cannot delete local host")
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM hosts WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) MarkHostStatus(ctx context.Context, id, status string, dockerEnabled, dockerReadonly bool, meta *protocol.HostMeta) error {
	now := time.Now().UTC()
	if meta != nil {
		metaBytes, err := json.Marshal(meta)
		if err != nil {
			return err
		}
		_, err = s.db.ExecContext(ctx, `
			UPDATE hosts
			SET status = ?, docker_enabled = ?, docker_readonly = ?, meta_json = ?, last_seen_at = ?
			WHERE id = ?
		`, status, boolToInt(dockerEnabled), boolToInt(dockerReadonly), string(metaBytes), now, id)
		return err
	}
	_, err := s.db.ExecContext(ctx, `
		UPDATE hosts
		SET status = ?, docker_enabled = ?, docker_readonly = ?,
		    last_seen_at = CASE WHEN ? = 'online' THEN ? ELSE last_seen_at END
		WHERE id = ?
	`, status, boolToInt(dockerEnabled), boolToInt(dockerReadonly), status, now, id)
	return err
}

func (s *Store) InsertMetricSample(ctx context.Context, sample model.HostMetricSample) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO host_metric_samples (host_id, cpu_pct, mem_pct, disk_pct, net_rx_bps, net_tx_bps, temp_c, ts_unix)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, sample.HostID, sample.CPUPct, sample.MemPct, sample.DiskPct, sample.NetRxBps, sample.NetTxBps, sample.TempC, sample.TSUnix)
	return err
}

func (s *Store) QueryMetricSamples(ctx context.Context, hostID string, sinceUnix int64) ([]model.HostMetricSample, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, host_id, cpu_pct, mem_pct, disk_pct, net_rx_bps, net_tx_bps, temp_c, ts_unix
		FROM host_metric_samples
		WHERE host_id = ? AND ts_unix >= ?
		ORDER BY ts_unix ASC
	`, hostID, sinceUnix)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.HostMetricSample
	for rows.Next() {
		var m model.HostMetricSample
		if err := rows.Scan(&m.ID, &m.HostID, &m.CPUPct, &m.MemPct, &m.DiskPct, &m.NetRxBps, &m.NetTxBps, &m.TempC, &m.TSUnix); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	if out == nil {
		out = []model.HostMetricSample{}
	}
	return out, rows.Err()
}

func (s *Store) PruneOldMetricSamples(ctx context.Context, beforeUnix int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM host_metric_samples WHERE ts_unix < ?`, beforeUnix)
	return err
}

// --- Workspaces ---

func (s *Store) ListWorkspaces(ctx context.Context) ([]model.Workspace, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, icon, sort_order, created_at
		FROM workspaces ORDER BY sort_order ASC, created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Workspace
	for rows.Next() {
		var w model.Workspace
		if err := rows.Scan(&w.ID, &w.Name, &w.Icon, &w.SortOrder, &w.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	if out == nil {
		out = []model.Workspace{}
	}
	return out, rows.Err()
}

func (s *Store) CreateWorkspace(ctx context.Context, w model.Workspace) (model.Workspace, error) {
	if w.ID == "" {
		w.ID = uuid.NewString()
	}
	if w.Icon == "" {
		w.Icon = "LayoutGrid"
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO workspaces (id, name, icon, sort_order) VALUES (?, ?, ?, ?)
	`, w.ID, w.Name, w.Icon, w.SortOrder)
	if err != nil {
		return model.Workspace{}, err
	}
	w.CreatedAt = time.Now().UTC()
	return w, nil
}

func (s *Store) UpdateWorkspace(ctx context.Context, id, name, icon string, sortOrder int) (model.Workspace, error) {
	res, err := s.db.ExecContext(ctx, `
		UPDATE workspaces SET name = ?, icon = ?, sort_order = ? WHERE id = ?
	`, name, icon, sortOrder, id)
	if err != nil {
		return model.Workspace{}, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.Workspace{}, ErrNotFound
	}
	var w model.Workspace
	err = s.db.QueryRowContext(ctx, `SELECT id, name, icon, sort_order, created_at FROM workspaces WHERE id = ?`, id).
		Scan(&w.ID, &w.Name, &w.Icon, &w.SortOrder, &w.CreatedAt)
	return w, err
}

func (s *Store) DeleteWorkspace(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM workspaces WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// --- Groups ---

func (s *Store) ListGroups(ctx context.Context) ([]model.Group, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, workspace_id, name, collapsed, sort_order, created_at
		FROM groups ORDER BY sort_order ASC, created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Group
	for rows.Next() {
		var g model.Group
		var collapsedInt int
		if err := rows.Scan(&g.ID, &g.WorkspaceID, &g.Name, &collapsedInt, &g.SortOrder, &g.CreatedAt); err != nil {
			return nil, err
		}
		g.Collapsed = collapsedInt != 0
		out = append(out, g)
	}
	if out == nil {
		out = []model.Group{}
	}
	return out, rows.Err()
}

func (s *Store) CreateGroup(ctx context.Context, g model.Group) (model.Group, error) {
	if g.ID == "" {
		g.ID = uuid.NewString()
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO groups (id, workspace_id, name, collapsed, sort_order) VALUES (?, ?, ?, ?, ?)
	`, g.ID, g.WorkspaceID, g.Name, boolToInt(g.Collapsed), g.SortOrder)
	if err != nil {
		return model.Group{}, err
	}
	g.CreatedAt = time.Now().UTC()
	return g, nil
}

func (s *Store) UpdateGroup(ctx context.Context, id, name string, collapsed bool, sortOrder int) (model.Group, error) {
	res, err := s.db.ExecContext(ctx, `
		UPDATE groups SET name = ?, collapsed = ?, sort_order = ? WHERE id = ?
	`, name, boolToInt(collapsed), sortOrder, id)
	if err != nil {
		return model.Group{}, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.Group{}, ErrNotFound
	}
	var g model.Group
	var collapsedInt int
	err = s.db.QueryRowContext(ctx, `SELECT id, workspace_id, name, collapsed, sort_order, created_at FROM groups WHERE id = ?`, id).
		Scan(&g.ID, &g.WorkspaceID, &g.Name, &collapsedInt, &g.SortOrder, &g.CreatedAt)
	g.Collapsed = collapsedInt != 0
	return g, err
}

func (s *Store) DeleteGroup(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM groups WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// --- Services ---

func (s *Store) ListServices(ctx context.Context) ([]model.Service, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, group_id, host_id, container_name, name, description,
		       internal_url, external_url, card_size, widget_type, widget_config_json,
		       icon_type, icon_value, icon_style_json, probe_type, probe_target,
		       tags_json, is_public, sort_order, created_at, updated_at
		FROM services
		ORDER BY sort_order ASC, created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Service
	for rows.Next() {
		svc, err := scanService(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, svc)
	}
	if out == nil {
		out = []model.Service{}
	}
	return out, rows.Err()
}

func (s *Store) GetService(ctx context.Context, id string) (model.Service, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, group_id, host_id, container_name, name, description,
		       internal_url, external_url, card_size, widget_type, widget_config_json,
		       icon_type, icon_value, icon_style_json, probe_type, probe_target,
		       tags_json, is_public, sort_order, created_at, updated_at
		FROM services WHERE id = ?
	`, id)
	svc, err := scanService(row)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Service{}, ErrNotFound
	}
	return svc, err
}

func (s *Store) CreateService(ctx context.Context, svc model.Service) (model.Service, error) {
	if svc.ID == "" {
		svc.ID = uuid.NewString()
	}
	svc = normalizeServiceDefaults(svc)

	widgetCfg, iconStyleJSON, tagsJSON, err := marshalServiceJSON(svc)
	if err != nil {
		return model.Service{}, err
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO services (
			id, group_id, host_id, container_name, name, description,
			internal_url, external_url, card_size, widget_type, widget_config_json,
			icon_type, icon_value, icon_style_json, probe_type, probe_target,
			tags_json, is_public, sort_order
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		svc.ID, svc.GroupID, svc.HostID, svc.ContainerName, svc.Name, svc.Description,
		svc.InternalURL, svc.ExternalURL, svc.CardSize, svc.WidgetType, widgetCfg,
		svc.IconType, svc.IconValue, iconStyleJSON, svc.ProbeType, svc.ProbeTarget,
		tagsJSON, boolToInt(svc.IsPublic), svc.SortOrder,
	)
	if err != nil {
		return model.Service{}, err
	}
	return s.GetService(ctx, svc.ID)
}

func (s *Store) UpdateService(ctx context.Context, svc model.Service) (model.Service, error) {
	svc = normalizeServiceDefaults(svc)
	widgetCfg, iconStyleJSON, tagsJSON, err := marshalServiceJSON(svc)
	if err != nil {
		return model.Service{}, err
	}

	res, err := s.db.ExecContext(ctx, `
		UPDATE services SET
			group_id = ?, host_id = ?, container_name = ?, name = ?, description = ?,
			internal_url = ?, external_url = ?, card_size = ?, widget_type = ?, widget_config_json = ?,
			icon_type = ?, icon_value = ?, icon_style_json = ?, probe_type = ?, probe_target = ?,
			tags_json = ?, is_public = ?, sort_order = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`,
		svc.GroupID, svc.HostID, svc.ContainerName, svc.Name, svc.Description,
		svc.InternalURL, svc.ExternalURL, svc.CardSize, svc.WidgetType, widgetCfg,
		svc.IconType, svc.IconValue, iconStyleJSON, svc.ProbeType, svc.ProbeTarget,
		tagsJSON, boolToInt(svc.IsPublic), svc.SortOrder, svc.ID,
	)
	if err != nil {
		return model.Service{}, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.Service{}, ErrNotFound
	}
	return s.GetService(ctx, svc.ID)
}

func (s *Store) DeleteService(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM services WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// ReorderServices atomically updates group_id and sort_order for a batch of services.
func (s *Store) ReorderServices(ctx context.Context, items []model.ReorderItem) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	stmt, err := tx.PrepareContext(ctx, `UPDATE services SET group_id = ?, sort_order = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer stmt.Close()

	for _, item := range items {
		if _, err := stmt.ExecContext(ctx, item.GroupID, item.SortOrder, item.ID); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

// --- Settings ---

func (s *Store) GetSetting(ctx context.Context, key string) (json.RawMessage, error) {
	var raw string
	err := s.db.QueryRowContext(ctx, `SELECT value_json FROM settings WHERE key = ?`, key).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return json.RawMessage(raw), nil
}

func (s *Store) SetSetting(ctx context.Context, key string, value json.RawMessage) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO settings (key, value_json, updated_at) VALUES (?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET value_json = excluded.value_json, updated_at = CURRENT_TIMESTAMP
	`, key, string(value))
	return err
}

// --- Assets ---

func (s *Store) GetAssetBySHA256(ctx context.Context, sha string) (model.Asset, error) {
	var a model.Asset
	err := s.db.QueryRowContext(ctx, `
		SELECT id, kind, sha256, filename, mime_type, size_bytes, thumb_path, created_at
		FROM assets WHERE sha256 = ?
	`, sha).Scan(&a.ID, &a.Kind, &a.SHA256, &a.Filename, &a.MimeType, &a.SizeBytes, &a.ThumbPath, &a.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Asset{}, ErrNotFound
	}
	return a, err
}

func (s *Store) GetAsset(ctx context.Context, id string) (model.Asset, error) {
	var a model.Asset
	err := s.db.QueryRowContext(ctx, `
		SELECT id, kind, sha256, filename, mime_type, size_bytes, thumb_path, created_at
		FROM assets WHERE id = ?
	`, id).Scan(&a.ID, &a.Kind, &a.SHA256, &a.Filename, &a.MimeType, &a.SizeBytes, &a.ThumbPath, &a.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Asset{}, ErrNotFound
	}
	return a, err
}

func (s *Store) CreateAsset(ctx context.Context, a model.Asset) (model.Asset, error) {
	if a.ID == "" {
		a.ID = uuid.NewString()
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO assets (id, kind, sha256, filename, mime_type, size_bytes, thumb_path)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, a.ID, a.Kind, a.SHA256, a.Filename, a.MimeType, a.SizeBytes, a.ThumbPath)
	if err != nil {
		return model.Asset{}, err
	}
	return s.GetAsset(ctx, a.ID)
}

func (s *Store) ListAssets(ctx context.Context, kind string) ([]model.Asset, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if kind != "" {
		rows, err = s.db.QueryContext(ctx, `
			SELECT id, kind, sha256, filename, mime_type, size_bytes, thumb_path, created_at
			FROM assets WHERE kind = ? ORDER BY created_at DESC
		`, kind)
	} else {
		rows, err = s.db.QueryContext(ctx, `
			SELECT id, kind, sha256, filename, mime_type, size_bytes, thumb_path, created_at
			FROM assets ORDER BY created_at DESC
		`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.Asset
	for rows.Next() {
		var a model.Asset
		if err := rows.Scan(&a.ID, &a.Kind, &a.SHA256, &a.Filename, &a.MimeType, &a.SizeBytes, &a.ThumbPath, &a.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	if out == nil {
		out = []model.Asset{}
	}
	return out, rows.Err()
}

func (s *Store) DeleteAsset(ctx context.Context, id string) (model.Asset, error) {
	a, err := s.GetAsset(ctx, id)
	if err != nil {
		return model.Asset{}, err
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM assets WHERE id = ?`, id)
	if err != nil {
		return model.Asset{}, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return model.Asset{}, ErrNotFound
	}
	return a, nil
}

// --- Helpers ---

type scanner interface {
	Scan(dest ...any) error
}

func scanHost(row scanner) (model.Host, error) {
	var h model.Host
	var dockerEnabledInt, dockerReadonlyInt int
	var metaJSON string
	var lastSeen sql.NullTime

	err := row.Scan(
		&h.ID, &h.Name, &h.Type, &h.LanIP, &h.TokenHash, &h.Status,
		&dockerEnabledInt, &dockerReadonlyInt, &metaJSON, &lastSeen, &h.CreatedAt,
	)
	if err != nil {
		return model.Host{}, err
	}
	h.DockerEnabled = dockerEnabledInt != 0
	h.DockerReadonly = dockerReadonlyInt != 0
	if lastSeen.Valid {
		t := lastSeen.Time
		h.LastSeenAt = &t
	}
	if metaJSON != "" {
		_ = json.Unmarshal([]byte(metaJSON), &h.Meta)
	}
	return h, nil
}

func scanService(row scanner) (model.Service, error) {
	var svc model.Service
	var hostID, containerName sql.NullString
	var widgetCfgStr, iconStyleStr, tagsStr string
	var isPublicInt int

	err := row.Scan(
		&svc.ID, &svc.GroupID, &hostID, &containerName, &svc.Name, &svc.Description,
		&svc.InternalURL, &svc.ExternalURL, &svc.CardSize, &svc.WidgetType, &widgetCfgStr,
		&svc.IconType, &svc.IconValue, &iconStyleStr, &svc.ProbeType, &svc.ProbeTarget,
		&tagsStr, &isPublicInt, &svc.SortOrder, &svc.CreatedAt, &svc.UpdatedAt,
	)
	if err != nil {
		return model.Service{}, err
	}
	svc.IsPublic = isPublicInt != 0
	if hostID.Valid {
		v := hostID.String
		svc.HostID = &v
	}
	if containerName.Valid {
		v := containerName.String
		svc.ContainerName = &v
	}
	if widgetCfgStr == "" {
		widgetCfgStr = "{}"
	}
	svc.WidgetConfig = json.RawMessage(widgetCfgStr)

	if iconStyleStr != "" {
		_ = json.Unmarshal([]byte(iconStyleStr), &svc.IconStyle)
	}
	if tagsStr != "" {
		_ = json.Unmarshal([]byte(tagsStr), &svc.Tags)
	}
	if svc.Tags == nil {
		svc.Tags = []string{}
	}
	return svc, nil
}

func normalizeServiceDefaults(svc model.Service) model.Service {
	if svc.CardSize == "" {
		svc.CardSize = "2x1"
	}
	if svc.WidgetType == "" {
		svc.WidgetType = "service"
	}
	if len(svc.WidgetConfig) == 0 {
		svc.WidgetConfig = json.RawMessage("{}")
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
	if svc.Tags == nil {
		svc.Tags = []string{}
	}
	return svc
}

func marshalServiceJSON(svc model.Service) (string, string, string, error) {
	widgetCfg := string(svc.WidgetConfig)
	if widgetCfg == "" {
		widgetCfg = "{}"
	}
	iconStyleBytes, err := json.Marshal(svc.IconStyle)
	if err != nil {
		return "", "", "", err
	}
	tagsBytes, err := json.Marshal(svc.Tags)
	if err != nil {
		return "", "", "", err
	}
	return widgetCfg, string(iconStyleBytes), string(tagsBytes), nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// --- Service Probe Samples (24h Uptime & SSL Certs) ---

func (s *Store) InsertProbeSample(ctx context.Context, sample model.ServiceProbeSample) error {
	var certDays any = nil
	if sample.CertDaysLeft != nil {
		certDays = *sample.CertDaysLeft
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO service_probe_samples (service_id, up, latency_ms, status_code, cert_days_left, ts_unix)
		VALUES (?, ?, ?, ?, ?, ?)
	`, sample.ServiceID, boolToInt(sample.Up), sample.LatencyMs, sample.StatusCode, certDays, sample.TSUnix)
	return err
}

func (s *Store) QueryProbeSamples(ctx context.Context, serviceID string, sinceUnix int64) ([]model.ServiceProbeSample, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, service_id, up, latency_ms, status_code, cert_days_left, ts_unix
		FROM service_probe_samples
		WHERE service_id = ? AND ts_unix >= ?
		ORDER BY ts_unix ASC
	`, serviceID, sinceUnix)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.ServiceProbeSample
	for rows.Next() {
		var item model.ServiceProbeSample
		var upInt int
		var certDays sql.NullInt64
		if err := rows.Scan(&item.ID, &item.ServiceID, &upInt, &item.LatencyMs, &item.StatusCode, &certDays, &item.TSUnix); err != nil {
			return nil, err
		}
		item.Up = upInt != 0
		if certDays.Valid {
			v := int(certDays.Int64)
			item.CertDaysLeft = &v
		}
		out = append(out, item)
	}
	if out == nil {
		out = []model.ServiceProbeSample{}
	}
	return out, rows.Err()
}

func (s *Store) PruneOldProbeSamples(ctx context.Context, beforeUnix int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM service_probe_samples WHERE ts_unix < ?`, beforeUnix)
	return err
}

// --- Alert Events ---

func (s *Store) InsertAlertEvent(ctx context.Context, ev model.AlertEvent) error {
	if ev.SentChannels == nil {
		ev.SentChannels = []string{}
	}
	chBytes, _ := json.Marshal(ev.SentChannels)
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO alert_events (rule_key, level, source, title, message, sent_channels_json)
		VALUES (?, ?, ?, ?, ?, ?)
	`, ev.RuleKey, ev.Level, ev.Source, ev.Title, ev.Message, string(chBytes)); err != nil {
		return err
	}
	// Keep only the latest 500 alert events
	_, _ = s.db.ExecContext(ctx, `
		DELETE FROM alert_events WHERE id NOT IN (SELECT id FROM alert_events ORDER BY id DESC LIMIT 500)
	`)
	return nil
}

func (s *Store) ListAlertEvents(ctx context.Context, limit int) ([]model.AlertEvent, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, rule_key, level, source, title, message, sent_channels_json, created_at
		FROM alert_events
		ORDER BY id DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.AlertEvent
	for rows.Next() {
		var ev model.AlertEvent
		var chStr string
		if err := rows.Scan(&ev.ID, &ev.RuleKey, &ev.Level, &ev.Source, &ev.Title, &ev.Message, &chStr, &ev.CreatedAt); err != nil {
			return nil, err
		}
		if chStr != "" {
			_ = json.Unmarshal([]byte(chStr), &ev.SentChannels)
		}
		if ev.SentChannels == nil {
			ev.SentChannels = []string{}
		}
		out = append(out, ev)
	}
	if out == nil {
		out = []model.AlertEvent{}
	}
	return out, rows.Err()
}

// --- Wake-on-LAN Devices ---

func (s *Store) ListWOLDevices(ctx context.Context) ([]model.WOLDevice, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, mac_addr, broadcast_ip, port, host_id, created_at
		FROM wol_devices ORDER BY created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []model.WOLDevice
	for rows.Next() {
		var d model.WOLDevice
		var hostID sql.NullString
		if err := rows.Scan(&d.ID, &d.Name, &d.MacAddr, &d.BroadcastIP, &d.Port, &hostID, &d.CreatedAt); err != nil {
			return nil, err
		}
		if hostID.Valid {
			v := hostID.String
			d.HostID = &v
		}
		out = append(out, d)
	}
	if out == nil {
		out = []model.WOLDevice{}
	}
	return out, rows.Err()
}

func (s *Store) GetWOLDevice(ctx context.Context, id string) (model.WOLDevice, error) {
	var d model.WOLDevice
	var hostID sql.NullString
	err := s.db.QueryRowContext(ctx, `
		SELECT id, name, mac_addr, broadcast_ip, port, host_id, created_at
		FROM wol_devices WHERE id = ?
	`, id).Scan(&d.ID, &d.Name, &d.MacAddr, &d.BroadcastIP, &d.Port, &hostID, &d.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.WOLDevice{}, ErrNotFound
	}
	if hostID.Valid {
		v := hostID.String
		d.HostID = &v
	}
	return d, err
}

func (s *Store) CreateWOLDevice(ctx context.Context, d model.WOLDevice) (model.WOLDevice, error) {
	if d.ID == "" {
		d.ID = uuid.NewString()
	}
	if d.BroadcastIP == "" {
		d.BroadcastIP = "255.255.255.255"
	}
	if d.Port <= 0 {
		d.Port = 9
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO wol_devices (id, name, mac_addr, broadcast_ip, port, host_id)
		VALUES (?, ?, ?, ?, ?, ?)
	`, d.ID, d.Name, d.MacAddr, d.BroadcastIP, d.Port, d.HostID)
	if err != nil {
		return model.WOLDevice{}, err
	}
	return s.GetWOLDevice(ctx, d.ID)
}

func (s *Store) DeleteWOLDevice(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM wol_devices WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
