export type AuthMode = 'local' | 'none';
export type NetworkMode = 'auto' | 'internal' | 'external';
export type CardSize = '1x1' | '2x1' | '2x2';
export type WidgetType = 'service' | 'host_stats' | 'clock_weather' | 'frp_stats' | 'notes';
export type IconType = 'lucide' | 'text' | 'upload' | 'favicon' | 'library';
export type ProbeType = 'none' | 'http' | 'tcp';

export type SkinId = 'minimal-bento' | 'pure-clean' | 'swiss-compact' | 'liquid-glass' | 'cyber-ambient';

export interface AppearanceSettings {
  skin: SkinId;
  theme: 'dark' | 'light' | 'auto';
  accent_color: string;
  glass_blur: number;
  card_opacity: number;
  scrim_opacity: number;
  border_radius: 'sm' | 'md' | 'lg' | 'xl';
  bg_type: 'skin' | 'gradient' | 'image' | 'slideshow' | 'video' | 'shader';
  bg_preset: string;
  bg_image_url: string;
  bg_slideshow_urls: string[];
  bg_slideshow_minutes: number;
  bg_video_url: string;
  bg_video_poster_url: string;
  shader_colors: string[];
  shader_speed: number;
  ambient_day_night: boolean;
  ambient_weather: boolean;
  weather_city: string;
  weather_lat: number;
  weather_lon: number;
  show_clock_weather: boolean;
  power_saver: boolean;
  custom_domain_suffixes: string[];
  custom_css: string;
  custom_shader: string;
}

export interface AssetItem {
  id: string;
  kind: 'icon' | 'wallpaper' | 'video';
  sha256: string;
  filename: string;
  mime_type: string;
  size_bytes: number;
  thumb_path?: string;
  url: string;
  thumb_url?: string;
  created_at: string;
}

export interface IconLibraryItem {
  slug: string;
  name: string;
  category: string;
  keywords: string[];
  preview_url: string;
}

export interface WeatherData {
  available: boolean;
  lat: number;
  lon: number;
  temp_c: number;
  humidity: number;
  wind_kmh: number;
  weather_code: number;
  bucket: 0 | 1 | 2 | 3;
  label: string;
  is_day: boolean;
  sunrise?: string;
  sunset?: string;
  updated_at: number;
}

export interface CityOption {
  name: string;
  admin1?: string;
  country?: string;
  latitude: number;
  longitude: number;
}

export interface BootstrapState {
  initialized: boolean;
  auth_mode: AuthMode;
  authenticated: boolean;
  version: string;
  appearance: AppearanceSettings;
  guest_enabled?: boolean;
  guest_title?: string;
  safe_mode_hint: string;
}

export interface HostMeta {
  os: string;
  platform: string;
  platform_version: string;
  arch: string;
  hostname: string;
  cpu_model: string;
  cpu_cores: number;
  agent_version: string;
  lan_ip?: string;
}

export interface DiskMetric {
  mount: string;
  device: string;
  fstype: string;
  used_bytes: number;
  total_bytes: number;
  used_pct: number;
}

export interface HostMetrics {
  host_id?: string;
  cpu_pct: number;
  cpu_cores: number;
  load1: number;
  mem_used: number;
  mem_total: number;
  mem_pct: number;
  disk_pct: number;
  disks: DiskMetric[];
  net_rx_bps: number;
  net_tx_bps: number;
  uptime_sec: number;
  temp_c?: number | null;
  ts: number;
}

export interface Host {
  id: string;
  name: string;
  type: 'local' | 'agent' | 'probe_only';
  lan_ip: string;
  status: 'online' | 'offline';
  docker_enabled: boolean;
  docker_readonly: boolean;
  meta: HostMeta;
  last_seen_at?: string | null;
  created_at: string;
  metrics?: HostMetrics;
  containers_count: number;
}

export interface PortMapping {
  ip?: string;
  private_port: number;
  public_port?: number;
  type: string;
}

export interface XMDockerMeta {
  enable: boolean;
  name?: string;
  group?: string;
  icon?: string;
  url_internal?: string;
  url_external?: string;
  protected?: boolean;
}

export interface ContainerInfo {
  id: string;
  short_id: string;
  name: string;
  image: string;
  state: string;
  status: string;
  created: number;
  ports: PortMapping[];
  labels?: Record<string, string>;
  protected: boolean;
  xm_meta?: XMDockerMeta;
  adopted_service_id?: string;
}

