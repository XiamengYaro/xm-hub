import type {
  AlertConfig,
  AlertConfigUpdate,
  AlertEvent,
  AppearanceSettings,
  AssetItem,
  BootstrapState,
  CityOption,
  ContainerStat,
  CreateHostResponse,
  DashboardPayload,
  DockerSnapshot,
  FrpConfig,
  FrpConfigUpdate,
  FrpOverview,
  FrpProxyInput,
  FrpRestoreResult,
  FrpSnapshot,
  FrpTestResult,
  FrpTraffic,
  Group,
  GuestDashboardResponse,
  GuestModeSettings,
  Host,
  HostMetricSample,
  IconLibraryItem,
  Service,
  ServiceUptimeResponse,
  WeatherData,
  WOLDevice,
  Workspace,
} from '../types/api';

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

let unauthorizedHandler: (() => void) | null = null;
export function onUnauthorized(cb: () => void) {
  unauthorizedHandler = cb;
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  if (init.body && !(init.body instanceof FormData) && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json');
  }

  const res = await fetch(path, {
    ...init,
    headers,
    credentials: 'same-origin',
  });

  if (res.status === 401 && unauthorizedHandler && !path.startsWith('/api/auth/')) {
    unauthorizedHandler();
  }

  const text = await res.text();
  const data = text ? JSON.parse(text) : {};
  if (!res.ok) {
    throw new ApiError(res.status, data?.error || `HTTP ${res.status}`);
  }
  return data as T;
}

