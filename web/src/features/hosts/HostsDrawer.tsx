import { useEffect, useState, type FormEvent } from 'react';
import {
  Activity,
  ArrowDown,
  ArrowUp,
  Box,
  Check,
  Copy,
  Download,
  FileText,
  HardDrive,
  KeyRound,
  Layers,
  Lock,
  Network,
  Pencil,
  Play,
  Plus,
  Power,
  RefreshCw,
  RotateCw,
  Search,
  ShieldCheck,
  Square,
  Thermometer,
  Trash2,
  X,
} from 'lucide-react';
import { api } from '../../api/client';
import { HostOSIcon } from '../../components/HostOSIcon';
import { Sparkline } from '../../components/Sparkline';
import { formatBps, formatBytes, formatUptime } from '../../lib/network';
import { useAppStore } from '../../stores/useAppStore';
import { useFrpStore } from '../../stores/useFrpStore';
import { useHostsStore } from '../../stores/useHostsStore';
import type { ContainerInfo, Host, Service, WOLDevice } from '../../types/api';

type PlatformKind = 'docker' | 'linux' | 'macos' | 'windows' | 'probe_only';

interface HostsDrawerProps {
  onAdoptContainer: (draft: Partial<Service>) => void;
}

export function HostsDrawer({ onAdoptContainer }: HostsDrawerProps) {
  const open = useAppStore((s) => s.hostsDrawerOpen);
  const setOpen = useAppStore((s) => s.setHostsDrawerOpen);

  const hosts = useHostsStore((s) => s.hosts);
  const containersByHost = useHostsStore((s) => s.containersByHost);
  const statsByHost = useHostsStore((s) => s.statsByHost);
  const metricsHistory = useHostsStore((s) => s.metricsHistory);
  const fetchHosts = useHostsStore((s) => s.fetchHosts);
  const fetchContainers = useHostsStore((s) => s.fetchContainers);
  const fetchContainerStats = useHostsStore((s) => s.fetchContainerStats);
  const fetchContainerLogs = useHostsStore((s) => s.fetchContainerLogs);
  const fetchMetricsHistory = useHostsStore((s) => s.fetchMetricsHistory);
  const containerAction = useHostsStore((s) => s.containerAction);
  const createHost = useHostsStore((s) => s.createHost);
  const updateHost = useHostsStore((s) => s.updateHost);
  const deleteHost = useHostsStore((s) => s.deleteHost);
  const rotateHostToken = useHostsStore((s) => s.rotateHostToken);
  const openFrpDrawer = useFrpStore((s) => s.openDrawer);

  const [selectedId, setSelectedId] = useState<string>('local');
  const [range, setRange] = useState<'1h' | '24h'>('1h');
  const [loadingContainers, setLoadingContainers] = useState(false);
  const [loadingStats, setLoadingStats] = useState(false);
  const [groupByCompose, setGroupByCompose] = useState(true);
  const [showStatsView, setShowStatsView] = useState(false);
  const [logsModal, setLogsModal] = useState<{
    cid: string;
    name: string;
    logs: string;
    tail: number;
    loading: boolean;
    query: string;
  } | null>(null);
  const [wolDevices, setWolDevices] = useState<WOLDevice[]>([]);
  const [wolFormOpen, setWolFormOpen] = useState(false);
  const [wolName, setWolName] = useState('');
  const [wolMac, setWolMac] = useState('');
  const [wolBroadcast, setWolBroadcast] = useState('255.255.255.255');
  const [wakingId, setWakingId] = useState('');
  const [busyContainer, setBusyContainer] = useState<string>('');
  const [actionError, setActionError] = useState('');

  // Add Host Wizard state
  const [addOpen, setAddOpen] = useState(false);
  const [newPlatform, setNewPlatform] = useState<PlatformKind>('docker');
  const [newName, setNewName] = useState('');
  const [newLanIP, setNewLanIP] = useState('');
  const [creatingHost, setCreatingHost] = useState(false);
  const [tokenBundle, setTokenBundle] = useState<{
    token: string;
    commands: Record<string, string>;
    platform: PlatformKind;
  } | null>(null);
  const [copiedCmd, setCopiedCmd] = useState(false);

  const selectedHost: Host | undefined = hosts.find((h) => h.id === selectedId) || hosts[0];

  useEffect(() => {
    if (!open) return;
    void fetchHosts().catch(() => {});
    void api
      .listWOLDevices()
      .then((d) => setWolDevices(d || []))
      .catch(() => {});
  }, [open, fetchHosts]);

  useEffect(() => {
    if (!open || !selectedHost) return;
    if (selectedHost.id !== selectedId) {
      setSelectedId(selectedHost.id);
    }
    setActionError('');
    if (selectedHost.type !== 'probe_only') {
      void fetchMetricsHistory(selectedHost.id, range).catch(() => {});
      setLoadingContainers(true);
      void fetchContainers(selectedHost.id)
        .catch(() => {})
        .finally(() => setLoadingContainers(false));
    }
  }, [open, selectedHost?.id, range, fetchMetricsHistory, fetchContainers]);

  if (!open) return null;

  const snap = selectedHost ? containersByHost[selectedHost.id] : undefined;
  const samples = selectedHost ? metricsHistory[selectedHost.id] || [] : [];
  const m = selectedHost?.metrics;

  const handleContainerAction = async (c: ContainerInfo, action: 'start' | 'stop' | 'restart') => {
    if (!selectedHost) return;
    if ((action === 'stop' || action === 'restart') && !window.confirm(`确定对容器「${c.name}」执行 ${action} 操作？`)) {
      return;
    }
    setActionError('');
    setBusyContainer(c.id);
    try {
      await containerAction(selectedHost.id, c.id, action);
    } catch (err) {
      setActionError((err as Error).message);
    } finally {
      setBusyContainer('');
    }
  };

  const handleAdopt = (c: ContainerInfo) => {
    if (!selectedHost) return;
    const pubPort = c.ports?.find((p) => p.public_port && p.public_port > 0)?.public_port;
    const hostIP = selectedHost.lan_ip || selectedHost.meta?.lan_ip || '127.0.0.1';
    const fallbackURL = pubPort ? `http://${hostIP}:${pubPort}` : '';

    const draft: Partial<Service> = {
      name: c.xm_meta?.name || c.name,
      description: c.image,
      host_id: selectedHost.id,
      container_name: c.name,
      internal_url: c.xm_meta?.url_internal || fallbackURL,
      external_url: c.xm_meta?.url_external || '',
      card_size: '2x1',
      widget_type: 'service',
      icon_type: 'lucide',
      icon_value: 'Box',
      probe_type: c.xm_meta?.url_internal || fallbackURL ? 'http' : 'none',
      tags: ['Docker', selectedHost.name],
    };
    setOpen(false);
    onAdoptContainer(draft);
  };

  const handleEditHost = async () => {
    if (!selectedHost) return;
    const nextName = window.prompt('主机名称', selectedHost.name)?.trim();
    if (!nextName) return;
    const nextIP = window.prompt('内网 IP 地址', selectedHost.lan_ip) ?? selectedHost.lan_ip;
    await updateHost(selectedHost.id, nextName, nextIP.trim());
  };

  const handleRotateToken = async () => {
    if (!selectedHost || selectedHost.type !== 'agent') return;
    if (!window.confirm(`重置节点「${selectedHost.name}」的 Token 将立即断开旧 Agent 连接，确定继续？`)) {
      return;
    }
    const res = await rotateHostToken(selectedHost.id);
    setTokenBundle({
      token: res.token,
      commands: res.install_commands,
      platform:
        selectedHost.meta?.os === 'darwin'
          ? 'macos'
          : selectedHost.meta?.os === 'windows'
            ? 'windows'
            : 'docker',
    });
    setAddOpen(true);
  };

  const handleDeleteHost = async () => {
    if (!selectedHost || selectedHost.id === 'local') return;
    if (!window.confirm(`确定删除主机「${selectedHost.name}」？已关联卡片将保留但解除绑定。`)) return;
    await deleteHost(selectedHost.id);
    setSelectedId('local');
  };

  const handleCreateHostSubmit = async (e: FormEvent) => {
    e.preventDefault();
    if (!newName.trim()) return;
    setCreatingHost(true);
    try {
      const res = await createHost(
        newName.trim(),
        newPlatform === 'probe_only' ? 'probe_only' : 'agent',
        newLanIP.trim()
      );
      setSelectedId(res.host.id);
      if (res.token && res.install_commands) {
        setTokenBundle({
          token: res.token,
          commands: res.install_commands,
          platform: newPlatform,
        });
      } else {
        setAddOpen(false);
      }
      setNewName('');
      setNewLanIP('');
    } finally {
      setCreatingHost(false);
    }
  };

  const copyCommand = (text: string) => {
    void navigator.clipboard.writeText(text);
    setCopiedCmd(true);
    setTimeout(() => setCopiedCmd(false), 1500);
  };

  return (
    <div className="fixed inset-0 z-50 flex justify-end bg-black/45 backdrop-blur-xs">
      <div className="w-full max-w-3xl h-full glass-surface border-l border-[var(--card-border)] flex flex-col overflow-hidden shadow-2xl">
        {/* Drawer Header */}
        <div className="px-6 py-4 border-b border-[var(--card-border)] flex items-center justify-between">
          <div>
            <h2 className="text-base font-semibold">多主机监控与 Docker 管理</h2>
            <p className="text-xs text-[var(--text-secondary)]">
              支持 Linux / NAS / OpenWrt / macOS / Windows 跨平台 Agent 与无 Agent 探活节点
            </p>
          </div>
          <div className="flex items-center gap-2">
            <button
              onClick={() => {
                setTokenBundle(null);
                setAddOpen(true);
              }}
              className="px-3 py-1.5 rounded-xl text-xs font-medium bg-sky-500 hover:bg-sky-400 text-slate-950 flex items-center gap-1.5 cursor-pointer"
            >
              <Plus size={14} />
              <span>新增主机</span>
            </button>
            <button
              onClick={() => setOpen(false)}
              className="p-2 rounded-xl hover:bg-[var(--surface-pill)] text-[var(--text-secondary)] cursor-pointer"
            >
              <X size={16} />
            </button>
          </div>
        </div>

        {/* Host Tabs */}
        <div className="px-6 py-3 border-b border-[var(--card-border)] flex items-center gap-2 overflow-x-auto">
          {hosts.map((h) => {
            const active = selectedHost?.id === h.id;
            return (
              <button
                key={h.id}
                onClick={() => setSelectedId(h.id)}
                className={`shrink-0 px-3 py-2 rounded-xl border text-left flex items-center gap-2.5 transition cursor-pointer ${
                  active
                    ? 'bg-sky-500/18 border-sky-400/50'
                    : 'bg-[var(--surface-pill)] border-[var(--card-border)] hover:bg-[var(--surface-pill-hover)]'
                }`}
              >
                <HostOSIcon host={h} size={16} />
                <div>
                  <div className="flex items-center gap-1.5 text-xs font-medium">
                    <span>{h.name}</span>
                    <span
                      className={`w-1.5 h-1.5 rounded-full ${
                        h.status === 'online' ? 'bg-emerald-400' : 'bg-rose-400'
                      }`}
                    />
                  </div>
                  <div className="text-[10px] text-[var(--text-muted)] tabular-nums">
                    {h.lan_ip || h.type}
                    {h.metrics ? ` · CPU ${h.metrics.cpu_pct.toFixed(0)}%` : ''}
                  </div>
                </div>
              </button>
            );
          })}
        </div>

        {/* Selected Host Body */}
        {selectedHost ? (
          <div className="flex-1 overflow-y-auto p-6 space-y-6">
            {/* Host Meta + Actions */}
            <div className="glass-panel p-4 flex flex-wrap items-center justify-between gap-3">
              <div className="flex items-center gap-3">
                <div className="w-10 h-10 rounded-xl bg-[var(--surface-pill)] border border-[var(--card-border)] flex items-center justify-center">
                  <HostOSIcon host={selectedHost} size={20} />
                </div>
                <div>
                  <div className="flex items-center gap-2">
                    <span className="font-semibold text-sm">{selectedHost.name}</span>
                    <span
                      className={`px-2 py-0.5 rounded-full text-[10px] ${
                        selectedHost.status === 'online'
                          ? 'bg-emerald-500/15 text-emerald-300'
                          : 'bg-rose-500/15 text-rose-300'
                      }`}
                    >
                      {selectedHost.status === 'online' ? '在线' : '离线'}
                    </span>
                    <span className="px-2 py-0.5 rounded-full text-[10px] bg-[var(--surface-pill)] text-[var(--text-secondary)]">
                      {selectedHost.type === 'local'
                        ? '主控本机'
                        : selectedHost.type === 'agent'
                          ? 'Agent 节点'
                          : '纯探活设备'}
                    </span>
                  </div>
                  <div className="text-xs text-[var(--text-secondary)] mt-0.5 tabular-nums">
                    {selectedHost.meta?.os
                      ? `${selectedHost.meta.os}/${selectedHost.meta.arch} · ${selectedHost.meta.platform || selectedHost.meta.hostname}`
                      : '等待节点首次上报元信息'}
                    {selectedHost.lan_ip ? ` · ${selectedHost.lan_ip}` : ''}
                  </div>
                </div>
              </div>

              <div className="flex items-center gap-1.5 text-xs">
                <button
                  onClick={() => void handleEditHost()}
                  className="px-2.5 py-1.5 rounded-xl bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] flex items-center gap-1 cursor-pointer"
                >
                  <Pencil size={12} />
                  <span>编辑</span>
                </button>
                {selectedHost.type === 'agent' && (
                  <button
                    onClick={() => void handleRotateToken()}
                    className="px-2.5 py-1.5 rounded-xl bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] flex items-center gap-1 cursor-pointer"
                  >
                    <KeyRound size={12} />
                    <span>重置 Token</span>
                  </button>
                )}
                {selectedHost.id !== 'local' && (
                  <button
                    onClick={() => void handleDeleteHost()}
                    className="px-2.5 py-1.5 rounded-xl bg-rose-500/15 hover:bg-rose-500/25 text-rose-300 flex items-center gap-1 cursor-pointer"
                  >
                    <Trash2 size={12} />
                    <span>删除</span>
                  </button>
                )}
              </div>
            </div>

            {/* Hardware Metrics & Disks */}
            {selectedHost.type !== 'probe_only' && (
              <div className="glass-panel p-4 space-y-4">
                <div className="flex items-center justify-between">
                  <h3 className="text-xs font-semibold uppercase tracking-wider text-[var(--text-secondary)]">
                    实时硬件指标
                  </h3>
                  <div className="flex items-center gap-1 text-xs">
                    {(['1h', '24h'] as const).map((r) => (
                      <button
                        key={r}
                        onClick={() => setRange(r)}
                        className={`px-2 py-0.5 rounded-lg cursor-pointer ${
                          range === r
                            ? 'bg-sky-500/20 text-sky-300'
                            : 'bg-[var(--surface-pill)] text-[var(--text-secondary)]'
                        }`}
                      >
                        {r}
                      </button>
                    ))}
                  </div>
                </div>

                {m ? (
                  <>
                    <div className="grid grid-cols-2 sm:grid-cols-4 gap-3 text-xs">
                      <StatBox label="CPU" value={`${m.cpu_pct.toFixed(1)}%`} sub={`${m.cpu_cores} 核 · Load ${m.load1}`} />
                      <StatBox
                        label="内存"
                        value={`${m.mem_pct.toFixed(1)}%`}
                        sub={`${formatBytes(m.mem_used)} / ${formatBytes(m.mem_total)}`}
                      />
                      <StatBox
                        label="网络吞吐"
                        value={formatBps(m.net_rx_bps)}
                        sub={`上传 ${formatBps(m.net_tx_bps)}`}
                        iconLeft={<ArrowDown size={11} className="text-emerald-400" />}
                        iconSub={<ArrowUp size={11} className="text-sky-400" />}
                      />
                      <StatBox
                        label={m.temp_c != null ? '温度 / 运行' : '运行时长'}
                        value={m.temp_c != null ? `${m.temp_c.toFixed(0)}°C` : formatUptime(m.uptime_sec)}
                        sub={m.temp_c != null ? `运行 ${formatUptime(m.uptime_sec)}` : `${m.disks?.length || 0} 个磁盘卷`}
                        iconLeft={m.temp_c != null ? <Thermometer size={11} className="text-amber-400" /> : undefined}
                      />
                    </div>

                    <Sparkline
                      values={samples.length >= 2 ? samples.map((s) => s.cpu_pct) : [m.cpu_pct, m.cpu_pct]}
                      secondaryValues={samples.length >= 2 ? samples.map((s) => s.mem_pct) : undefined}
                      height={54}
                    />

                    {m.disks && m.disks.length > 0 && (
                      <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5 pt-1">
                        {m.disks.map((d) => (
                          <div
                            key={d.mount}
                            className="px-3 py-2 rounded-xl bg-[var(--surface-pill)] border border-[var(--card-border)] text-xs"
                          >
                            <div className="flex items-center justify-between mb-1">
                              <span className="flex items-center gap-1.5 font-medium truncate">
                                <HardDrive size={12} className="text-emerald-400 shrink-0" />
                                <span className="truncate">{d.mount}</span>
                              </span>
                              <span className="tabular-nums text-[var(--text-secondary)]">
                                {d.used_pct.toFixed(0)}%
                              </span>
                            </div>
                            <div className="h-1.5 rounded-full bg-white/10 overflow-hidden mb-1">
                              <div
                                className="h-full rounded-full bg-emerald-400/80"
                                style={{ width: `${Math.min(100, d.used_pct)}%` }}
                              />
                            </div>
                            <div className="text-[10px] text-[var(--text-muted)] tabular-nums flex justify-between">
                              <span>{d.fstype}</span>
                              <span>
                                {formatBytes(d.used_bytes)} / {formatBytes(d.total_bytes)}
                              </span>
                            </div>
                          </div>
                        ))}
                      </div>
                    )}
                  </>
                ) : (
                  <div className="py-6 text-center text-xs text-[var(--text-muted)]">
                    节点离线或尚未收到硬件指标上报
                  </div>
                )}
              </div>
            )}

            {/* Docker Containers */}
            {selectedHost.type !== 'probe_only' && (
              <div className="glass-panel p-4 space-y-3">
                <div className="flex items-center justify-between">
                  <div className="flex items-center gap-2">
                    <Box size={15} className="text-sky-400" />
                    <h3 className="text-xs font-semibold uppercase tracking-wider text-[var(--text-secondary)]">
                      Docker 容器 ({snap?.containers?.length || 0})
                    </h3>
                    {snap?.docker_readonly && (
                      <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-[10px] bg-amber-500/15 text-amber-300">
                        <Lock size={10} />
                        只读模式
                      </span>
                    )}
                  </div>
                  <div className="flex items-center gap-1.5">
                    {snap?.docker_enabled && (
                      <>
                        <button
                          onClick={() => setGroupByCompose(!groupByCompose)}
                          className={`px-2 py-1 rounded-lg text-[11px] flex items-center gap-1 cursor-pointer ${
                            groupByCompose
                              ? 'bg-[var(--accent-soft)] text-[var(--accent)]'
                              : 'bg-[var(--surface-pill)] text-[var(--text-secondary)]'
                          }`}
                          title="按 Docker Compose 项目分组"
                        >
                          <Layers size={12} />
                          <span>Compose</span>
                        </button>
                        <button
                          onClick={() => {
                            const next = !showStatsView;
                            setShowStatsView(next);
                            if (next) {
                              setLoadingStats(true);
                              void fetchContainerStats(selectedHost.id)
                                .catch((e) => setActionError((e as Error).message))
                                .finally(() => setLoadingStats(false));
                            }
                          }}
                          className={`px-2 py-1 rounded-lg text-[11px] flex items-center gap-1 cursor-pointer ${
                            showStatsView
                              ? 'bg-[var(--accent-soft)] text-[var(--accent)]'
                              : 'bg-[var(--surface-pill)] text-[var(--text-secondary)]'
                          }`}
                          title="实时 CPU / 内存占用排行"
                        >
                          <Activity size={12} className={loadingStats ? 'animate-pulse' : ''} />
                          <span>资源占用</span>
                        </button>
                      </>
                    )}
                    <button
                      onClick={() => {
                        setLoadingContainers(true);
                        void fetchContainers(selectedHost.id).finally(() => setLoadingContainers(false));
                        if (showStatsView) {
                          setLoadingStats(true);
                          void fetchContainerStats(selectedHost.id).finally(() => setLoadingStats(false));
                        }
                      }}
                      className="p-1.5 rounded-lg hover:bg-[var(--surface-pill)] text-[var(--text-secondary)] cursor-pointer"
                      title="刷新容器列表"
                    >
                      <RefreshCw size={13} className={loadingContainers ? 'animate-spin' : ''} />
                    </button>
                  </div>
                </div>

                {actionError && (
                  <div className="px-3 py-2 rounded-xl bg-rose-500/15 border border-rose-500/30 text-rose-300 text-xs">
                    {actionError}
                  </div>
                )}

                {!snap?.docker_enabled ? (
                  <div className="py-6 text-center text-xs text-[var(--text-muted)]">
                    当前主机未检测到运行中的 Docker Daemon（纯硬件监控模式正常运行中）
                  </div>
                ) : snap.containers.length === 0 ? (
                  <div className="py-6 text-center text-xs text-[var(--text-muted)]">
                    未发现任何 Docker 容器
                  </div>
                ) : showStatsView ? (
                  <div className="space-y-2">
                    {(statsByHost[selectedHost.id] || []).length === 0 ? (
                      <div className="py-6 text-center text-xs text-[var(--text-muted)]">
                        {loadingStats ? '正在采样运行中容器资源...' : '暂无运行中的容器统计数据'}
                      </div>
                    ) : (
                      (statsByHost[selectedHost.id] || []).map((st) => (
                        <div
                          key={st.id}
                          className="p-2.5 rounded-xl bg-[var(--surface-pill)] border border-[var(--card-border)] flex items-center justify-between gap-3 text-xs"
                        >
                          <div className="min-w-0 flex-1">
                            <div className="font-medium truncate">{st.name}</div>
                            <div className="text-[10px] text-[var(--text-secondary)] tabular-nums mt-0.5">
                              内存 {formatBytes(st.mem_used)} / {formatBytes(st.mem_limit)} ({st.mem_pct.toFixed(1)}%) · 网络 ↓{formatBytes(st.net_rx)} ↑{formatBytes(st.net_tx)}
                            </div>
                          </div>
                          <div className="text-right shrink-0">
                            <div className="font-semibold tabular-nums text-sky-400">
                              CPU {st.cpu_pct.toFixed(1)}%
                            </div>
                          </div>
                        </div>
                      ))
                    )}
                  </div>
                ) : (
                  <div className="space-y-3">
                    {(() => {
                      const renderContainerCard = (c: ContainerInfo) => {
                        const running = c.state === 'running';
                        const isBusy = busyContainer === c.id;
                        const readonlyOrProtected = snap.docker_readonly || c.protected;
                        const pubPorts = (c.ports || [])
                          .filter((p) => p.public_port && p.public_port > 0)
                          .map((p) => `${p.public_port}->${p.private_port}`)
                          .slice(0, 3);
                        const firstExposedPort =
                          (c.ports || []).find((p) => p.public_port && p.public_port > 0)
                            ?.public_port ||
                          (c.ports || []).find((p) => p.private_port > 0)?.private_port ||
                          0;
                        const st = (statsByHost[selectedHost.id] || []).find((x) => x.id === c.id);

                        return (
                          <div
                            key={c.id}
                            className="p-3 rounded-xl bg-[var(--surface-pill)] border border-[var(--card-border)] flex flex-wrap items-center justify-between gap-3"
                          >
                            <div className="min-w-0 flex-1">
                              <div className="flex items-center gap-2">
                                <span
                                  className={`w-2 h-2 rounded-full shrink-0 ${
                                    running ? 'bg-emerald-400' : 'bg-slate-400'
                                  }`}
                                />
                                <span className="font-medium text-xs truncate">{c.name}</span>
                                {st && (
                                  <span className="px-1.5 py-0.5 rounded bg-sky-500/15 text-sky-300 text-[10px] tabular-nums">
                                    {st.cpu_pct.toFixed(1)}% · {formatBytes(st.mem_used)}
                                  </span>
                                )}
                                {c.protected && (
                                  <span
                                    title="受保护容器 (xm.protected=true 或 XM-Hub 自身)"
                                    className="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded bg-sky-500/15 text-sky-300 text-[10px]"
                                  >
                                    <ShieldCheck size={10} />
                                    受保护
                                  </span>
                                )}
                                {c.adopted_service_id && (
                                  <span className="px-1.5 py-0.5 rounded bg-emerald-500/15 text-emerald-300 text-[10px]">
                                    已纳管
                                  </span>
                                )}
                              </div>
                              <div className="text-[11px] text-[var(--text-muted)] truncate mt-0.5">
                                {c.image} · {c.status}
                                {pubPorts.length > 0 ? ` · 端口 ${pubPorts.join(', ')}` : ''}
                              </div>
                            </div>

                            <div className="flex items-center gap-1.5 text-xs">
                              <button
                                onClick={() => {
                                  setLogsModal({
                                    cid: c.id,
                                    name: c.name,
                                    logs: '',
                                    tail: 200,
                                    loading: true,
                                    query: '',
                                  });
                                  void fetchContainerLogs(selectedHost.id, c.id, 200)
                                    .then((logs) =>
                                      setLogsModal((prev) =>
                                        prev && prev.cid === c.id ? { ...prev, logs, loading: false } : prev
                                      )
                                    )
                                    .catch((e) =>
                                      setLogsModal((prev) =>
                                        prev && prev.cid === c.id
                                          ? { ...prev, logs: `读取日志失败: ${(e as Error).message}`, loading: false }
                                          : prev
                                      )
                                    );
                                }}
                                title="查看容器最近日志"
                                className="px-2 py-1 rounded-lg bg-[var(--input-bg)] hover:bg-[var(--surface-pill)] text-[var(--text-secondary)] flex items-center gap-1 cursor-pointer"
                              >
                                <FileText size={12} />
                                <span>日志</span>
                              </button>
                              {running && firstExposedPort > 0 && (
                                <button
                                  onClick={() => {
                                    const cleanSlug = c.name
                                      .toLowerCase()
                                      .replace(/[^a-z0-9._-]+/g, '-')
                                      .replace(/^-+|-+$/g, '')
                                      .slice(0, 32);
                                    setOpen(false);
                                    openFrpDrawer('tunnels', {
                                      name: cleanSlug || 'container',
                                      type: 'http',
                                      local_ip: selectedHost.id === 'local' ? '127.0.0.1' : selectedHost.lan_ip || '127.0.0.1',
                                      local_port: firstExposedPort,
                                      sync_service_id: c.adopted_service_id,
                                    });
                                  }}
                                  title={`将端口 ${firstExposedPort} 创建 FRP 穿透`}
                                  className="px-2 py-1 rounded-lg bg-[var(--input-bg)] hover:bg-sky-500/20 text-sky-400 flex items-center gap-1 cursor-pointer"
                                >
                                  <Network size={12} />
                                  <span>穿透</span>
                                </button>
                              )}
                              {!c.adopted_service_id && (
                                <button
                                  onClick={() => handleAdopt(c)}
                                  className="px-2.5 py-1 rounded-lg bg-sky-500/20 hover:bg-sky-500/30 text-sky-300 font-medium cursor-pointer"
                                >
                                  一键纳管
                                </button>
                              )}

                              {!running ? (
                                <button
                                  disabled={snap.docker_readonly || isBusy}
                                  onClick={() => void handleContainerAction(c, 'start')}
                                  className="p-1.5 rounded-lg bg-emerald-500/15 hover:bg-emerald-500/25 text-emerald-300 disabled:opacity-40 cursor-pointer"
                                  title="启动容器"
                                >
                                  <Play size={13} />
                                </button>
                              ) : (
                                <>
                                  <button
                                    disabled={readonlyOrProtected || isBusy}
                                    onClick={() => void handleContainerAction(c, 'restart')}
                                    className="p-1.5 rounded-lg bg-[var(--input-bg)] hover:bg-sky-500/20 text-[var(--text-secondary)] hover:text-sky-300 disabled:opacity-40 cursor-pointer"
                                    title="重启容器"
                                  >
                                    <RotateCw size={13} className={isBusy ? 'animate-spin' : ''} />
                                  </button>
                                  <button
                                    disabled={readonlyOrProtected || isBusy}
                                    onClick={() => void handleContainerAction(c, 'stop')}
                                    className="p-1.5 rounded-lg bg-rose-500/15 hover:bg-rose-500/25 text-rose-300 disabled:opacity-40 cursor-pointer"
                                    title="停止容器"
                                  >
                                    <Square size={13} />
                                  </button>
                                </>
                              )}
                            </div>
                          </div>
                        );
                      };

                      if (!groupByCompose) {
                        return snap.containers.map(renderContainerCard);
                      }

                      const groups = new Map<string, ContainerInfo[]>();
                      for (const c of snap.containers) {
                        const proj = c.labels?.['com.docker.compose.project'] || '独立容器';
                        const list = groups.get(proj) || [];
                        list.push(c);
                        groups.set(proj, list);
                      }
                      return Array.from(groups.entries()).map(([proj, list]) => (
                        <div key={proj} className="space-y-1.5">
                          <div className="flex items-center gap-1.5 text-[11px] font-medium text-[var(--text-secondary)] px-1">
                            <Layers size={11} className="text-sky-400" />
                            <span>{proj}</span>
                            <span className="text-[10px] opacity-60">({list.length})</span>
                          </div>
                          <div className="space-y-2">{list.map(renderContainerCard)}</div>
                        </div>
                      ));
                    })()}
                  </div>
                )}
              </div>
            )}

            {/* Wake-on-LAN Devices */}
            <div className="glass-panel p-4 space-y-3">
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-2">
                  <Power size={15} className="text-emerald-400" />
                  <h3 className="text-xs font-semibold uppercase tracking-wider text-[var(--text-secondary)]">
                    Wake-on-LAN 远程唤醒 ({wolDevices.length})
                  </h3>
                </div>
                <button
                  onClick={() => setWolFormOpen(!wolFormOpen)}
                  className="px-2.5 py-1 rounded-lg bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] text-xs flex items-center gap-1 cursor-pointer"
                >
                  <Plus size={12} />
                  <span>添加设备</span>
                </button>
              </div>

              {wolFormOpen && (
                <div className="p-3 rounded-xl bg-[var(--surface-pill)] border border-[var(--card-border)] grid grid-cols-1 sm:grid-cols-3 gap-2 text-xs">
                  <input
                    placeholder="设备名称 (如 台式机)"
                    value={wolName}
                    onChange={(e) => setWolName(e.target.value)}
                    className="px-2.5 py-1.5 rounded-lg bg-[var(--input-bg)] border border-[var(--card-border)]"
                  />
                  <input
                    placeholder="MAC 地址 (AA:BB:CC:DD:EE:FF)"
                    value={wolMac}
                    onChange={(e) => setWolMac(e.target.value)}
                    className="px-2.5 py-1.5 rounded-lg bg-[var(--input-bg)] border border-[var(--card-border)] font-mono"
                  />
                  <div className="flex items-center gap-1.5">
                    <input
                      placeholder="广播 IP (默认 255.255.255.255)"
                      value={wolBroadcast}
                      onChange={(e) => setWolBroadcast(e.target.value)}
                      className="flex-1 min-w-0 px-2.5 py-1.5 rounded-lg bg-[var(--input-bg)] border border-[var(--card-border)] font-mono"
                    />
                    <button
                      type="button"
                      onClick={() => {
                        if (!wolName.trim() || !wolMac.trim()) return;
                        void api
                          .createWOLDevice({
                            name: wolName.trim(),
                            mac_addr: wolMac.trim(),
                            broadcast_ip: wolBroadcast.trim() || '255.255.255.255',
                          })
                          .then((created) => {
                            setWolDevices((prev) => [...prev, created]);
                            setWolName('');
                            setWolMac('');
                            setWolFormOpen(false);
                          })
                          .catch((e) => setActionError((e as Error).message));
                      }}
                      className="px-3 py-1.5 rounded-lg bg-emerald-500 text-slate-950 font-medium cursor-pointer shrink-0"
                    >
                      保存
                    </button>
                  </div>
                </div>
              )}

              {wolDevices.length === 0 ? (
                <div className="py-3 text-center text-xs text-[var(--text-muted)]">
                  暂未添加局域网唤醒设备
                </div>
              ) : (
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
                  {wolDevices.map((dev) => (
                    <div
                      key={dev.id}
                      className="p-2.5 rounded-xl bg-[var(--surface-pill)] border border-[var(--card-border)] flex items-center justify-between gap-2 text-xs"
                    >
                      <div className="min-w-0">
                        <div className="font-medium truncate">{dev.name}</div>
                        <div className="text-[10px] text-[var(--text-secondary)] font-mono truncate">
                          {dev.mac_addr} · {dev.broadcast_ip}:{dev.port}
                        </div>
                      </div>
                      <div className="flex items-center gap-1 shrink-0">
                        <button
                          disabled={wakingId === dev.id}
                          onClick={() => {
                            setWakingId(dev.id);
                            void api
                              .wakeWOLDevice(dev.id)
                              .then(() => window.alert(`已向 ${dev.name} (${dev.mac_addr}) 发送 WOL 唤醒包`))
                              .catch((e) => setActionError((e as Error).message))
                              .finally(() => setWakingId(''));
                          }}
                          className="px-2.5 py-1 rounded-lg bg-emerald-500/20 hover:bg-emerald-500/30 text-emerald-300 flex items-center gap-1 cursor-pointer"
                        >
                          <Power size={11} />
                          <span>{wakingId === dev.id ? '发送中' : '唤醒'}</span>
                        </button>
                        <button
                          onClick={() => {
                            void api
                              .deleteWOLDevice(dev.id)
                              .then(() => setWolDevices((prev) => prev.filter((x) => x.id !== dev.id)))
                              .catch((e) => setActionError((e as Error).message));
                          }}
                          className="p-1.5 rounded-lg hover:bg-rose-500/20 text-rose-400 cursor-pointer"
                          title="删除设备"
                        >
                          <Trash2 size={12} />
                        </button>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>
          </div>
        ) : null}
      </div>

      {/* Container Logs Modal */}
      {logsModal && (
        <div className="fixed inset-0 z-60 flex items-center justify-center p-4 bg-black/65 backdrop-blur-sm">
          <div className="glass-surface w-full max-w-4xl h-[80vh] rounded-2xl p-4 shadow-2xl flex flex-col gap-3">
            <div className="flex items-center justify-between gap-2 flex-wrap">
              <div className="flex items-center gap-2">
                <FileText size={16} className="text-sky-400" />
                <span className="text-sm font-semibold">容器日志 · {logsModal.name}</span>
              </div>
              <div className="flex items-center gap-2 text-xs">
                <div className="relative">
                  <Search size={12} className="absolute left-2.5 top-1/2 -translate-y-1/2 text-[var(--text-muted)]" />
                  <input
                    value={logsModal.query}
                    onChange={(e) => setLogsModal({ ...logsModal, query: e.target.value })}
                    placeholder="过滤关键词..."
                    className="pl-7 pr-2.5 py-1 rounded-lg bg-[var(--input-bg)] border border-[var(--card-border)]"
                  />
                </div>
                <select
                  value={logsModal.tail}
                  onChange={(e) => {
                    const tail = Number(e.target.value) || 200;
                    const cid = logsModal.cid;
                    setLogsModal({ ...logsModal, tail, loading: true });
                    if (selectedHost) {
                      void fetchContainerLogs(selectedHost.id, cid, tail)
                        .then((logs) =>
                          setLogsModal((prev) =>
                            prev && prev.cid === cid ? { ...prev, logs, loading: false } : prev
                          )
                        )
                        .catch((err) =>
                          setLogsModal((prev) =>
                            prev && prev.cid === cid
                              ? { ...prev, logs: `读取失败: ${(err as Error).message}`, loading: false }
                              : prev
                          )
                        );
                    }
                  }}
                  className="px-2 py-1 rounded-lg bg-[var(--input-bg)] border border-[var(--card-border)]"
                >
                  <option value={100}>100 行</option>
                  <option value={200}>200 行</option>
                  <option value={500}>500 行</option>
                  <option value={1000}>1000 行</option>
                </select>
                <button
                  onClick={() => void navigator.clipboard.writeText(logsModal.logs)}
                  className="p-1.5 rounded-lg bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] cursor-pointer"
                  title="复制日志"
                >
                  <Copy size={13} />
                </button>
                <button
                  onClick={() => {
                    const blob = new Blob([logsModal.logs], { type: 'text/plain;charset=utf-8' });
                    const url = URL.createObjectURL(blob);
                    const a = document.createElement('a');
                    a.href = url;
                    a.download = `${logsModal.name}.log`;
                    a.click();
                    URL.revokeObjectURL(url);
                  }}
                  className="p-1.5 rounded-lg bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] cursor-pointer"
                  title="下载 .log"
                >
                  <Download size={13} />
                </button>
                <button
                  onClick={() => setLogsModal(null)}
                  className="p-1.5 rounded-lg hover:bg-[var(--surface-pill)] cursor-pointer"
                >
                  <X size={15} />
                </button>
              </div>
            </div>
            <pre className="flex-1 overflow-auto rounded-xl bg-slate-950/90 border border-white/10 p-3 font-mono text-[11px] leading-relaxed text-slate-200 whitespace-pre-wrap break-all">
              {logsModal.loading
                ? '正在拉取容器日志...'
                : (logsModal.query
                    ? logsModal.logs
                        .split('\n')
                        .filter((line) => line.toLowerCase().includes(logsModal.query.toLowerCase()))
                        .join('\n')
                    : logsModal.logs) || '(暂无日志输出)'}
            </pre>
          </div>
        </div>
      )}

      {/* Add Host / Install Token Modal */}
      {addOpen && (
        <div className="fixed inset-0 z-60 flex items-center justify-center p-4 bg-black/60 backdrop-blur-sm">
          <div className="glass-surface w-full max-w-lg rounded-2xl p-6 shadow-2xl space-y-4">
            <div className="flex items-center justify-between">
              <h3 className="text-base font-semibold">
                {tokenBundle ? '部署远程节点 Agent' : '新增主机节点'}
              </h3>
              <button
                onClick={() => {
                  setAddOpen(false);
                  setTokenBundle(null);
                }}
                className="p-1 rounded-lg hover:bg-[var(--surface-pill)] cursor-pointer"
              >
                <X size={16} />
              </button>
            </div>

            {!tokenBundle ? (
              <form onSubmit={handleCreateHostSubmit} className="space-y-4 text-xs">
                <div>
                  <label className="block mb-1.5 text-[var(--text-secondary)]">设备平台 / 接入方式</label>
                  <div className="grid grid-cols-2 sm:grid-cols-3 gap-2">
                    {(
                      [
                        ['docker', 'Docker 容器'],
                        ['linux', 'Linux / OpenWrt'],
                        ['macos', 'macOS (Mac)'],
                        ['windows', 'Windows PC'],
                        ['probe_only', '无 Agent 纯探活'],
                      ] as [PlatformKind, string][]
                    ).map(([k, label]) => (
                      <button
                        type="button"
                        key={k}
                        onClick={() => setNewPlatform(k)}
                        className={`px-3 py-2 rounded-xl border text-left cursor-pointer ${
                          newPlatform === k
                            ? 'border-sky-400 bg-sky-500/20 text-sky-300 font-medium'
                            : 'border-[var(--card-border)] bg-[var(--surface-pill)]'
                        }`}
                      >
                        {label}
                      </button>
                    ))}
                  </div>
                </div>

                <div>
                  <label className="block mb-1 text-[var(--text-secondary)]">主机名称</label>
                  <input
                    required
                    value={newName}
                    onChange={(e) => setNewName(e.target.value)}
                    placeholder="例如 Mac-Mini / OpenWrt / Win-Workstation"
                    className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                  />
                </div>

                <div>
                  <label className="block mb-1 text-[var(--text-secondary)]">内网 IP（用于一键纳管容器默认地址）</label>
                  <input
                    value={newLanIP}
                    onChange={(e) => setNewLanIP(e.target.value)}
                    placeholder="192.168.1.20"
                    className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                  />
                </div>

                <div className="flex justify-end gap-2 pt-2">
                  <button
                    type="button"
                    onClick={() => setAddOpen(false)}
                    className="px-4 py-2 rounded-xl bg-[var(--surface-pill)] cursor-pointer"
                  >
                    取消
                  </button>
                  <button
                    type="submit"
                    disabled={creatingHost}
                    className="px-4 py-2 rounded-xl bg-sky-500 hover:bg-sky-400 text-slate-950 font-medium cursor-pointer"
                  >
                    {creatingHost ? '创建中...' : '创建并生成凭证'}
                  </button>
                </div>
              </form>
            ) : (
              <div className="space-y-4 text-xs">
                <div className="p-3 rounded-xl bg-amber-500/12 border border-amber-500/30 text-amber-200">
                  请妥善保存此一次性 Agent Token（服务端仅存 SHA-256 哈希，关闭弹窗后无法再次查看明文）：
                  <div className="mt-1.5 font-mono text-[11px] break-all select-all text-white">
                    {tokenBundle.token}
                  </div>
                </div>

                <div className="flex gap-1.5 flex-wrap">
                  {(['docker', 'linux', 'macos', 'windows'] as const).map((plat) => (
                    <button
                      key={plat}
                      onClick={() => setTokenBundle({ ...tokenBundle, platform: plat })}
                      className={`px-2.5 py-1 rounded-lg cursor-pointer ${
                        tokenBundle.platform === plat
                          ? 'bg-sky-500 text-slate-950 font-medium'
                          : 'bg-[var(--surface-pill)]'
                      }`}
                    >
                      {plat.toUpperCase()}
                    </button>
                  ))}
                </div>

                <div className="relative p-3 rounded-xl bg-slate-950/85 border border-white/10 font-mono text-[11px] text-slate-200 whitespace-pre-wrap break-all">
                  {tokenBundle.commands[tokenBundle.platform] || tokenBundle.commands.linux}
                  <button
                    onClick={() =>
                      copyCommand(tokenBundle.commands[tokenBundle.platform] || tokenBundle.commands.linux)
                    }
                    className="absolute top-2 right-2 p-1.5 rounded-lg bg-white/10 hover:bg-white/20 cursor-pointer"
                    title="复制命令"
                  >
                    {copiedCmd ? <Check size={13} className="text-emerald-400" /> : <Copy size={13} />}
                  </button>
                </div>

                <div className="flex justify-end">
                  <button
                    onClick={() => {
                      setAddOpen(false);
                      setTokenBundle(null);
                    }}
                    className="px-4 py-2 rounded-xl bg-sky-500 text-slate-950 font-medium cursor-pointer"
                  >
                    完成
                  </button>
                </div>
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  );
}

function StatBox({
  label,
  value,
  sub,
  iconLeft,
  iconSub,
}: {
  label: string;
  value: string;
  sub: string;
  iconLeft?: React.ReactNode;
  iconSub?: React.ReactNode;
}) {
  return (
    <div className="p-2.5 rounded-xl bg-[var(--surface-pill)] border border-[var(--card-border)]">
      <div className="text-[11px] text-[var(--text-muted)]">{label}</div>
      <div className="mt-0.5 text-sm font-semibold tabular-nums flex items-center gap-1">
        {iconLeft}
        <span>{value}</span>
      </div>
      <div className="text-[10px] text-[var(--text-secondary)] truncate tabular-nums flex items-center gap-1 mt-0.5">
        {iconSub}
        <span>{sub}</span>
      </div>
    </div>
  );
}