export interface DockerSnapshot {
  host_id: string;
  docker_enabled: boolean;
  docker_readonly: boolean;
  containers: ContainerInfo[];
}

export interface Workspace {
  id: string;
  name: string;
  icon: string;
  sort_order: number;
  created_at: string;
}

export interface Group {
  id: string;
  workspace_id: string;
  name: string;
  collapsed: boolean;
  sort_order: number;
  created_at: string;
}

export interface IconStyle {
  bg_color?: string;
  padding?: number;
  border_radius?: number;
  dark_mode_filter?: string;
}

export interface Service {
  id: string;
  group_id: string;
  host_id?: string | null;
  container_name?: string | null;
  name: string;
  description: string;
  internal_url: string;
  external_url: string;
  card_size: CardSize;
  widget_type: WidgetType;
  widget_config: Record<string, unknown>;
  icon_type: IconType;
  icon_value: string;
  icon_style: IconStyle;
  probe_type: ProbeType;
  probe_target: string;
  is_public?: boolean;
  tags: string[];
  sort_order: number;
  created_at: string;
  updated_at: string;
}

export interface ProbeResult {
  service_id: string;
  up: boolean;
  latency_ms: number;
  status_code?: number;
  cert_days_left?: number | null;
  checked_at: number;
  error?: string;
}

export interface HostMetricSample {
  id: number;
  host_id: string;
  cpu_pct: number;
  mem_pct: number;
  disk_pct: number;
  net_rx_bps: number;
  net_tx_bps: number;
  temp_c: number;
  ts_unix: number;
}

export interface DashboardPayload {
  workspaces: Workspace[];
  groups: Group[];
  services: Service[];
  probes: Record<string, ProbeResult>;
  hosts: Host[];
  appearance: AppearanceSettings;
}

export interface CreateHostResponse {
  host: Host;
  token?: string;
  install_commands?: Record<string, string>;
}

export interface WSMessage<T = unknown> {
  type: string;
  req_id?: string;
  ts: number;
  payload: T;
}

export interface FrpEndpointPublicConfig {
  enabled: boolean;
  host_id: string;
  url: string;
  username: string;
  has_password: boolean;
}

export interface FrpConfig {
  enabled: boolean;
  frpc: FrpEndpointPublicConfig;
  frps: FrpEndpointPublicConfig;
  protected_proxies: string[];
  default_domain_suffix: string;
  public_host: string;
}

export interface FrpEndpointUpdate {
  enabled: boolean;
  host_id: string;
  url: string;
  username: string;
  password?: string;
  clear_password?: boolean;
}

export interface FrpConfigUpdate {
  enabled: boolean;
  frpc: FrpEndpointUpdate;
  frps: FrpEndpointUpdate;
  protected_proxies: string[];
  default_domain_suffix: string;
  public_host: string;
}

export interface FrpsServerInfo {
  version: string;
  bind_port: number;
  vhost_http_port: number;
  vhost_https_port: number;
  total_traffic_in: number;
  total_traffic_out: number;
  today_traffic_in: number;
  today_traffic_out: number;
  cur_conns: number;
  client_counts: number;
  max_pool_count: number;
  max_ports_per_client: number;
  proxy_type_count: Record<string, number>;
}

export interface FrpClientInfo {
  client_id: string;
  run_id?: string;
  user?: string;
  hostname?: string;
  client_ip?: string;
  version?: string;
  wire_protocol?: string;
  online: boolean;
  first_connected_at?: number;
  last_connected_at?: number;
}

export interface FrpTunnel {
  name: string;
  type: string;
  source: string;
  editable: boolean;
  protected: boolean;
  status: string;
  err?: string;
  local_ip: string;
  local_port: number;
  remote_port?: number;
  custom_domains?: string[];
  subdomain?: string;
  bandwidth_limit?: string;
  bandwidth_limit_mode?: string;
  load_balancer_group?: string;
  health_check_type?: string;
  host_header_rewrite?: string;
  plugin?: string;
  remote_addr?: string;
  client_id?: string;
  client_hostname?: string;
  client_ip?: string;
  today_traffic_in: number;
  today_traffic_out: number;
  cur_conns: number;
  last_start_time?: string;
  last_close_time?: string;
  matched_service_id?: string;
  matched_service_name?: string;
}

export interface FrpOverview {
  configured: boolean;
  frpc_ok: boolean;
  frpc_error?: string;
  frps_ok: boolean;
  frps_error?: string;
  frpc_host_id?: string;
  frps_host_id?: string;
  server_info?: FrpsServerInfo;
  clients: FrpClientInfo[];
  tunnels: FrpTunnel[];
  default_domain_suffix: string;
  public_host: string;
  updated_at: number;
}