export const api = {
  bootstrap: () => request<BootstrapState>('/api/system/bootstrap'),
  setup: (username: string, password: string) =>
    request<{ ok: boolean; username: string }>('/api/auth/setup', {
      method: 'POST',
      body: JSON.stringify({ username, password }),
    }),
  login: (username: string, password: string) =>
    request<{ ok: boolean; username: string }>('/api/auth/login', {
      method: 'POST',
      body: JSON.stringify({ username, password }),
    }),
  logout: () => request<{ ok: boolean }>('/api/auth/logout', { method: 'POST' }),

  dashboard: () => request<DashboardPayload>('/api/dashboard'),

  createWorkspace: (payload: { name: string; icon?: string; sort_order?: number }) =>
    request<Workspace>('/api/workspaces', { method: 'POST', body: JSON.stringify(payload) }),
  updateWorkspace: (id: string, payload: { name: string; icon: string; sort_order: number }) =>
    request<Workspace>(`/api/workspaces/${id}`, { method: 'PATCH', body: JSON.stringify(payload) }),
  deleteWorkspace: (id: string) => request<{ ok: boolean }>(`/api/workspaces/${id}`, { method: 'DELETE' }),

  createGroup: (payload: { workspace_id: string; name: string; sort_order?: number }) =>
    request<Group>('/api/groups', { method: 'POST', body: JSON.stringify(payload) }),
  updateGroup: (id: string, payload: { name: string; collapsed: boolean; sort_order: number }) =>
    request<Group>(`/api/groups/${id}`, { method: 'PATCH', body: JSON.stringify(payload) }),
  deleteGroup: (id: string) => request<{ ok: boolean }>(`/api/groups/${id}`, { method: 'DELETE' }),

  createService: (payload: Partial<Service>) =>
    request<Service>('/api/services', { method: 'POST', body: JSON.stringify(payload) }),
  updateService: (id: string, payload: Partial<Service>) =>
    request<Service>(`/api/services/${id}`, { method: 'PATCH', body: JSON.stringify(payload) }),
  deleteService: (id: string) => request<{ ok: boolean }>(`/api/services/${id}`, { method: 'DELETE' }),
  reorderServices: (items: { id: string; group_id: string; sort_order: number }[]) =>
    request<{ ok: boolean }>('/api/services/reorder', { method: 'PUT', body: JSON.stringify({ items }) }),

  listHosts: () => request<Host[]>('/api/hosts'),
  createHost: (payload: { name: string; type: 'agent' | 'probe_only'; lan_ip: string }) =>
    request<CreateHostResponse>('/api/hosts', { method: 'POST', body: JSON.stringify(payload) }),
  updateHost: (id: string, payload: { name: string; lan_ip: string }) =>
    request<Host>(`/api/hosts/${id}`, { method: 'PATCH', body: JSON.stringify(payload) }),
  deleteHost: (id: string) => request<{ ok: boolean }>(`/api/hosts/${id}`, { method: 'DELETE' }),
  rotateHostToken: (id: string) =>
    request<{ token: string; install_commands: Record<string, string> }>(`/api/hosts/${id}/rotate-token`, {
      method: 'POST',
    }),
  hostMetrics: (id: string, range: '1h' | '24h' = '1h') =>
    request<HostMetricSample[]>(`/api/hosts/${id}/metrics?range=${range}`),

  listContainers: (hostId: string) => request<DockerSnapshot>(`/api/hosts/${hostId}/containers`),
  containerAction: (hostId: string, cid: string, action: 'start' | 'stop' | 'restart') =>
    request<{ ok: boolean; error?: string }>(`/api/hosts/${hostId}/containers/${encodeURIComponent(cid)}/${action}`, {
      method: 'POST',
    }),

  updateAppearance: (payload: AppearanceSettings) =>
    request<AppearanceSettings>('/api/settings/appearance', {
      method: 'PUT',
      body: JSON.stringify(payload),
    }),

  listAssets: (kind?: string) =>
    request<AssetItem[]>(kind ? `/api/assets?kind=${encodeURIComponent(kind)}` : '/api/assets'),
  uploadAsset: (kind: 'icon' | 'wallpaper' | 'video', file: File, poster?: Blob | null) => {
    const fd = new FormData();
    fd.append('kind', kind);
    fd.append('file', file);
    if (poster) {
      fd.append('poster', poster, 'poster.webp');
    }
    return request<AssetItem>('/api/assets/upload', { method: 'POST', body: fd });
  },
  deleteAsset: (id: string) => request<{ ok: boolean }>(`/api/assets/${id}`, { method: 'DELETE' }),
  fetchFavicon: (url: string) =>
    request<AssetItem>('/api/icons/fetch-favicon', { method: 'POST', body: JSON.stringify({ url }) }),
  searchIconLibrary: (q: string) =>
    request<IconLibraryItem[]>(`/api/icons/library?q=${encodeURIComponent(q)}`),
  cacheLibraryIcon: (slug: string) =>
    request<AssetItem>('/api/icons/library/cache', { method: 'POST', body: JSON.stringify({ slug }) }),

  getWeather: (lat: number, lon: number) =>
    request<WeatherData>(`/api/weather?lat=${encodeURIComponent(lat)}&lon=${encodeURIComponent(lon)}`),
  geocodeCity: (q: string) =>
    request<CityOption[]>(`/api/weather/geocode?q=${encodeURIComponent(q)}`),

  importBackupJSON: (snapshot: unknown, mode: 'replace' | 'merge' = 'replace') =>
    request<{ ok: boolean; summary: { workspaces: number; groups: number; services: number; hosts: number; assets: number } }>(
      `/api/backup/json?mode=${mode}`,
      { method: 'POST', body: JSON.stringify(snapshot) }
    ),
  importBackupZIP: (file: File) => {
    const fd = new FormData();
    fd.append('file', file);
    return request<{ ok: boolean; summary: { workspaces: number; groups: number; services: number; hosts: number; assets: number } }>(
      '/api/backup/zip',
      { method: 'POST', body: fd }
    );
  },

  frpOverview: () => request<FrpOverview>('/api/frp/overview'),
  frpGetConfig: () => request<FrpConfig>('/api/frp/config'),
  frpSaveConfig: (payload: FrpConfigUpdate) =>
    request<FrpConfig>('/api/frp/config', { method: 'PUT', body: JSON.stringify(payload) }),
  frpTestConnection: (payload: FrpConfigUpdate) =>
    request<FrpTestResult>('/api/frp/test', { method: 'POST', body: JSON.stringify(payload) }),
  frpCreateProxy: (payload: FrpProxyInput) =>
    request<{ ok: boolean }>('/api/frp/proxies', { method: 'POST', body: JSON.stringify(payload) }),
  frpUpdateProxy: (name: string, payload: FrpProxyInput) =>
    request<{ ok: boolean }>(`/api/frp/proxies/${encodeURIComponent(name)}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    }),
  frpDeleteProxy: (name: string) =>
    request<{ ok: boolean }>(`/api/frp/proxies/${encodeURIComponent(name)}`, { method: 'DELETE' }),
  frpTraffic: (name: string) =>
    request<FrpTraffic>(`/api/frp/traffic/${encodeURIComponent(name)}`),
  frpClearOffline: () =>
    request<{ ok: boolean }>('/api/frp/frps/offline', { method: 'DELETE' }),
  frpListSnapshots: () => request<FrpSnapshot[]>('/api/frp/snapshots'),
  frpCreateSnapshot: () =>
    request<FrpSnapshot>('/api/frp/snapshots', { method: 'POST' }),
  frpRestoreSnapshot: (filename: string) =>
    request<FrpRestoreResult>(`/api/frp/snapshots/${encodeURIComponent(filename)}/restore`, {
      method: 'POST',
    }),

  serviceUptime: (id: string) =>
    request<ServiceUptimeResponse>(`/api/services/${encodeURIComponent(id)}/uptime`),

  containerLogs: (hostId: string, cid: string, tail = 200) =>
    request<{ container_id: string; logs: string; error?: string }>(
      `/api/hosts/${encodeURIComponent(hostId)}/containers/${encodeURIComponent(cid)}/logs?tail=${tail}`
    ),
  containerStats: (hostId: string) =>
    request<{ stats: ContainerStat[]; error?: string }>(
      `/api/hosts/${encodeURIComponent(hostId)}/containers/stats`
    ),

  getAlertConfig: () => request<AlertConfig>('/api/alerts/config'),
  saveAlertConfig: (payload: AlertConfigUpdate) =>
    request<AlertConfig>('/api/alerts/config', { method: 'PUT', body: JSON.stringify(payload) }),
  testAlert: () => request<{ ok: boolean; error?: string }>('/api/alerts/test', { method: 'POST' }),
  listAlertEvents: (limit = 50) =>
    request<AlertEvent[]>(`/api/alerts/events?limit=${limit}`),

  listWOLDevices: () => request<WOLDevice[]>('/api/wol/devices'),
  createWOLDevice: (payload: { name: string; mac_addr: string; broadcast_ip?: string; port?: number; host_id?: string | null }) =>
    request<WOLDevice>('/api/wol/devices', { method: 'POST', body: JSON.stringify(payload) }),
  deleteWOLDevice: (id: string) =>
    request<{ ok: boolean }>(`/api/wol/devices/${encodeURIComponent(id)}`, { method: 'DELETE' }),
  wakeWOLDevice: (id: string) =>
    request<{ ok: boolean; device: WOLDevice }>(`/api/wol/devices/${encodeURIComponent(id)}/wake`, { method: 'POST' }),

  getGuestSettings: () => request<GuestModeSettings>('/api/settings/guest'),
  saveGuestSettings: (payload: GuestModeSettings) =>
    request<GuestModeSettings>('/api/settings/guest', { method: 'PUT', body: JSON.stringify(payload) }),
  guestDashboard: () => request<GuestDashboardResponse>('/api/guest/dashboard'),
};
