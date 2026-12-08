import { useEffect, useMemo, useRef, useState } from 'react';
import {
  Archive,
  Bell,
  Box,
  ExternalLink,
  Globe,
  Home,
  LayoutGrid,
  Moon,
  Network,
  Palette,
  Pencil,
  Play,
  RotateCw,
  Search,
  Server,
  Square,
  Sun,
} from 'lucide-react';
import { ServiceIcon } from '../../components/ServiceIcon';
import { resolveServiceUrl } from '../../lib/network';
import { fuzzyMatch } from '../../lib/pinyin';
import { useAppStore } from '../../stores/useAppStore';
import { useDashboardStore } from '../../stores/useDashboardStore';
import { useFrpStore } from '../../stores/useFrpStore';
import { useHostsStore } from '../../stores/useHostsStore';
import { SKIN_OPTIONS } from '../settings/AppearanceDrawer';

interface CommandItem {
  id: string;
  section: 'service' | 'docker' | 'action' | 'web';
  title: string;
  subtitle?: string;
  badge?: string;
  badgeTone?: 'ok' | 'err' | 'accent' | 'neutral';
  icon: React.ReactNode;
  run: () => void | Promise<void>;
}

const SEARCH_ENGINES = [
  { id: 'google', name: 'Google 搜索', url: (q: string) => `https://www.google.com/search?q=${encodeURIComponent(q)}` },
  { id: 'bing', name: 'Bing 搜索', url: (q: string) => `https://www.bing.com/search?q=${encodeURIComponent(q)}` },
  { id: 'baidu', name: '百度搜索', url: (q: string) => `https://www.baidu.com/s?wd=${encodeURIComponent(q)}` },
  { id: 'github', name: 'GitHub 搜索', url: (q: string) => `https://github.com/search?q=${encodeURIComponent(q)}` },
  { id: 'dockerhub', name: 'Docker Hub', url: (q: string) => `https://hub.docker.com/search?q=${encodeURIComponent(q)}` },
];