export interface FrpProxyInput {
  name: string;
  type: 'http' | 'https' | 'tcp' | 'udp';
  local_ip: string;
  local_port: number;
  remote_port?: number;
  custom_domains?: string[];
  bandwidth_limit?: string;
  sync_service_id?: string;
}

export interface FrpTraffic {
  name: string;
  traffic_in: number[];
  traffic_out: number[];
}

export interface FrpSnapshot {
  filename: string;
  created_at: string;
  proxy_count: number;
  size_bytes: number;
}

export interface FrpRestoreResult {
  restored: number;
  skipped: number;
  failed: string[];
}

export interface FrpTestResult {
  frpc_ok: boolean;
  frpc_message: string;
  frpc_count: number;
  frps_ok: boolean;
  frps_message: string;
  frps_version?: string;
}

export interface FrpTunnelDraft {
  name?: string;
  type?: 'http' | 'https' | 'tcp' | 'udp';
  local_ip?: string;
  local_port?: number;
  remote_port?: number;
  domain?: string;
  bandwidth_limit?: string;
  sync_service_id?: string;
}

export interface ServiceUptimeBucket {
  ts_unix: number;
  status: 'up' | 'down' | 'partial' | 'unknown';
  up_count: number;
  total_count: number;
  avg_latency_ms: number;
}

export interface ServiceUptimeResponse {
  service_id: string;
  uptime_pct: number;
  sample_count: number;
  cert_days_left?: number | null;
  buckets: ServiceUptimeBucket[];
}

export interface AlertConfig {
  enabled: boolean;
  cooldown_minutes: number;
  cpu_threshold: number;
  mem_threshold: number;
  disk_threshold: number;
  cert_warn_days: number;
  notify_service_down: boolean;
  notify_host_offline: boolean;
  notify_frp_offline: boolean;
  notify_recovery: boolean;
  feishu_enabled: boolean;
  feishu_webhook_masked?: string;
  has_feishu_webhook?: boolean;
  has_feishu_secret?: boolean;
  wecom_enabled: boolean;
  wecom_webhook_masked?: string;
  has_wecom_webhook?: boolean;
  bark_enabled: boolean;
  bark_url_masked?: string;
  has_bark_url?: boolean;
  telegram_enabled: boolean;
  telegram_chat_id?: string;
  has_telegram_token?: boolean;
  webhook_enabled: boolean;
  webhook_url_masked?: string;
  has_webhook_url?: boolean;
}

export interface AlertConfigUpdate {
  enabled: boolean;
  cooldown_minutes: number;
  cpu_threshold: number;
  mem_threshold: number;
  disk_threshold: number;
  cert_warn_days: number;
  notify_service_down: boolean;
  notify_host_offline: boolean;
  notify_frp_offline: boolean;
  notify_recovery: boolean;
  feishu_enabled: boolean;
  feishu_webhook?: string;
  feishu_secret?: string;
  clear_feishu_webhook?: boolean;
  clear_feishu_secret?: boolean;
  wecom_enabled: boolean;
  wecom_webhook?: string;
  clear_wecom_webhook?: boolean;
  bark_enabled: boolean;
  bark_url?: string;
  clear_bark_url?: boolean;
  telegram_enabled: boolean;
  telegram_bot_token?: string;
  telegram_chat_id?: string;
  clear_telegram_token?: boolean;
  webhook_enabled: boolean;
  webhook_url?: string;
  clear_webhook_url?: boolean;
}

export interface AlertEvent {
  id: number;
  rule_key: string;
  level: 'info' | 'warn' | 'critical';
  source: string;
  title: string;
  message: string;
  sent_channels: string[];
  created_at: string;
}

export interface ContainerStat {
  id: string;
  name: string;
  cpu_pct: number;
  mem_used: number;
  mem_limit: number;
  mem_pct: number;
  net_rx: number;
  net_tx: number;
}

export interface WOLDevice {
  id: string;
  name: string;
  mac_addr: string;
  broadcast_ip: string;
  port: number;
  host_id?: string | null;
  created_at: string;
}

export interface GuestModeSettings {
  enabled: boolean;
  title: string;
}

export interface GuestDashboardResponse {
  guest: boolean;
  guest_title: string;
  workspaces: Workspace[];
  groups: Group[];
  services: Service[];
  probes: Record<string, ProbeResult>;
  appearance: AppearanceSettings;
}
