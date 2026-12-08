import { useEffect, useState } from 'react';
import {
  Activity,
  Bell,
  Cloud,
  CloudRain,
  CloudSnow,
  Globe,
  Home,
  LayoutGrid,
  LogIn,
  LogOut,
  Moon,
  Network,
  Palette,
  Pencil,
  Plus,
  Search,
  Server,
  ShieldAlert,
  Sun,
  Trash2,
} from 'lucide-react';
import { api } from '../../api/client';
import { detectIsInternalHost } from '../../lib/network';
import { resolveEffectiveTheme, useAppStore } from '../../stores/useAppStore';
import { useDashboardStore } from '../../stores/useDashboardStore';
import { useFrpStore } from '../../stores/useFrpStore';
import { useHostsStore } from '../../stores/useHostsStore';
import type { NetworkMode } from '../../types/api';
import { SKIN_OPTIONS } from '../settings/AppearanceDrawer';

export function TopBar({
  readOnly = false,
  onGuestLogin,
}: {
  readOnly?: boolean;
  onGuestLogin?: () => void;
}) {
  const bootstrap = useAppStore((s) => s.bootstrap);
  const setAuthenticated = useAppStore((s) => s.setAuthenticated);
  const networkMode = useAppStore((s) => s.networkMode);
  const setNetworkMode = useAppStore((s) => s.setNetworkMode);
  const activeWorkspaceId = useAppStore((s) => s.activeWorkspaceId);
  const setActiveWorkspaceId = useAppStore((s) => s.setActiveWorkspaceId);
  const editMode = useAppStore((s) => s.editMode);
  const setEditMode = useAppStore((s) => s.setEditMode);
  const setHostsDrawerOpen = useAppStore((s) => s.setHostsDrawerOpen);
  const setAlertsDrawerOpen = useAppStore((s) => s.setAlertsDrawerOpen);
  const appearanceOpen = useAppStore((s) => s.appearanceOpen);
  const setAppearanceOpen = useAppStore((s) => s.setAppearanceOpen);
  const setCommandOpen = useAppStore((s) => s.setCommandOpen);
  const appearance = useAppStore((s) => s.appearance);
  const saveAppearance = useAppStore((s) => s.saveAppearance);
  const weather = useAppStore((s) => s.weather);

  const workspaces = useDashboardStore((s) => s.workspaces);
  const createWorkspace = useDashboardStore((s) => s.createWorkspace);
  const updateWorkspace = useDashboardStore((s) => s.updateWorkspace);
  const deleteWorkspace = useDashboardStore((s) => s.deleteWorkspace);

  const hosts = useHostsStore((s) => s.hosts);
  const frpOverview = useFrpStore((s) => s.overview);
  const openFrpDrawer = useFrpStore((s) => s.openDrawer);

  const [addingWs, setAddingWs] = useState(false);
  const [newWsName, setNewWsName] = useState('');
  const [clockText, setClockText] = useState(() => {
    const d = new Date();
    return `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`;
  });

  useEffect(() => {
    const t = window.setInterval(() => {
      const d = new Date();
      setClockText(`${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`);
    }, 15000);
    return () => window.clearInterval(t);
  }, []);

  const onlineHosts = hosts.filter((h) => h.status === 'online').length;
  const frpOnlineCount = (frpOverview?.tunnels || []).filter(
    (t) => t.status === 'running' || t.status === 'online'
  ).length;
  const localHost = hosts.find((h) => h.id === 'local') || hosts[0];
  const autoInternal = detectIsInternalHost(window.location.hostname, appearance.custom_domain_suffixes);
  const activeSkinName = SKIN_OPTIONS.find((s) => s.id === appearance.skin)?.name || '极简现代';
  const effectiveTheme = resolveEffectiveTheme(appearance, weather);

  const cycleNetworkMode = () => {
    const order: NetworkMode[] = ['auto', 'internal', 'external'];
    const next = order[(order.indexOf(networkMode) + 1) % order.length];
    setNetworkMode(next);
  };

  const networkLabel =
    networkMode === 'auto'
      ? `自动 · ${autoInternal ? '内网' : '外网'}`
      : networkMode === 'internal'
        ? '强制内网'
        : '强制外网';

  const handleCreateWs = async () => {
    const name = newWsName.trim();
    if (!name) return;
    await createWorkspace(name);
    setNewWsName('');
    setAddingWs(false);
  };

  const handleRenameWs = async (id: string, currentName: string, icon: string, sortOrder: number) => {
    const nextName = window.prompt('重命名工作区', currentName)?.trim();
    if (nextName && nextName !== currentName) {
      await updateWorkspace(id, nextName, icon, sortOrder);
    }
  };

  const toggleTheme = () => {
    const nextTheme = effectiveTheme === 'dark' ? 'light' : 'dark';
    void saveAppearance({ ...appearance, theme: nextTheme });
  };

  const WeatherMiniIcon =
    weather?.bucket === 2
      ? CloudRain
      : weather?.bucket === 3
        ? CloudSnow
        : weather?.bucket === 1
          ? Cloud
          : Sun;

  const handleLogout = async () => {
    await api.logout();
    setAuthenticated(false);
  };

  return (
    <header className="sticky top-0 z-30 px-4 sm:px-6 pt-3 pb-2">
      <div className="max-w-7xl mx-auto glass-panel px-4 py-2.5 flex flex-wrap items-center justify-between gap-3">
        {/* Left: Brand + Workspaces */}
        <div className="flex items-center gap-3 min-w-0 flex-wrap">
          <div className="flex items-center gap-2 pr-2">
            <div className="w-8 h-8 rounded-xl bg-sky-500/20 border border-sky-400/30 flex items-center justify-center text-sky-400">
              <LayoutGrid size={17} />
            </div>
            <span className="font-semibold tracking-tight text-sm sm:text-base">XM-Hub</span>
            {bootstrap?.auth_mode === 'none' && (
              <span
                title="当前 XM_AUTH_MODE=none，请确保处于可信局域网或前置反代鉴权之后"
                className="hidden md:inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] bg-amber-500/15 text-amber-300 border border-amber-500/25"
              >
                <ShieldAlert size={11} />
                无内置鉴权
              </span>
            )}
          </div>

          <nav className="flex items-center gap-1.5 flex-wrap">
            {workspaces.map((ws) => {
              const active = ws.id === activeWorkspaceId;
              return (
                <div key={ws.id} className="flex items-center">
                  <button
                    onClick={() => setActiveWorkspaceId(ws.id)}
                    onDoubleClick={() =>
                      editMode && void handleRenameWs(ws.id, ws.name, ws.icon, ws.sort_order)
                    }
                    className={`px-3 py-1.5 rounded-xl text-xs font-medium transition cursor-pointer flex items-center gap-1.5 border ${
                      active
                        ? 'bg-[var(--accent-soft)] text-[var(--text-primary)]'
                        : 'bg-[var(--surface-pill)] text-[var(--text-secondary)] hover:bg-[var(--surface-pill-hover)] border-transparent'
                    }`}
                    style={
                      active
                        ? { borderColor: 'color-mix(in srgb, var(--accent) 45%, transparent)' }
                        : undefined
                    }
                  >
                    <span>{ws.name}</span>
                    {editMode && workspaces.length > 1 && active && (
                      <span
                        onClick={(e) => {
                          e.stopPropagation();
                          if (window.confirm(`确定删除工作区「${ws.name}」及其所有分组和卡片？`)) {
                            void deleteWorkspace(ws.id);
                          }
                        }}
                        className="ml-1 text-rose-400 hover:text-rose-300"
                        title="删除工作区"
                      >
                        <Trash2 size={11} />
                      </span>
                    )}
                  </button>
                </div>
              );
            })}

            {editMode && !addingWs && (
              <button
                onClick={() => setAddingWs(true)}
                className="px-2 py-1.5 rounded-xl text-xs bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] text-[var(--text-secondary)] flex items-center gap-1 cursor-pointer"
                title="新建工作区"
              >
                <Plus size={13} />
              </button>
            )}
            {addingWs && (
              <div className="flex items-center gap-1">
                <input
                  autoFocus
                  value={newWsName}
                  onChange={(e) => setNewWsName(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') void handleCreateWs();
                    if (e.key === 'Escape') setAddingWs(false);
                  }}
                  placeholder="工作区名"
                  className="w-24 px-2 py-1 rounded-lg text-xs bg-[var(--input-bg)] border border-sky-400/50 focus:outline-none"
                />
                <button
                  onClick={() => void handleCreateWs()}
                  className="px-2 py-1 rounded-lg text-xs bg-sky-500 text-slate-950 font-medium cursor-pointer"
                >
                  添加
                </button>
              </div>
            )}
          </nav>
        </div>

        {/* Right: Controls */}
        <div className="flex items-center gap-2">
          {/* Cmd+K Search Trigger */}
          <button
            onClick={() => setCommandOpen(true)}
            className="px-2.5 py-1.5 rounded-xl text-xs bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] border border-[var(--card-border)] text-[var(--text-secondary)] flex items-center gap-1.5 transition cursor-pointer"
            title="打开全局命令面板 (Cmd+K / Ctrl+K)"
          >
            <Search size={13} />
            <span className="hidden lg:inline">搜索</span>
            <kbd className="px-1.5 py-0.2 rounded text-[10px] bg-[var(--input-bg)] border border-[var(--card-border)]">
              ⌘K
            </kbd>
          </button>

          {appearance.show_clock_weather && (
            <button
              onClick={() => setAppearanceOpen(true, 'ambient')}
              className="hidden md:flex items-center gap-1.5 px-2.5 py-1.5 rounded-xl text-xs bg-[var(--surface-pill)] border border-[var(--card-border)] tabular-nums cursor-pointer"
              title="点击配置时钟与天气城市"
            >
              <span className="font-medium">{clockText}</span>
              {weather?.available && (
                <>
                  <WeatherMiniIcon size={13} style={{ color: 'var(--accent)' }} />
                  <span className="text-[var(--text-secondary)]">{weather.temp_c.toFixed(0)}°</span>
                </>
              )}
            </button>
          )}

          {/* Network Mode Capsule */}
          <button
            onClick={cycleNetworkMode}
            title="点击切换内网 / 外网 / 自动识别"
            className="px-3 py-1.5 rounded-xl text-xs font-medium bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] border border-[var(--card-border)] flex items-center gap-1.5 transition cursor-pointer"
          >
            {networkMode === 'external' || (networkMode === 'auto' && !autoInternal) ? (
              <Globe size={13} className="text-indigo-400" />
            ) : (
              <Home size={13} className="text-emerald-400" />
            )}
            <span>{networkLabel}</span>
          </button>

          {!readOnly && (
            <>
              {/* Hosts Live Pill */}
              <button
                onClick={() => setHostsDrawerOpen(true)}
                className="px-3 py-1.5 rounded-xl text-xs font-medium bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] border border-[var(--card-border)] flex items-center gap-2 transition cursor-pointer"
              >
                <Server size={13} className="text-sky-400" />
                <span className="tabular-nums">
                  {onlineHosts}/{hosts.length} 在线
                </span>
                {localHost?.metrics && (
                  <span className="hidden sm:inline-flex items-center gap-1 text-[11px] text-[var(--text-secondary)] tabular-nums border-l border-[var(--card-border)] pl-2">
                    <Activity size={11} className="text-emerald-400" />
                    {localHost.metrics.cpu_pct.toFixed(0)}%
                  </span>
                )}
              </button>

              {/* FRP Tunnels Pill */}
              <button
                onClick={() => openFrpDrawer('tunnels')}
                title="打开 FRP 内网穿透与流量面板"
                className="px-2.5 py-1.5 rounded-xl text-xs font-medium bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] border border-[var(--card-border)] flex items-center gap-1.5 transition cursor-pointer"
              >
                <Network
                  size={13}
                  className={frpOverview?.frpc_ok ? 'text-emerald-400' : 'text-[var(--text-secondary)]'}
                />
                <span>FRP</span>
                {frpOverview?.configured && (
                  <span className="hidden sm:inline text-[11px] text-[var(--text-secondary)] tabular-nums">
                    {frpOnlineCount}
                  </span>
                )}
              </button>

              {/* Alerts Bell */}
              <button
                onClick={() => setAlertsDrawerOpen(true)}
                title="告警通知与历史"
                className="p-2 rounded-xl bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] border border-[var(--card-border)] text-[var(--text-secondary)] cursor-pointer"
              >
                <Bell size={14} />
              </button>

              {/* Edit Mode Toggle */}
              <button
                onClick={() => setEditMode(!editMode)}
                className={`px-2.5 py-1.5 rounded-xl text-xs font-medium flex items-center gap-1.5 transition cursor-pointer border ${
                  editMode
                    ? 'bg-sky-500 text-slate-950 border-sky-400'
                    : 'bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] text-[var(--text-secondary)] border-[var(--card-border)]'
                }`}
                title="切换编辑与拖拽排序模式"
              >
                <Pencil size={13} />
                <span className="hidden md:inline">{editMode ? '完成编辑' : '编辑'}</span>
              </button>
            </>
          )}

          {/* Light / Dark */}
          <button
            onClick={toggleTheme}
            className="p-2 rounded-xl bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] border border-[var(--card-border)] text-[var(--text-secondary)] cursor-pointer"
            title={effectiveTheme === 'dark' ? '切换浅色模式' : '切换深色模式'}
          >
            {effectiveTheme === 'dark' ? <Sun size={14} /> : <Moon size={14} />}
          </button>

          {!readOnly && (
            <>
              {/* Appearance Popover Toggle */}
              <button
                onClick={() => setAppearanceOpen(!appearanceOpen)}
                className={`px-2.5 py-1.5 rounded-xl border text-xs font-medium flex items-center gap-1.5 cursor-pointer transition ${
                  appearanceOpen
                    ? 'bg-[var(--accent-soft)] text-[var(--text-primary)]'
                    : 'bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] text-[var(--text-secondary)] border-[var(--card-border)]'
                }`}
                style={appearanceOpen ? { borderColor: 'var(--accent)' } : undefined}
                title="切换视觉风格与外观设置"
              >
                <Palette size={14} style={{ color: 'var(--accent)' }} />
                <span className="hidden sm:inline">风格 · {activeSkinName}</span>
              </button>

              {/* Logout */}
              {bootstrap?.auth_mode === 'local' && (
                <button
                  onClick={() => void handleLogout()}
                  className="p-2 rounded-xl bg-[var(--surface-pill)] hover:bg-rose-500/20 border border-[var(--card-border)] text-[var(--text-secondary)] hover:text-rose-300 cursor-pointer"
                  title="退出登录"
                >
                  <LogOut size={14} />
                </button>
              )}
            </>
          )}

          {readOnly && onGuestLogin && (
            <button
              onClick={onGuestLogin}
              className="px-3 py-1.5 rounded-xl text-xs font-medium text-white flex items-center gap-1.5 cursor-pointer"
              style={{ backgroundColor: 'var(--accent)' }}
            >
              <LogIn size={13} />
              <span>登录管理</span>
            </button>
          )}
        </div>
      </div>
    </header>
  );
}
