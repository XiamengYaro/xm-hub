-- Rebuild services table to expand widget_type CHECK constraint and add is_public column.
CREATE TABLE IF NOT EXISTS services_new (
    id TEXT PRIMARY KEY,
    group_id TEXT NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    host_id TEXT REFERENCES hosts(id) ON DELETE SET NULL,
    container_name TEXT,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    internal_url TEXT NOT NULL DEFAULT '',
    external_url TEXT NOT NULL DEFAULT '',
    card_size TEXT NOT NULL DEFAULT '2x1' CHECK(card_size IN ('1x1', '2x1', '2x2')),
    widget_type TEXT NOT NULL DEFAULT 'service' CHECK(widget_type IN ('service', 'host_stats', 'clock_weather', 'frp_stats', 'notes')),
    widget_config_json TEXT NOT NULL DEFAULT '{}',
    icon_type TEXT NOT NULL DEFAULT 'lucide',
    icon_value TEXT NOT NULL DEFAULT 'Globe',
    icon_style_json TEXT NOT NULL DEFAULT '{}',
    probe_type TEXT NOT NULL DEFAULT 'none' CHECK(probe_type IN ('none', 'http', 'tcp')),
    probe_target TEXT NOT NULL DEFAULT '',
    tags_json TEXT NOT NULL DEFAULT '[]',
    is_public INTEGER NOT NULL DEFAULT 0,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO services_new (
    id, group_id, host_id, container_name, name, description,
    internal_url, external_url, card_size, widget_type, widget_config_json,
    icon_type, icon_value, icon_style_json, probe_type, probe_target,
    tags_json, is_public, sort_order, created_at, updated_at
)
SELECT
    id, group_id, host_id, container_name, name, description,
    internal_url, external_url, card_size, widget_type, widget_config_json,
    icon_type, icon_value, icon_style_json, probe_type, probe_target,
    tags_json, 0, sort_order, created_at, updated_at
FROM services;

DROP TABLE services;
ALTER TABLE services_new RENAME TO services;
CREATE INDEX IF NOT EXISTS idx_services_group_sort ON services(group_id, sort_order);

CREATE TABLE IF NOT EXISTS service_probe_samples (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    service_id TEXT NOT NULL REFERENCES services(id) ON DELETE CASCADE,
    up INTEGER NOT NULL,
    latency_ms INTEGER NOT NULL DEFAULT 0,
    status_code INTEGER NOT NULL DEFAULT 0,
    cert_days_left INTEGER,
    ts_unix INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_probe_samples_svc_ts ON service_probe_samples(service_id, ts_unix);

CREATE TABLE IF NOT EXISTS alert_events (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    rule_key TEXT NOT NULL,
    level TEXT NOT NULL CHECK(level IN ('info', 'warn', 'critical')),
    source TEXT NOT NULL,
    title TEXT NOT NULL,
    message TEXT NOT NULL,
    sent_channels_json TEXT NOT NULL DEFAULT '[]',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_alert_events_created ON alert_events(created_at DESC);

CREATE TABLE IF NOT EXISTS wol_devices (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    mac_addr TEXT NOT NULL,
    broadcast_ip TEXT NOT NULL DEFAULT '255.255.255.255',
    port INTEGER NOT NULL DEFAULT 9,
    host_id TEXT REFERENCES hosts(id) ON DELETE SET NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