export function CommandPalette() {
  const open = useAppStore((s) => s.commandOpen);
  const setOpen = useAppStore((s) => s.setCommandOpen);
  const networkMode = useAppStore((s) => s.networkMode);
  const setNetworkMode = useAppStore((s) => s.setNetworkMode);
  const editMode = useAppStore((s) => s.editMode);
  const setEditMode = useAppStore((s) => s.setEditMode);
  const setHostsDrawerOpen = useAppStore((s) => s.setHostsDrawerOpen);
  const setAppearanceOpen = useAppStore((s) => s.setAppearanceOpen);
  const setActiveWorkspaceId = useAppStore((s) => s.setActiveWorkspaceId);
  const appearance = useAppStore((s) => s.appearance);
  const saveAppearance = useAppStore((s) => s.saveAppearance);

  const workspaces = useDashboardStore((s) => s.workspaces);
  const groups = useDashboardStore((s) => s.groups);
  const services = useDashboardStore((s) => s.services);
  const probes = useDashboardStore((s) => s.probes);

  const hosts = useHostsStore((s) => s.hosts);
  const containersByHost = useHostsStore((s) => s.containersByHost);
  const fetchContainers = useHostsStore((s) => s.fetchContainers);
  const containerAction = useHostsStore((s) => s.containerAction);
  const openFrpDrawer = useFrpStore((s) => s.openDrawer);

  const [query, setQuery] = useState('');
  const [selectedIdx, setSelectedIdx] = useState(0);
  const inputRef = useRef<HTMLInputElement | null>(null);
  const itemRefs = useRef<Array<HTMLButtonElement | null>>([]);

  // Global Cmd+K / Ctrl+K shortcut
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        setOpen(!useAppStore.getState().commandOpen);
      } else if (e.key === 'Escape' && useAppStore.getState().commandOpen) {
        e.preventDefault();
        setOpen(false);
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [setOpen]);

  // Focus input & preload containers for online Docker hosts when opened
  useEffect(() => {
    if (!open) return;
    setQuery('');
    setSelectedIdx(0);
    window.setTimeout(() => inputRef.current?.focus(), 20);
    for (const h of hosts) {
      if (h.status === 'online' && h.docker_enabled && !containersByHost[h.id]) {
        void fetchContainers(h.id).catch(() => {});
      }
    }
  }, [open, hosts, containersByHost, fetchContainers]);

  const items = useMemo<CommandItem[]>(() => {
    const q = query.trim();
    const qLower = q.toLowerCase();

    const groupMap = new Map(groups.map((g) => [g.id, g]));
    const wsMap = new Map(workspaces.map((w) => [w.id, w]));

    // 1. Services across all workspaces
    const serviceItems: CommandItem[] = [];
    for (const svc of services) {
      if (svc.widget_type !== 'service') continue;
      const grp = groupMap.get(svc.group_id);
      const ws = grp ? wsMap.get(grp.workspace_id) : undefined;
      const resolved = resolveServiceUrl(svc, networkMode, appearance.custom_domain_suffixes);
      if (
        !fuzzyMatch(
          q,
          svc.name,
          svc.description,
          grp?.name,
          ws?.name,
          svc.internal_url,
          svc.external_url,
          ...(svc.tags || [])
        )
      ) {
        continue;
      }
      const probe = probes[svc.id];
      serviceItems.push({
        id: `svc:${svc.id}`,
        section: 'service',
        title: svc.name,
        subtitle: [ws?.name, grp?.name, resolved.url || svc.description].filter(Boolean).join(' · '),
        badge:
          resolved.resolvedKind === 'internal'
            ? probe?.up
              ? `内网 · ${probe.latency_ms}ms`
              : '内网'
            : resolved.resolvedKind === 'external'
              ? '外网'
              : undefined,
        badgeTone: probe ? (probe.up ? 'ok' : 'err') : 'neutral',
        icon: (
          <ServiceIcon
            iconType={svc.icon_type}
            iconValue={svc.icon_value}
            iconStyle={svc.icon_style}
            name={svc.name}
            size="sm"
          />
        ),
        run: () => {
          setOpen(false);
          if (resolved.url) {
            window.open(resolved.url, '_blank', 'noopener,noreferrer');
          } else if (ws) {
            setActiveWorkspaceId(ws.id);
          }
        },
      });
    }

    // 2. Docker Containers (supports "restart <name>", "stop <name>", "start <name>")
    let dockerVerb: 'start' | 'stop' | 'restart' | null = null;
    let dockerFilter = q;
    for (const prefix of ['restart ', 'stop ', 'start '] as const) {
      if (qLower.startsWith(prefix)) {
        dockerVerb = prefix.trim() as 'start' | 'stop' | 'restart';
        dockerFilter = q.slice(prefix.length).trim();
        break;
      }
    }

    const dockerItems: CommandItem[] = [];
    for (const h of hosts) {
      const snap = containersByHost[h.id];
      if (!snap?.docker_enabled) continue;
      for (const c of snap.containers) {
        if (!fuzzyMatch(dockerFilter, c.name, c.image, h.name)) continue;
        const running = c.state === 'running';
        const action: 'start' | 'stop' | 'restart' = dockerVerb || (running ? 'restart' : 'start');
        const blocked =
          snap.docker_readonly || (c.protected && (action === 'stop' || action === 'restart'));
        const actionLabel =
          action === 'start' ? '启动容器' : action === 'stop' ? '停止容器' : '重启容器';

        dockerItems.push({
          id: `ctr:${h.id}:${c.id}`,
          section: 'docker',
          title: `${actionLabel}: ${c.name}`,
          subtitle: `${h.name} · ${c.image} · ${c.status}`,
          badge: blocked ? '受保护/只读' : c.state,
          badgeTone: running ? 'ok' : 'neutral',
          icon: (
            <div className="w-9 h-9 rounded-xl bg-[var(--surface-pill)] border border-[var(--card-border)] flex items-center justify-center shrink-0">
              {action === 'start' ? (
                <Play size={15} className="text-emerald-400" />
              ) : action === 'stop' ? (
                <Square size={14} className="text-rose-400" />
              ) : (
                <RotateCw size={15} style={{ color: 'var(--accent)' }} />
              )}
            </div>
          ),
          run: async () => {
            if (blocked) {
              window.alert(`容器「${c.name}」当前处于只读或受保护状态`);
              return;
            }
            if ((action === 'stop' || action === 'restart') && !window.confirm(`确定对容器「${c.name}」执行 ${action}？`)) {
              return;
            }
            setOpen(false);
            try {
              await containerAction(h.id, c.id, action);
            } catch (err) {
              window.alert((err as Error).message);
            }
          },
        });
      }
    }

    // 3. Built-in quick actions & theme/skin commands
    const allActions: CommandItem[] = [
      {
        id: 'act:hosts',
        section: 'action',
        title: '打开多主机监控与 Docker 管理抽屉',
        subtitle: '查看 CPU/内存/磁盘/容器与添加远程 Agent',
        icon: <ActionIcon icon={<Server size={16} style={{ color: 'var(--accent)' }} />} />,
        run: () => {
          setOpen(false);
          setHostsDrawerOpen(true);
        },
      },
      {
        id: 'act:frp',
        section: 'action',
        title: '打开 FRP 内网穿透与隧道管理抽屉',
        subtitle: '管理隧道映射、查看流量趋势与配置快照',
        icon: <ActionIcon icon={<Network size={16} style={{ color: 'var(--accent)' }} />} />,
        run: () => {
          setOpen(false);
          openFrpDrawer('tunnels');
        },
      },
      {
        id: 'act:alerts',
        section: 'action',
        title: '打开告警通知与历史抽屉',
        subtitle: '配置飞书/企业微信/Bark/Telegram/Webhook 告警规则',
        icon: <ActionIcon icon={<Bell size={16} style={{ color: 'var(--accent)' }} />} />,
        run: () => {
          setOpen(false);
          useAppStore.getState().setAlertsDrawerOpen(true);
        },
      },
      {
        id: 'act:edit',
        section: 'action',
        title: editMode ? '退出 Bento 编辑排序模式' : '进入 Bento 编辑排序模式',
        subtitle: '拖拽调整卡片顺序或跨分组移动',
        icon: <ActionIcon icon={<Pencil size={15} />} />,
        run: () => {
          setOpen(false);
          setEditMode(!editMode);
        },
      },
      {
        id: 'act:net-auto',
        section: 'action',
        title: '网络模式：自动识别内网 / 外网',
        icon: <ActionIcon icon={<Home size={15} className="text-emerald-400" />} />,
        run: () => {
          setOpen(false);
          setNetworkMode('auto');
        },
      },
      {
        id: 'act:net-int',
        section: 'action',
        title: '网络模式：强制使用内网地址 (LAN)',
        icon: <ActionIcon icon={<Home size={15} className="text-sky-400" />} />,
        run: () => {
          setOpen(false);
          setNetworkMode('internal');
        },
      },
      {
        id: 'act:net-ext',
        section: 'action',
        title: '网络模式：强制使用外网地址 (WAN)',
        icon: <ActionIcon icon={<Globe size={15} className="text-indigo-400" />} />,
        run: () => {
          setOpen(false);
          setNetworkMode('external');
        },
      },
      {
        id: 'act:theme-dark',
        section: 'action',
        title: '切换外观：深色模式 (Dark)',
        icon: <ActionIcon icon={<Moon size={15} />} />,
        run: () => {
          setOpen(false);
          void saveAppearance({ ...appearance, theme: 'dark' });
        },
      },
      {
        id: 'act:theme-light',
        section: 'action',
        title: '切换外观：浅色模式 (Light)',
        icon: <ActionIcon icon={<Sun size={15} />} />,
        run: () => {
          setOpen(false);
          void saveAppearance({ ...appearance, theme: 'light' });
        },
      },
      {
        id: 'act:studio-bg',
        section: 'action',
        title: '打开桌面工作室：动态背景与 WebGL 特效',
        icon: <ActionIcon icon={<Palette size={15} style={{ color: 'var(--accent)' }} />} />,
        run: () => {
          setOpen(false);
          setAppearanceOpen(true, 'background');
        },
      },
      {
        id: 'act:studio-backup',
        section: 'action',
        title: '打开配置备份与全量 ZIP 迁移',
        icon: <ActionIcon icon={<Archive size={15} />} />,
        run: () => {
          setOpen(false);
          setAppearanceOpen(true, 'backup');
        },
      },
      ...SKIN_OPTIONS.map((sk) => ({
        id: `act:skin:${sk.id}`,
        section: 'action' as const,
        title: `切换皮肤风格：${sk.name}`,
        subtitle: sk.subtitle,
        icon: <ActionIcon icon={<LayoutGrid size={15} />} />,
        run: () => {
          setOpen(false);
          void saveAppearance({ ...appearance, skin: sk.id });
        },
      })),
    ];

    const matchedActions = allActions.filter((a) =>
      fuzzyMatch(q, a.title, a.subtitle)
    );

    // 4. External search fallback
    const webItems: CommandItem[] = q
      ? SEARCH_ENGINES.map((eng) => ({
          id: `web:${eng.id}`,
          section: 'web',
          title: `在 ${eng.name} 中搜索 “${q}”`,
          subtitle: eng.url(q),
          icon: <ActionIcon icon={<ExternalLink size={15} className="text-[var(--text-secondary)]" />} />,
          run: () => {
            setOpen(false);
            window.open(eng.url(q), '_blank', 'noopener,noreferrer');
          },
        }))
      : [];

    const localHits = [...serviceItems, ...dockerItems, ...matchedActions];
    if (localHits.length === 0 && webItems.length > 0) {
      return webItems;
    }
    return [...serviceItems.slice(0, 12), ...dockerItems.slice(0, 8), ...matchedActions.slice(0, 8), ...webItems];
  }, [
    query,
    workspaces,
    groups,
    services,
    probes,
    hosts,
    containersByHost,
    networkMode,
    editMode,
    appearance,
    setOpen,
    setNetworkMode,
    setEditMode,
    setHostsDrawerOpen,
    setAppearanceOpen,
    setActiveWorkspaceId,
    saveAppearance,
    containerAction,
  ]);

  useEffect(() => {
    setSelectedIdx(0);
  }, [query, open]);

  useEffect(() => {
    const el = itemRefs.current[selectedIdx];
    if (el) {
      el.scrollIntoView({ block: 'nearest' });
    }
  }, [selectedIdx]);

  if (!open) return null;

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      setSelectedIdx((i) => (items.length === 0 ? 0 : (i + 1) % items.length));
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      setSelectedIdx((i) => (items.length === 0 ? 0 : (i - 1 + items.length) % items.length));
    } else if (e.key === 'Enter' && items[selectedIdx]) {
      e.preventDefault();
      void items[selectedIdx].run();
    }
  };

  const sectionLabel: Record<CommandItem['section'], string> = {
    service: '服务直达',
    docker: 'Docker 容器快捷控制',
    action: '快捷命令与外观',
    web: '外部聚合搜索',
  };

  let lastSection = '';

  return (
    <div
      onClick={() => setOpen(false)}
      className="fixed inset-0 z-60 flex items-start justify-center pt-[12vh] px-4 bg-black/50 backdrop-blur-xs"
    >
      <div
        onClick={(e) => e.stopPropagation()}
        onKeyDown={handleKeyDown}
        className="glass-surface w-full max-w-2xl rounded-2xl overflow-hidden shadow-2xl border border-[var(--card-border)]"
      >
        {/* Search Input */}
        <div className="px-4 py-3.5 border-b border-[var(--card-border)] flex items-center gap-3">
          <Search size={17} style={{ color: 'var(--accent)' }} className="shrink-0" />
          <input
            ref={inputRef}
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="搜索服务（支持拼音首字母）、容器（restart ...）、切换风格或输入外网搜索词..."
            className="flex-1 bg-transparent text-sm focus:outline-none placeholder:text-[var(--text-muted)]"
          />
          <kbd className="px-2 py-0.5 rounded-md text-[10px] bg-[var(--surface-pill)] text-[var(--text-muted)] border border-[var(--card-border)]">
            ESC
          </kbd>
        </div>

        {/* Results */}
        <div className="max-h-[58vh] overflow-y-auto p-2 space-y-1">
          {items.length === 0 ? (
            <div className="py-10 text-center text-xs text-[var(--text-muted)]">
              输入关键词快速打开服务、控制 Docker 容器或调整外观
            </div>
          ) : (
            items.map((item, idx) => {
              const showHeader = item.section !== lastSection;
              lastSection = item.section;
              const active = idx === selectedIdx;

              return (
                <div key={item.id}>
                  {showHeader && (
                    <div className="px-3 pt-2 pb-1 text-[10px] font-semibold uppercase tracking-wider text-[var(--text-muted)]">
                      {sectionLabel[item.section]}
                    </div>
                  )}
                  <button
                    ref={(el) => {
                      itemRefs.current[idx] = el;
                    }}
                    onMouseEnter={() => setSelectedIdx(idx)}
                    onClick={() => void item.run()}
                    className={`w-full px-3 py-2 rounded-xl flex items-center justify-between gap-3 text-left transition cursor-pointer ${
                      active
                        ? 'bg-[var(--accent-soft)]'
                        : 'hover:bg-[var(--surface-pill)]'
                    }`}
                  >
                    <div className="flex items-center gap-3 min-w-0">
                      {item.icon}
                      <div className="min-w-0">
                        <div className="text-xs font-medium truncate">{item.title}</div>
                        {item.subtitle && (
                          <div className="text-[11px] text-[var(--text-muted)] truncate">
                            {item.subtitle}
                          </div>
                        )}
                      </div>
                    </div>

                    {item.badge && (
                      <span
                        className={`shrink-0 px-2 py-0.5 rounded-md text-[10px] tabular-nums ${
                          item.badgeTone === 'ok'
                            ? 'bg-emerald-500/15 text-emerald-300'
                            : item.badgeTone === 'err'
                              ? 'bg-rose-500/15 text-rose-300'
                              : 'bg-[var(--surface-pill)] text-[var(--text-secondary)]'
                        }`}
                      >
                        {item.badge}
                      </span>
                    )}
                  </button>
                </div>
              );
            })
          )}
        </div>

        {/* Footer hints */}
        <div className="px-4 py-2 border-t border-[var(--card-border)] flex items-center justify-between text-[10px] text-[var(--text-muted)]">
          <div className="flex items-center gap-3">
            <span>↑↓ 选择</span>
            <span>↵ 执行</span>
            <span className="hidden sm:inline">支持 restart / stop / start + 容器名</span>
          </div>
          <span className="flex items-center gap-1">
            <Box size={11} />
            Cmd+K / Ctrl+K
          </span>
        </div>
      </div>
    </div>
  );
}

function ActionIcon({ icon }: { icon: React.ReactNode }) {
  return (
    <div className="w-9 h-9 rounded-xl bg-[var(--surface-pill)] border border-[var(--card-border)] flex items-center justify-center shrink-0">
      {icon}
    </div>
  );
}
