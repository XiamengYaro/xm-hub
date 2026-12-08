import { useEffect, useMemo, useState, type FormEvent } from 'react';
import {
  Activity,
  Archive,
  ArrowDownUp,
  BarChart3,
  Check,
  CheckCircle2,
  Copy,
  Edit3,
  ExternalLink,
  Info,
  Link2,
  Lock,
  Network,
  Plus,
  RefreshCw,
  RotateCcw,
  Settings,
  ShieldCheck,
  Trash2,
  X,
} from 'lucide-react';
import { Sparkline } from '../../components/Sparkline';
import { formatBytes } from '../../lib/network';
import { useDashboardStore } from '../../stores/useDashboardStore';
import { useFrpStore, type FrpDrawerTab } from '../../stores/useFrpStore';
import { useHostsStore } from '../../stores/useHostsStore';
import type {
  FrpConfigUpdate,
  FrpProxyInput,
  FrpRestoreResult,
  FrpTestResult,
  FrpTraffic,
  FrpTunnel,
} from '../../types/api';

type ProtoFilter = 'all' | 'http' | 'tcp' | 'udp';
type SortMode = 'default' | 'traffic' | 'conns' | 'name';

function formatUnixTime(sec?: number): string {
  if (!sec || sec <= 0) return '--';
  return new Date(sec * 1000).toLocaleString();
}

function dayLabelFromOffset(idx: number, total: number): string {
  const diff = total - 1 - idx;
  if (diff === 0) return '今天';
  if (diff === 1) return '昨天';
  if (diff === 2) return '前天';
  return `${diff}天前`;
}

export function FrpDrawer() {
  const open = useFrpStore((s) => s.drawerOpen);
  const activeTab = useFrpStore((s) => s.activeTab);
  const overview = useFrpStore((s) => s.overview);
  const config = useFrpStore((s) => s.config);
  const snapshots = useFrpStore((s) => s.snapshots);
  const loading = useFrpStore((s) => s.loading);
  const error = useFrpStore((s) => s.error);
  const draftTunnel = useFrpStore((s) => s.draftTunnel);

  const closeDrawer = useFrpStore((s) => s.closeDrawer);
  const setActiveTab = useFrpStore((s) => s.setActiveTab);
  const clearDraft = useFrpStore((s) => s.clearDraft);
  const fetchOverview = useFrpStore((s) => s.fetchOverview);
  const fetchConfig = useFrpStore((s) => s.fetchConfig);
  const saveConfig = useFrpStore((s) => s.saveConfig);
  const testConnection = useFrpStore((s) => s.testConnection);
  const createProxy = useFrpStore((s) => s.createProxy);
  const updateProxy = useFrpStore((s) => s.updateProxy);
  const deleteProxy = useFrpStore((s) => s.deleteProxy);
  const fetchTraffic = useFrpStore((s) => s.fetchTraffic);
  const clearOffline = useFrpStore((s) => s.clearOffline);
  const fetchSnapshots = useFrpStore((s) => s.fetchSnapshots);
  const createSnapshot = useFrpStore((s) => s.createSnapshot);
  const restoreSnapshot = useFrpStore((s) => s.restoreSnapshot);

  const services = useDashboardStore((s) => s.services);
  const fetchDashboard = useDashboardStore((s) => s.fetchDashboard);
  const hosts = useHostsStore((s) => s.hosts);

  const [search, setSearch] = useState('');
  const [protoFilter, setProtoFilter] = useState<ProtoFilter>('all');
  const [sortMode, setSortMode] = useState<SortMode>('default');
  const [copiedName, setCopiedName] = useState('');
  const [actionMsg, setActionMsg] = useState('');
  const [actionErr, setActionErr] = useState('');
  const [httpSetupTipDomain, setHttpSetupTipDomain] = useState('');

  // Tunnel Create/Edit Form state
  const [formOpen, setFormOpen] = useState(false);
  const [editingName, setEditingName] = useState<string | null>(null);
  const [editingProtected, setEditingProtected] = useState(false);
  const [fName, setFName] = useState('');
  const [fType, setFType] = useState<'http' | 'https' | 'tcp' | 'udp'>('http');
  const [fLocalIP, setFLocalIP] = useState('127.0.0.1');
  const [fLocalPort, setFLocalPort] = useState('');
  const [fRemotePort, setFRemotePort] = useState('');
  const [fDomains, setFDomains] = useState('');
  const [fBandwidth, setFBandwidth] = useState('');
  const [fSyncServiceID, setFSyncServiceID] = useState('');
  const [submittingForm, setSubmittingForm] = useState(false);

  // 7-day traffic expandable row
  const [expandedTrafficName, setExpandedTrafficName] = useState<string | null>(null);
  const [trafficCache, setTrafficCache] = useState<Record<string, FrpTraffic>>({});
  const [trafficLoading, setTrafficLoading] = useState(false);

  // Snapshots tab state
  const [creatingSnap, setCreatingSnap] = useState(false);
  const [restoringFile, setRestoringFile] = useState('');
  const [restoreResult, setRestoreResult] = useState<FrpRestoreResult | null>(null);

  // Settings tab state
  const [cfgEnabled, setCfgEnabled] = useState(true);
  const [frpcEnabled, setFrpcEnabled] = useState(true);
  const [frpcHostID, setFrpcHostID] = useState('local');
  const [frpcURL, setFrpcURL] = useState('http://127.0.0.1:7400');
  const [frpcUser, setFrpcUser] = useState('');
  const [frpcPass, setFrpcPass] = useState('');
  const [frpcClearPass, setFrpcClearPass] = useState(false);
  const [frpsEnabled, setFrpsEnabled] = useState(true);
  const [frpsHostID, setFrpsHostID] = useState('local');
  const [frpsURL, setFrpsURL] = useState('http://127.0.0.1:7500');
  const [frpsUser, setFrpsUser] = useState('');
  const [frpsPass, setFrpsPass] = useState('');
  const [frpsClearPass, setFrpsClearPass] = useState(false);
  const [domainSuffix, setDomainSuffix] = useState('');
  const [publicHost, setPublicHost] = useState('');
  const [protectedInput, setProtectedInput] = useState('');
  const [savingCfg, setSavingCfg] = useState(false);
  const [testingCfg, setTestingCfg] = useState(false);
  const [testResult, setTestResult] = useState<FrpTestResult | null>(null);

  useEffect(() => {
    if (!open) return;
    setActionErr('');
    setActionMsg('');
    void fetchOverview().catch(() => {});
    void fetchConfig().catch(() => {});
    void fetchSnapshots().catch(() => {});
  }, [open, fetchOverview, fetchConfig, fetchSnapshots]);

  // Populate settings form when config loads
  useEffect(() => {
    if (!config) return;
    setCfgEnabled(config.enabled);
    setFrpcEnabled(config.frpc.enabled);
    setFrpcHostID(config.frpc.host_id || 'local');
    setFrpcURL(config.frpc.url || '');
    setFrpcUser(config.frpc.username || '');
    setFrpcPass('');
    setFrpcClearPass(false);
    setFrpsEnabled(config.frps.enabled);
    setFrpsHostID(config.frps.host_id || 'local');
    setFrpsURL(config.frps.url || '');
    setFrpsUser(config.frps.username || '');
    setFrpsPass('');
    setFrpsClearPass(false);
    setDomainSuffix(config.default_domain_suffix || '');
    setPublicHost(config.public_host || '');
    setProtectedInput((config.protected_proxies || []).join(', '));
  }, [config]);

  // Apply external draft when launched from ServiceModal or HostsDrawer
  useEffect(() => {
    if (!open || !draftTunnel) return;
    const suffix = overview?.default_domain_suffix || config?.default_domain_suffix || '';
    setActiveTab('tunnels');
    setEditingName(null);
    setEditingProtected(false);
    setFName(draftTunnel.name || '');
    setFType(draftTunnel.type || 'http');
    setFLocalIP(draftTunnel.local_ip || '127.0.0.1');
    setFLocalPort(draftTunnel.local_port ? String(draftTunnel.local_port) : '');
    setFRemotePort(draftTunnel.remote_port ? String(draftTunnel.remote_port) : '');
    if (draftTunnel.domain) {
      setFDomains(draftTunnel.domain);
    } else if (draftTunnel.name && suffix && (draftTunnel.type || 'http') === 'http') {
      setFDomains(`${draftTunnel.name.toLowerCase()}.${suffix}`);
    } else {
      setFDomains('');
    }
    setFBandwidth(draftTunnel.bandwidth_limit || '');
    setFSyncServiceID(draftTunnel.sync_service_id || '');
    setFormOpen(true);
    clearDraft();
  }, [open, draftTunnel, overview?.default_domain_suffix, config?.default_domain_suffix, setActiveTab, clearDraft]);

  const serviceOptions = useMemo(
    () => services.filter((s) => s.widget_type === 'service'),
    [services]
  );

  const filteredTunnels = useMemo(() => {
    const list = overview?.tunnels || [];
    const q = search.trim().toLowerCase();
    const filtered = list.filter((t) => {
      if (protoFilter !== 'all') {
        if (protoFilter === 'http') {
          if (t.type !== 'http' && t.type !== 'https') return false;
        } else if (t.type !== protoFilter) {
          return false;
        }
      }
      if (!q) return true;
      const hay = [
        t.name,
        t.type,
        t.local_ip,
        String(t.local_port || ''),
        String(t.remote_port || ''),
        t.remote_addr || '',
        t.matched_service_name || '',
        t.client_hostname || '',
        t.client_ip || '',
        ...(t.custom_domains || []),
      ]
        .join(' ')
        .toLowerCase();
      return hay.includes(q);
    });
    if (sortMode === 'default') return filtered;
    return [...filtered].sort((a, b) => {
      if (sortMode === 'traffic') {
        return (
          b.today_traffic_in +
          b.today_traffic_out -
          (a.today_traffic_in + a.today_traffic_out)
        );
      }
      if (sortMode === 'conns') {
        if (b.cur_conns !== a.cur_conns) return b.cur_conns - a.cur_conns;
        return (
          b.today_traffic_in +
          b.today_traffic_out -
          (a.today_traffic_in + a.today_traffic_out)
        );
      }
      return a.name.localeCompare(b.name);
    });
  }, [overview?.tunnels, search, protoFilter, sortMode]);

  if (!open) return null;

  const openCreateForm = () => {
    setEditingName(null);
    setEditingProtected(false);
    setFName('');
    setFType('http');
    setFLocalIP('127.0.0.1');
    setFLocalPort('');
    setFRemotePort('');
    setFDomains('');
    setFBandwidth('');
    setFSyncServiceID('');
    setActionErr('');
    setFormOpen(true);
  };

  const openEditForm = (t: FrpTunnel) => {
    setEditingName(t.name);
    setEditingProtected(t.protected);
    setFName(t.name);
    const validType =
      t.type === 'https' || t.type === 'tcp' || t.type === 'udp' ? t.type : 'http';
    setFType(validType);
    setFLocalIP(t.local_ip || '127.0.0.1');
    setFLocalPort(t.local_port ? String(t.local_port) : '');
    setFRemotePort(t.remote_port ? String(t.remote_port) : '');
    setFDomains((t.custom_domains || []).join(', '));
    setFBandwidth(t.bandwidth_limit || '');
    setFSyncServiceID(t.matched_service_id || '');
    setActionErr('');
    setFormOpen(true);
  };

  const handleSubmitForm = async (e: FormEvent) => {
    e.preventDefault();
    setActionErr('');
    setActionMsg('');
    const localPort = Number(fLocalPort);
    if (!localPort || localPort < 1 || localPort > 65535) {
      setActionErr('内网端口必须在 1–65535 之间');
      return;
    }

    const payload: FrpProxyInput = {
      name: (editingName || fName).trim(),
      type: fType,
      local_ip: fLocalIP.trim() || '127.0.0.1',
      local_port: localPort,
      bandwidth_limit: fBandwidth.trim() || undefined,
      sync_service_id: fSyncServiceID || undefined,
    };

    if (fType === 'tcp' || fType === 'udp') {
      const rp = Number(fRemotePort);
      if (!rp || rp < 1 || rp > 65535) {
        setActionErr('TCP / UDP 隧道必须填写有效的公网端口 (1–65535)');
        return;
      }
      payload.remote_port = rp;
    } else {
      const domains = fDomains
        .split(/[,，\s]+/)
        .map((d) => d.trim())
        .filter(Boolean);
      if (domains.length === 0) {
        setActionErr('HTTP / HTTPS 隧道至少填写一个域名');
        return;
      }
      payload.custom_domains = domains;
    }

    setSubmittingForm(true);
    try {
      if (editingName) {
        await updateProxy(editingName, payload);
        setActionMsg(`隧道「${editingName}」已更新`);
      } else {
        await createProxy(payload);
        setActionMsg(`隧道「${payload.name}」已创建`);
        if ((fType === 'http' || fType === 'https') && payload.custom_domains?.[0]) {
          setHttpSetupTipDomain(payload.custom_domains[0]);
        }
      }
      if (payload.sync_service_id) {
        void fetchDashboard().catch(() => {});
      }
      setFormOpen(false);
    } catch (err) {
      setActionErr((err as Error).message);
    } finally {
      setSubmittingForm(false);
    }
  };

  const handleDelete = async (t: FrpTunnel) => {
    if (t.protected) {
      setActionErr(`隧道「${t.name}」为受保护核心管理通道，禁止删除`);
      return;
    }
    if (!window.confirm(`确定删除隧道「${t.name}」？删除前将自动保存一份快照。`)) {
      return;
    }
    setActionErr('');
    setActionMsg('');
    try {
      await deleteProxy(t.name);
      setActionMsg(`已删除隧道「${t.name}」`);
    } catch (err) {
      setActionErr((err as Error).message);
    }
  };

  const handleToggleTraffic = async (t: FrpTunnel) => {
    if (expandedTrafficName === t.name) {
      setExpandedTrafficName(null);
      return;
    }
    setExpandedTrafficName(t.name);
    if (trafficCache[t.name] || !overview?.frps_ok) return;
    setTrafficLoading(true);
    try {
      const data = await fetchTraffic(t.name);
      setTrafficCache((prev) => ({ ...prev, [t.name]: data }));
    } catch (err) {
      setActionErr((err as Error).message);
    } finally {
      setTrafficLoading(false);
    }
  };

  const getPublicAccessUrl = (t: FrpTunnel): string => {
    if ((t.type === 'http' || t.type === 'https') && t.custom_domains?.[0]) {
      return `https://${t.custom_domains[0]}`;
    }
    if (t.type === 'tcp' && t.remote_port) {
      const host = overview?.public_host || t.remote_addr?.split(':')[0] || '';
      if (host) return `http://${host}:${t.remote_port}`;
    }
    return t.remote_addr || '';
  };

  const handleCopy = (name: string, text: string) => {
    if (!text) return;
    void navigator.clipboard.writeText(text);
    setCopiedName(name);
    window.setTimeout(() => setCopiedName(''), 1500);
  };

  const buildConfigPayload = (): FrpConfigUpdate => ({
    enabled: cfgEnabled,
    frpc: {
      enabled: frpcEnabled,
      host_id: frpcHostID,
      url: frpcURL.trim(),
      username: frpcUser.trim(),
      password: frpcPass,
      clear_password: frpcClearPass,
    },
    frps: {
      enabled: frpsEnabled,
      host_id: frpsHostID,
      url: frpsURL.trim(),
      username: frpsUser.trim(),
      password: frpsPass,
      clear_password: frpsClearPass,
    },
    protected_proxies: protectedInput
      .split(/[,，\n]+/)
      .map((s) => s.trim())
      .filter(Boolean),
    default_domain_suffix: domainSuffix.trim().replace(/^\.+/, ''),
    public_host: publicHost.trim(),
  });

  const handleSaveConfig = async (e: FormEvent) => {
    e.preventDefault();
    setSavingCfg(true);
    setActionErr('');
    setActionMsg('');
    try {
      await saveConfig(buildConfigPayload());
      setActionMsg('FRP 连接配置已加密保存');
    } catch (err) {
      setActionErr((err as Error).message);
    } finally {
      setSavingCfg(false);
    }
  };

  const handleTestConfig = async () => {
    setTestingCfg(true);
    setTestResult(null);
    setActionErr('');
    try {
      const res = await testConnection(buildConfigPayload());
      setTestResult(res);
    } catch (err) {
      setActionErr((err as Error).message);
    } finally {
      setTestingCfg(false);
    }
  };

  const handleCreateSnapshot = async () => {
    setCreatingSnap(true);
    setActionErr('');
    setActionMsg('');
    try {
      const snap = await createSnapshot();
      setActionMsg(`已创建配置快照：${snap.filename}（共 ${snap.proxy_count} 条隧道）`);
    } catch (err) {
      setActionErr((err as Error).message);
    } finally {
      setCreatingSnap(false);
    }
  };

  const handleRestoreSnapshot = async (filename: string) => {
    if (!window.confirm(`确定从快照「${filename}」恢复缺失的隧道到 frpc？（已存在的同名隧道将自动跳过）`)) {
      return;
    }
    setRestoringFile(filename);
    setRestoreResult(null);
    setActionErr('');
    try {
      const res = await restoreSnapshot(filename);
      setRestoreResult(res);
    } catch (err) {
      setActionErr((err as Error).message);
    } finally {
      setRestoringFile('');
    }
  };

  const srvInfo = overview?.server_info;
  const totalOnline = (overview?.tunnels || []).filter(
    (t) => t.status === 'running' || t.status === 'online'
  ).length;
  const suffixHint = overview?.default_domain_suffix || config?.default_domain_suffix || '';

  return (
    <div className="fixed inset-0 z-50 flex justify-end bg-black/45 backdrop-blur-xs">
      <div className="w-full max-w-3xl h-full glass-surface border-l border-[var(--card-border)] flex flex-col overflow-hidden shadow-2xl">
        {/* Header */}
        <div className="px-6 py-4 border-b border-[var(--card-border)] flex items-center justify-between gap-3">
          <div className="flex items-center gap-2.5">
            <div className="w-9 h-9 rounded-xl bg-sky-500/15 border border-sky-400/25 flex items-center justify-center text-sky-400">
              <Network size={18} />
            </div>
            <div>
              <h2 className="text-base font-semibold">FRP 内网穿透管理</h2>
              <p className="text-xs text-[var(--text-secondary)]">
                统一管理 NAS 隧道、阿里云服务端流量与自动防丢快照
              </p>
            </div>
          </div>

          <div className="flex items-center gap-2">
            <button
              onClick={() => {
                setActionErr('');
                void fetchOverview().catch(() => {});
              }}
              disabled={loading}
              className="px-3 py-1.5 rounded-xl text-xs bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] border border-[var(--card-border)] flex items-center gap-1.5 cursor-pointer disabled:opacity-50"
            >
              <RefreshCw size={13} className={loading ? 'animate-spin' : ''} />
              <span>刷新</span>
            </button>
            <button
              onClick={closeDrawer}
              className="p-2 rounded-xl hover:bg-[var(--surface-pill)] text-[var(--text-secondary)] cursor-pointer"
            >
              <X size={16} />
            </button>
          </div>
        </div>

        {/* Sub-Navigation Tabs */}
        <div className="px-6 pt-3 pb-2 border-b border-[var(--card-border)] flex items-center gap-2">
          {(
            [
              ['tunnels', '隧道管理', Network],
              ['snapshots', '配置快照', Archive],
              ['settings', '连接配置', Settings],
            ] as [FrpDrawerTab, string, typeof Network][]
          ).map(([id, label, Icon]) => {
            const active = activeTab === id;
            return (
              <button
                key={id}
                onClick={() => {
                  setActionErr('');
                  setActionMsg('');
                  setActiveTab(id);
                }}
                className={`px-3 py-1.5 rounded-xl text-xs font-medium flex items-center gap-1.5 border transition cursor-pointer ${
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
                <Icon size={13} />
                <span>{label}</span>
                {id === 'snapshots' && snapshots.length > 0 && (
                  <span className="px-1.5 py-0.2 rounded-full text-[10px] bg-[var(--input-bg)] tabular-nums">
                    {snapshots.length}
                  </span>
                )}
              </button>
            );
          })}
        </div>

        {/* Global Alerts */}
        <div className="px-6 pt-3 space-y-2">
          {(error || actionErr) && (
            <div className="px-3.5 py-2.5 rounded-xl bg-rose-500/15 border border-rose-500/30 text-xs text-rose-300 flex items-center justify-between gap-2">
              <span>{actionErr || error}</span>
              <button onClick={() => setActionErr('')} className="cursor-pointer opacity-70 hover:opacity-100">
                <X size={13} />
              </button>
            </div>
          )}
          {actionMsg && (
            <div className="px-3.5 py-2.5 rounded-xl bg-emerald-500/15 border border-emerald-500/30 text-xs text-emerald-300 flex items-center justify-between gap-2">
              <span className="flex items-center gap-1.5">
                <CheckCircle2 size={14} />
                {actionMsg}
              </span>
              <button onClick={() => setActionMsg('')} className="cursor-pointer opacity-70 hover:opacity-100">
                <X size={13} />
              </button>
            </div>
          )}
          {httpSetupTipDomain && (
            <div className="px-3.5 py-2.5 rounded-xl bg-sky-500/12 border border-sky-400/30 text-xs text-sky-200 flex items-start justify-between gap-2">
              <div className="flex items-start gap-2">
                <Info size={14} className="shrink-0 mt-0.5 text-sky-400" />
                <div>
                  HTTP 隧道已写入 frpc（<span className="font-mono">{httpSetupTipDomain}</span>）。如需启用公网
                  HTTPS，请先配置 DNS 解析，并到阿里云 <strong>1Panel → 网站 → 反向代理</strong> 指向{' '}
                  <code className="px-1 py-0.5 rounded bg-black/25">http://127.0.0.1:18080</code>{' '}
                  与申请 SSL 证书。
                </div>
              </div>
              <button
                onClick={() => setHttpSetupTipDomain('')}
                className="cursor-pointer opacity-70 hover:opacity-100"
              >
                <X size={13} />
              </button>
            </div>
          )}
        </div>

        {/* Drawer Body */}
        <div className="flex-1 overflow-y-auto px-6 py-4 space-y-5">
          {/* TAB 1: TUNNELS */}
          {activeTab === 'tunnels' && (
            <>
              {/* KPI Overview */}
              {!overview?.configured ? (
                <div className="glass-panel p-5 text-center space-y-3">
                  <div className="text-sm font-medium">尚未配置 FRP 连接</div>
                  <p className="text-xs text-[var(--text-secondary)]">
                    配置 NAS 的 frpc Store API 与阿里云 frps Dashboard 地址后即可集中管理所有穿透隧道。
                  </p>
                  <button
                    onClick={() => setActiveTab('settings')}
                    className="px-4 py-2 rounded-xl text-xs font-medium bg-sky-500 hover:bg-sky-400 text-slate-950 cursor-pointer"
                  >
                    前往配置 FRP 连接
                  </button>
                </div>
              ) : (
                <>
                  <div className="grid grid-cols-2 sm:grid-cols-4 gap-3 text-xs">
                    <div className="glass-panel p-3.5">
                      <div className="text-[var(--text-secondary)] flex items-center justify-between">
                        <span>在线隧道</span>
                        <span
                          className={`w-2 h-2 rounded-full ${
                            overview.frpc_ok ? 'bg-emerald-400' : 'bg-rose-400'
                          }`}
                        />
                      </div>
                      <div className="text-lg font-semibold tabular-nums mt-1">
                        {totalOnline} / {(overview.tunnels || []).length}
                      </div>
                      <div className="text-[11px] text-[var(--text-muted)] truncate mt-0.5">
                        {srvInfo && Object.keys(srvInfo.proxy_type_count || {}).length > 0
                          ? Object.entries(srvInfo.proxy_type_count)
                              .map(([k, v]) => `${k.toUpperCase()} ${v}`)
                              .join(' · ')
                          : overview.frpc_ok
                            ? 'frpc 运行正常'
                            : `frpc 异常: ${overview.frpc_error}`}
                      </div>
                    </div>

                    <div className="glass-panel p-3.5">
                      <div className="text-[var(--text-secondary)] flex items-center justify-between">
                        <span>连接与客户端</span>
                        {overview.frps_host_id && overview.frps_host_id !== 'local' && (
                          <span className="px-1.5 py-0.5 rounded text-[9px] bg-sky-500/15 text-sky-300">
                            Agent 代理
                          </span>
                        )}
                      </div>
                      <div className="text-lg font-semibold tabular-nums mt-1">
                        {srvInfo ? `${srvInfo.cur_conns} 连接` : '--'}
                      </div>
                      <div className="text-[11px] text-[var(--text-muted)] truncate mt-0.5">
                        {overview.frps_ok
                          ? `客户端 ${srvInfo?.client_counts ?? 0} · 池上限 ${srvInfo?.max_pool_count ?? '--'} · :${srvInfo?.bind_port || '--'}`
                          : `frps 未连接: ${overview.frps_error || ''}`}
                      </div>
                    </div>

                    <div className="glass-panel p-3.5">
                      <div className="text-[var(--text-secondary)] flex items-center gap-1">
                        <Activity size={12} className="text-emerald-400" />
                        <span>今日流量（入 / 出）</span>
                      </div>
                      <div className="text-sm font-semibold tabular-nums mt-1.5">
                        {srvInfo
                          ? `${formatBytes(srvInfo.today_traffic_in)} / ${formatBytes(srvInfo.today_traffic_out)}`
                          : '--'}
                      </div>
                      <div className="text-[11px] text-[var(--text-muted)] truncate mt-1">
                        frps {srvInfo?.version ? `v${srvInfo.version}` : '--'} · HTTP :{srvInfo?.vhost_http_port || '--'}
                      </div>
                    </div>

                    <div className="glass-panel p-3.5">
                      <div className="text-[var(--text-secondary)] flex items-center gap-1">
                        <ArrowDownUp size={12} className="text-sky-400" />
                        <span>历史累计（入 / 出）</span>
                      </div>
                      <div className="text-sm font-semibold tabular-nums mt-1.5">
                        {srvInfo
                          ? `${formatBytes(srvInfo.total_traffic_in)} / ${formatBytes(srvInfo.total_traffic_out)}`
                          : '--'}
                      </div>
                      <div className="text-[11px] text-[var(--text-muted)] truncate mt-1">
                        公网出口 {overview.public_host || '未设置'}
                      </div>
                    </div>
                  </div>

                  {/* Connected Clients Strip */}
                  {(overview.clients || []).length > 0 && (
                    <div className="glass-panel px-3.5 py-2.5 text-[11px] flex flex-wrap items-center justify-between gap-2">
                      {(overview.clients || []).map((c) => (
                        <div key={c.client_id} className="flex flex-wrap items-center gap-x-3 gap-y-1">
                          <span className="inline-flex items-center gap-1.5 font-medium text-[var(--text-primary)]">
                            <span
                              className={`w-2 h-2 rounded-full ${
                                c.online ? 'bg-emerald-400' : 'bg-slate-400'
                              }`}
                            />
                            <span>客户端：{c.hostname || c.client_id}</span>
                          </span>
                          {c.client_ip && (
                            <span className="font-mono text-[var(--text-secondary)]">
                              来源 IP {c.client_ip}
                            </span>
                          )}
                          {c.version && (
                            <span className="px-1.5 py-0.5 rounded bg-[var(--surface-pill)] text-[var(--text-secondary)]">
                              frpc v{c.version}
                              {c.wire_protocol ? ` (${c.wire_protocol})` : ''}
                            </span>
                          )}
                          <span className="font-mono text-[var(--text-muted)]">
                            ID: {c.client_id}
                          </span>
                          {c.last_connected_at ? (
                            <span className="text-[var(--text-muted)]">
                              连接于 {formatUnixTime(c.last_connected_at)}
                            </span>
                          ) : null}
                        </div>
                      ))}
                    </div>
                  )}

                  {/* Toolbar */}
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <div className="flex items-center gap-2 flex-wrap flex-1 min-w-[220px]">
                      <input
                        value={search}
                        onChange={(e) => setSearch(e.target.value)}
                        placeholder="搜索隧道名、域名、端口或关联服务..."
                        className="w-full sm:w-52 px-3 py-1.5 rounded-xl text-xs bg-[var(--input-bg)] border border-[var(--card-border)]"
                      />
                      <div className="flex items-center gap-1">
                        {(['all', 'http', 'tcp', 'udp'] as ProtoFilter[]).map((p) => (
                          <button
                            key={p}
                            onClick={() => setProtoFilter(p)}
                            className={`px-2.5 py-1 rounded-lg text-[11px] uppercase cursor-pointer border ${
                              protoFilter === p
                                ? 'bg-sky-500/20 text-sky-300 border-sky-400/40 font-medium'
                                : 'bg-[var(--surface-pill)] text-[var(--text-secondary)] border-transparent'
                            }`}
                          >
                            {p === 'all' ? '全部' : p}
                          </button>
                        ))}
                      </div>
                      <select
                        value={sortMode}
                        onChange={(e) => setSortMode(e.target.value as SortMode)}
                        className="px-2.5 py-1 rounded-lg text-[11px] bg-[var(--input-bg)] border border-[var(--card-border)] text-[var(--text-secondary)]"
                        title="隧道排序方式"
                      >
                        <option value="default">默认排序</option>
                        <option value="traffic">今日流量 ↓</option>
                        <option value="conns">当前连接 ↓</option>
                        <option value="name">名称 A-Z</option>
                      </select>
                    </div>

                    <div className="flex items-center gap-2">
                      {overview.frps_ok && (
                        <button
                          onClick={() => {
                            if (window.confirm('清理 frps 上所有历史离线隧道记录？')) {
                              void clearOffline().catch((err) => setActionErr((err as Error).message));
                            }
                          }}
                          className="px-2.5 py-1.5 rounded-xl text-xs bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] border border-[var(--card-border)] text-[var(--text-secondary)] cursor-pointer"
                        >
                          清理离线
                        </button>
                      )}
                      {overview.frpc_ok && (
                        <button
                          onClick={openCreateForm}
                          className="px-3 py-1.5 rounded-xl text-xs font-medium bg-sky-500 hover:bg-sky-400 text-slate-950 flex items-center gap-1.5 cursor-pointer"
                        >
                          <Plus size={14} />
                          <span>新建隧道</span>
                        </button>
                      )}
                    </div>
                  </div>

                  {/* Create / Edit Tunnel Inline Card */}
                  {formOpen && (
                    <form
                      onSubmit={handleSubmitForm}
                      className="glass-panel p-4 border border-sky-400/35 space-y-3 text-xs"
                    >
                      <div className="flex items-center justify-between">
                        <div className="font-semibold flex items-center gap-2">
                          <span>{editingName ? `编辑隧道「${editingName}」` : '新建 FRP 穿透隧道'}</span>
                          {editingProtected && (
                            <span className="px-1.5 py-0.5 rounded bg-amber-500/15 text-amber-300 text-[10px]">
                              受保护隧道（禁止改内网端口）
                            </span>
                          )}
                        </div>
                        <button
                          type="button"
                          onClick={() => setFormOpen(false)}
                          className="p-1 rounded-lg hover:bg-[var(--surface-pill)] cursor-pointer"
                        >
                          <X size={14} />
                        </button>
                      </div>

                      <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
                        <div>
                          <label className="block mb-1 text-[var(--text-secondary)]">隧道名称</label>
                          <input
                            required
                            disabled={Boolean(editingName)}
                            value={fName}
                            onChange={(e) => setFName(e.target.value)}
                            placeholder="例如 emby 或 navidrome"
                            className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)] disabled:opacity-60"
                          />
                        </div>

                        <div>
                          <label className="block mb-1 text-[var(--text-secondary)]">协议类型</label>
                          <select
                            value={fType}
                            onChange={(e) =>
                              setFType(e.target.value as 'http' | 'https' | 'tcp' | 'udp')
                            }
                            className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                          >
                            <option value="http">HTTP（域名转发 · 18080）</option>
                            <option value="https">HTTPS</option>
                            <option value="tcp">TCP（端口映射）</option>
                            <option value="udp">UDP（端口映射）</option>
                          </select>
                        </div>

                        <div>
                          <label className="block mb-1 text-[var(--text-secondary)]">限速（可选）</label>
                          <input
                            value={fBandwidth}
                            onChange={(e) => setFBandwidth(e.target.value)}
                            placeholder="如 10MB 或 500KB"
                            className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                          />
                        </div>
                      </div>

                      <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
                        <div>
                          <label className="block mb-1 text-[var(--text-secondary)]">内网 IP</label>
                          <input
                            value={fLocalIP}
                            onChange={(e) => setFLocalIP(e.target.value)}
                            placeholder="127.0.0.1"
                            className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                          />
                        </div>

                        <div>
                          <label className="block mb-1 text-[var(--text-secondary)]">内网端口</label>
                          <input
                            required
                            type="number"
                            min={1}
                            max={65535}
                            disabled={editingProtected}
                            value={fLocalPort}
                            onChange={(e) => setFLocalPort(e.target.value)}
                            placeholder="7568"
                            className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)] disabled:opacity-60"
                          />
                        </div>

                        {fType === 'tcp' || fType === 'udp' ? (
                          <div>
                            <label className="block mb-1 text-[var(--text-secondary)]">
                              公网映射端口 (remotePort)
                            </label>
                            <input
                              required
                              type="number"
                              min={1}
                              max={65535}
                              value={fRemotePort}
                              onChange={(e) => setFRemotePort(e.target.value)}
                              placeholder="17568"
                              className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                            />
                          </div>
                        ) : (
                          <div>
                            <div className="flex items-center justify-between mb-1">
                              <label className="text-[var(--text-secondary)]">绑定域名</label>
                              {suffixHint && (
                                <button
                                  type="button"
                                  onClick={() => {
                                    const base = (fName || 'app')
                                      .toLowerCase()
                                      .replace(/[^a-z0-9-]/g, '-');
                                    setFDomains(`${base}.${suffixHint}`);
                                  }}
                                  className="text-[11px] text-sky-400 hover:underline cursor-pointer"
                                >
                                  填入 .{suffixHint}
                                </button>
                              )}
                            </div>
                            <input
                              required
                              value={fDomains}
                              onChange={(e) => setFDomains(e.target.value)}
                              placeholder={suffixHint ? `emby.${suffixHint}` : 'app.example.com'}
                              className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                            />
                          </div>
                        )}
                      </div>

                      <div>
                        <label className="block mb-1 text-[var(--text-secondary)]">
                          自动同步外网地址到服务卡片（可选）
                        </label>
                        <select
                          value={fSyncServiceID}
                          onChange={(e) => setFSyncServiceID(e.target.value)}
                          className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                        >
                          <option value="">不自动修改服务卡片外网地址</option>
                          {serviceOptions.map((s) => (
                            <option key={s.id} value={s.id}>
                              {s.name} ({s.internal_url || s.external_url || '无地址'})
                            </option>
                          ))}
                        </select>
                      </div>

                      <div className="flex justify-end gap-2 pt-1">
                        <button
                          type="button"
                          onClick={() => setFormOpen(false)}
                          className="px-3.5 py-1.5 rounded-xl bg-[var(--surface-pill)] cursor-pointer"
                        >
                          取消
                        </button>
                        <button
                          type="submit"
                          disabled={submittingForm}
                          className="px-4 py-1.5 rounded-xl bg-sky-500 hover:bg-sky-400 text-slate-950 font-medium cursor-pointer disabled:opacity-60"
                        >
                          {submittingForm ? '提交中...' : editingName ? '保存更新' : '立即创建'}
                        </button>
                      </div>
                    </form>
                  )}

                  {/* Tunnels List */}
                  <div className="space-y-2.5">
                    {filteredTunnels.length === 0 ? (
                      <div className="text-center py-8 text-xs text-[var(--text-muted)]">
                        没有匹配的 FRP 隧道
                      </div>
                    ) : (
                      filteredTunnels.map((t) => {
                        const isOnline = t.status === 'running' || t.status === 'online';
                        const pubURL = getPublicAccessUrl(t);
                        const isExpanded = expandedTrafficName === t.name;
                        const tr = trafficCache[t.name];

                        const maxTraffic = tr
                          ? Math.max(1, ...tr.traffic_in, ...tr.traffic_out)
                          : 1;
                        const normIn = tr
                          ? tr.traffic_in.map((v) => Math.round((v / maxTraffic) * 100))
                          : [];
                        const normOut = tr
                          ? tr.traffic_out.map((v) => Math.round((v / maxTraffic) * 100))
                          : [];

                        return (
                          <div
                            key={t.name}
                            className="p-3.5 rounded-xl bg-[var(--surface-pill)] border border-[var(--card-border)] space-y-2"
                          >
                            <div className="flex flex-wrap items-center justify-between gap-2">
                              <div className="min-w-0 flex-1">
                                <div className="flex items-center gap-2 flex-wrap">
                                  <span
                                    className={`w-2 h-2 rounded-full shrink-0 ${
                                      isOnline
                                        ? 'bg-emerald-400 shadow-[0_0_8px_#34d399]'
                                        : 'bg-rose-400'
                                    }`}
                                  />
                                  <span className="font-semibold text-xs">{t.name}</span>
                                  <span className="px-1.5 py-0.5 rounded bg-sky-500/15 text-sky-300 text-[10px] uppercase font-medium">
                                    {t.type}
                                  </span>
                                  {t.protected && (
                                    <span
                                      title="核心管理隧道，禁止删除"
                                      className="inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded bg-amber-500/15 text-amber-300 text-[10px]"
                                    >
                                      <Lock size={10} />
                                      受保护
                                    </span>
                                  )}
                                  {t.source && (
                                    <span className="px-1.5 py-0.5 rounded bg-[var(--input-bg)] text-[var(--text-muted)] text-[10px]">
                                      {t.source}
                                    </span>
                                  )}
                                  {t.matched_service_name && (
                                    <span className="inline-flex items-center gap-1 px-1.5 py-0.5 rounded bg-emerald-500/15 text-emerald-300 text-[10px]">
                                      <Link2 size={10} />
                                      {t.matched_service_name}
                                    </span>
                                  )}
                                </div>

                                <div className="text-[11px] text-[var(--text-secondary)] mt-1 flex flex-wrap items-center gap-x-3 gap-y-1">
                                  <span className="font-mono">
                                    {t.local_ip}:{t.local_port || '?'} →{' '}
                                    {t.custom_domains?.join(', ') ||
                                      (t.remote_port
                                        ? `${overview?.public_host || '公网'}:${t.remote_port}`
                                        : t.remote_addr || '--')}
                                  </span>
                                  {overview?.frps_ok && (
                                    <span className="text-[var(--text-muted)] tabular-nums flex flex-wrap items-center gap-2">
                                      <span
                                        className={
                                          t.cur_conns > 0 ? 'text-sky-300 font-medium' : undefined
                                        }
                                      >
                                        {t.cur_conns} 连接
                                      </span>
                                      <span>·</span>
                                      <span>
                                        今日 入 {formatBytes(t.today_traffic_in)} / 出{' '}
                                        {formatBytes(t.today_traffic_out)}
                                      </span>
                                      {t.last_start_time && (
                                        <>
                                          <span>·</span>
                                          <span>上线 {t.last_start_time}</span>
                                        </>
                                      )}
                                    </span>
                                  )}
                                </div>

                                {t.err && (
                                  <div className="text-[11px] text-rose-400 mt-1">{t.err}</div>
                                )}
                              </div>

                              <div className="flex items-center gap-1.5 text-xs">
                                {pubURL && (
                                  <button
                                    onClick={() => handleCopy(t.name, pubURL)}
                                    title={`复制 ${pubURL}`}
                                    className="p-1.5 rounded-lg bg-[var(--input-bg)] hover:bg-[var(--surface-pill-hover)] text-[var(--text-secondary)] cursor-pointer"
                                  >
                                    {copiedName === t.name ? (
                                      <Check size={13} className="text-emerald-400" />
                                    ) : (
                                      <Copy size={13} />
                                    )}
                                  </button>
                                )}
                                {(t.type === 'http' || t.type === 'https') && t.custom_domains?.[0] && (
                                  <a
                                    href={`https://${t.custom_domains[0]}`}
                                    target="_blank"
                                    rel="noopener noreferrer"
                                    title={`打开 https://${t.custom_domains[0]}`}
                                    className="p-1.5 rounded-lg bg-[var(--input-bg)] hover:bg-[var(--surface-pill-hover)] text-sky-400"
                                  >
                                    <ExternalLink size={13} />
                                  </a>
                                )}
                                {overview?.frps_ok && (
                                  <button
                                    onClick={() => void handleToggleTraffic(t)}
                                    title="查看最近 7 天流量趋势"
                                    className={`p-1.5 rounded-lg border cursor-pointer ${
                                      isExpanded
                                        ? 'bg-sky-500/20 border-sky-400/40 text-sky-300'
                                        : 'bg-[var(--input-bg)] border-transparent text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
                                    }`}
                                  >
                                    <BarChart3 size={13} />
                                  </button>
                                )}
                                {overview?.frpc_ok && t.editable && (
                                  <>
                                    <button
                                      onClick={() => openEditForm(t)}
                                      title="编辑隧道"
                                      className="p-1.5 rounded-lg bg-[var(--input-bg)] hover:bg-sky-500/20 text-sky-400 cursor-pointer"
                                    >
                                      <Edit3 size={13} />
                                    </button>
                                    <button
                                      disabled={t.protected}
                                      onClick={() => void handleDelete(t)}
                                      title={t.protected ? '受保护隧道禁止删除' : '删除隧道'}
                                      className="p-1.5 rounded-lg bg-rose-500/15 hover:bg-rose-500/25 text-rose-300 disabled:opacity-35 disabled:cursor-not-allowed cursor-pointer"
                                    >
                                      <Trash2 size={13} />
                                    </button>
                                  </>
                                )}
                              </div>
                            </div>

                            {/* Expanded Details & 7-day Traffic Panel */}
                            {isExpanded && (
                              <div className="pt-2.5 border-t border-[var(--card-border)] space-y-3 text-[11px]">
                                <div className="grid grid-cols-2 sm:grid-cols-3 gap-2 rounded-xl bg-[var(--input-bg)] p-2.5">
                                  <div>
                                    <div className="text-[var(--text-muted)]">客户端节点</div>
                                    <div className="font-mono truncate mt-0.5">
                                      {t.client_hostname || t.client_id || '--'}
                                      {t.client_ip ? ` (${t.client_ip})` : ''}
                                    </div>
                                  </div>
                                  <div>
                                    <div className="text-[var(--text-muted)]">最近上线 / 断开</div>
                                    <div className="tabular-nums truncate mt-0.5">
                                      {t.last_start_time || '--'} / {t.last_close_time || '--'}
                                    </div>
                                  </div>
                                  <div>
                                    <div className="text-[var(--text-muted)]">带宽限制 / 模式</div>
                                    <div className="truncate mt-0.5">
                                      {t.bandwidth_limit || '不限速'}
                                      {t.bandwidth_limit_mode ? ` (${t.bandwidth_limit_mode})` : ''}
                                    </div>
                                  </div>
                                  <div>
                                    <div className="text-[var(--text-muted)]">负载均衡 / 健康检查</div>
                                    <div className="truncate mt-0.5">
                                      {t.load_balancer_group || '默认'} /{' '}
                                      {t.health_check_type || '未启用'}
                                    </div>
                                  </div>
                                  <div>
                                    <div className="text-[var(--text-muted)]">Host 重写 / 插件</div>
                                    <div className="truncate mt-0.5">
                                      {t.host_header_rewrite || '透传'} / {t.plugin || '无'}
                                    </div>
                                  </div>
                                  <div>
                                    <div className="text-[var(--text-muted)]">客户端 ID</div>
                                    <div className="font-mono truncate mt-0.5">
                                      {t.client_id || '--'}
                                    </div>
                                  </div>
                                </div>

                                {trafficLoading && !tr ? (
                                  <div className="text-[var(--text-muted)]">
                                    正在加载 7 日流量数据...
                                  </div>
                                ) : tr ? (
                                  <div className="space-y-2">
                                    <div className="flex flex-col sm:flex-row sm:items-center gap-3">
                                      <div className="flex-1 min-w-0">
                                        <Sparkline
                                          values={normOut}
                                          secondaryValues={normIn}
                                          height={44}
                                          primaryColor="#38bdf8"
                                          secondaryColor="#34d399"
                                        />
                                      </div>
                                      <div className="text-[var(--text-secondary)] space-y-0.5 tabular-nums shrink-0">
                                        <div className="text-sky-300">
                                          7 日出站总计：
                                          {formatBytes(tr.traffic_out.reduce((a, b) => a + b, 0))}
                                        </div>
                                        <div className="text-emerald-300">
                                          7 日入站总计：
                                          {formatBytes(tr.traffic_in.reduce((a, b) => a + b, 0))}
                                        </div>
                                      </div>
                                    </div>

                                    {tr.traffic_out.length > 0 && (
                                      <div className="grid grid-cols-7 gap-1.5 text-center tabular-nums">
                                        {tr.traffic_out.map((outVal, idx) => {
                                          const inVal = tr.traffic_in[idx] || 0;
                                          return (
                                            <div
                                              key={idx}
                                              className="rounded-lg bg-[var(--input-bg)] px-1.5 py-1 border border-[var(--card-border)]"
                                            >
                                              <div className="text-[10px] text-[var(--text-muted)]">
                                                {dayLabelFromOffset(idx, tr.traffic_out.length)}
                                              </div>
                                              <div className="text-[10px] text-sky-300 truncate">
                                                ↑{formatBytes(outVal)}
                                              </div>
                                              <div className="text-[10px] text-emerald-300 truncate">
                                                ↓{formatBytes(inVal)}
                                              </div>
                                            </div>
                                          );
                                        })}
                                      </div>
                                    )}
                                  </div>
                                ) : (
                                  <div className="text-[var(--text-muted)]">
                                    暂无该隧道的历史流量记录
                                  </div>
                                )}
                              </div>
                            )}
                          </div>
                        );
                      })
                    )}
                  </div>
                </>
              )}
            </>
          )}

          {/* TAB 2: SNAPSHOTS */}
          {activeTab === 'snapshots' && (
            <div className="space-y-4 text-xs">
              <div className="glass-panel p-4 flex flex-wrap items-center justify-between gap-3">
                <div className="space-y-1 max-w-lg">
                  <div className="font-semibold flex items-center gap-1.5">
                    <ShieldCheck size={15} className="text-emerald-400" />
                    <span>frpc_store.json 防重建自动快照</span>
                  </div>
                  <p className="text-[var(--text-secondary)] leading-relaxed">
                    由于容器内 <code className="px-1 py-0.5 rounded bg-black/20">frpc_store.json</code>{' '}
                    若未单独挂载可能在重建容器时丢失，XM-Hub 在每次增删改隧道前都会自动留存一份快照到持久化数据目录，支持随时一键补回。
                  </p>
                </div>
                <button
                  onClick={() => void handleCreateSnapshot()}
                  disabled={creatingSnap || !overview?.frpc_ok}
                  className="px-3.5 py-2 rounded-xl bg-sky-500 hover:bg-sky-400 text-slate-950 font-medium flex items-center gap-1.5 cursor-pointer disabled:opacity-50"
                >
                  <Archive size={14} />
                  <span>{creatingSnap ? '备份中...' : '立即备份快照'}</span>
                </button>
              </div>

              {restoreResult && (
                <div className="px-3.5 py-2.5 rounded-xl bg-emerald-500/15 border border-emerald-500/30 text-emerald-200">
                  恢复完成：成功恢复 <strong>{restoreResult.restored}</strong> 条 · 跳过已存在{' '}
                  <strong>{restoreResult.skipped}</strong> 条
                  {restoreResult.failed.length > 0 && (
                    <div className="text-rose-300 mt-1">
                      失败 {restoreResult.failed.length} 条：{restoreResult.failed.join('; ')}
                    </div>
                  )}
                </div>
              )}

              <div className="space-y-2">
                {snapshots.length === 0 ? (
                  <div className="text-center py-8 text-[var(--text-muted)]">
                    暂无快照记录，点击右上角「立即备份快照」或修改隧道后将自动生成。
                  </div>
                ) : (
                  snapshots.map((s) => (
                    <div
                      key={s.filename}
                      className="p-3 rounded-xl bg-[var(--surface-pill)] border border-[var(--card-border)] flex items-center justify-between gap-3"
                    >
                      <div className="min-w-0">
                        <div className="font-mono font-medium truncate">{s.filename}</div>
                        <div className="text-[11px] text-[var(--text-muted)] mt-0.5 tabular-nums">
                          {new Date(s.created_at).toLocaleString()} · {s.proxy_count} 条隧道 ·{' '}
                          {formatBytes(s.size_bytes)}
                        </div>
                      </div>
                      <button
                        disabled={Boolean(restoringFile)}
                        onClick={() => void handleRestoreSnapshot(s.filename)}
                        className="px-3 py-1.5 rounded-xl bg-[var(--input-bg)] hover:bg-sky-500/20 text-sky-300 border border-[var(--card-border)] flex items-center gap-1.5 cursor-pointer disabled:opacity-50 shrink-0"
                      >
                        <RotateCcw
                          size={13}
                          className={restoringFile === s.filename ? 'animate-spin' : ''}
                        />
                        <span>{restoringFile === s.filename ? '恢复中...' : '一键恢复到 frpc'}</span>
                      </button>
                    </div>
                  ))
                )}
              </div>
            </div>
          )}

          {/* TAB 3: SETTINGS */}
          {activeTab === 'settings' && (
            <form onSubmit={handleSaveConfig} className="space-y-4 text-xs">
              <label className="glass-panel p-4 flex items-center justify-between cursor-pointer">
                <div>
                  <div className="font-semibold">启用 XM-Hub FRP 管理面板</div>
                  <div className="text-[var(--text-muted)] mt-0.5">
                    凭据采用本机 AES-256-GCM 密钥加密保存，导出配置备份时自动脱敏
                  </div>
                </div>
                <input
                  type="checkbox"
                  checked={cfgEnabled}
                  onChange={(e) => setCfgEnabled(e.target.checked)}
                  className="w-4 h-4 accent-sky-500"
                />
              </label>

              {/* FRPC */}
              <div className="glass-panel p-4 space-y-3">
                <div className="flex items-center justify-between">
                  <div className="font-semibold">frpc 客户端管理端口（Store API · 默认 :7400）</div>
                  <label className="flex items-center gap-1.5 cursor-pointer">
                    <input
                      type="checkbox"
                      checked={frpcEnabled}
                      onChange={(e) => setFrpcEnabled(e.target.checked)}
                      className="accent-sky-500"
                    />
                    <span>启用</span>
                  </label>
                </div>

                <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                  <div>
                    <label className="block mb-1 text-[var(--text-secondary)]">执行节点</label>
                    <select
                      value={frpcHostID}
                      onChange={(e) => setFrpcHostID(e.target.value)}
                      className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                    >
                      <option value="local">本机直连 (Server)</option>
                      {hosts
                        .filter((h) => h.id !== 'local' && h.type === 'agent')
                        .map((h) => (
                          <option key={h.id} value={h.id}>
                            {h.name} · Agent 内网代理 ({h.status})
                          </option>
                        ))}
                    </select>
                  </div>
                  <div>
                    <label className="block mb-1 text-[var(--text-secondary)]">frpc API URL</label>
                    <input
                      value={frpcURL}
                      onChange={(e) => setFrpcURL(e.target.value)}
                      placeholder="http://127.0.0.1:7400"
                      className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                    />
                  </div>
                  <div>
                    <label className="block mb-1 text-[var(--text-secondary)]">用户名</label>
                    <input
                      value={frpcUser}
                      onChange={(e) => setFrpcUser(e.target.value)}
                      placeholder="Xiameng"
                      className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                    />
                  </div>
                  <div>
                    <div className="flex items-center justify-between mb-1">
                      <label className="text-[var(--text-secondary)]">密码</label>
                      {config?.frpc.has_password && (
                        <button
                          type="button"
                          onClick={() => setFrpcClearPass(!frpcClearPass)}
                          className={`text-[11px] cursor-pointer ${
                            frpcClearPass ? 'text-rose-400' : 'text-[var(--text-muted)]'
                          }`}
                        >
                          {frpcClearPass ? '已标记清空密码' : '清空已存密码'}
                        </button>
                      )}
                    </div>
                    <input
                      type="password"
                      value={frpcPass}
                      onChange={(e) => {
                        setFrpcPass(e.target.value);
                        if (e.target.value) setFrpcClearPass(false);
                      }}
                      placeholder={
                        config?.frpc.has_password
                          ? '已设置加密密码（留空则保持不变）'
                          : '输入 frpc webServer.password'
                      }
                      className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                    />
                  </div>
                </div>
              </div>

              {/* FRPS */}
              <div className="glass-panel p-4 space-y-3">
                <div className="flex items-center justify-between">
                  <div className="font-semibold">frps 服务端面板（Dashboard API · 默认 :7500）</div>
                  <label className="flex items-center gap-1.5 cursor-pointer">
                    <input
                      type="checkbox"
                      checked={frpsEnabled}
                      onChange={(e) => setFrpsEnabled(e.target.checked)}
                      className="accent-sky-500"
                    />
                    <span>启用</span>
                  </label>
                </div>

                <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                  <div>
                    <label className="block mb-1 text-[var(--text-secondary)]">
                      执行节点（推荐选阿里云 Agent 代理，无需公网暴露 7500）
                    </label>
                    <select
                      value={frpsHostID}
                      onChange={(e) => setFrpsHostID(e.target.value)}
                      className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                    >
                      <option value="local">本机直连 (Server)</option>
                      {hosts
                        .filter((h) => h.id !== 'local' && h.type === 'agent')
                        .map((h) => (
                          <option key={h.id} value={h.id}>
                            {h.name} · Agent 内网代理 ({h.status})
                          </option>
                        ))}
                    </select>
                  </div>
                  <div>
                    <label className="block mb-1 text-[var(--text-secondary)]">frps API URL</label>
                    <input
                      value={frpsURL}
                      onChange={(e) => setFrpsURL(e.target.value)}
                      placeholder="http://127.0.0.1:7500"
                      className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                    />
                  </div>
                  <div>
                    <label className="block mb-1 text-[var(--text-secondary)]">用户名</label>
                    <input
                      value={frpsUser}
                      onChange={(e) => setFrpsUser(e.target.value)}
                      placeholder="Xiameng"
                      className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                    />
                  </div>
                  <div>
                    <div className="flex items-center justify-between mb-1">
                      <label className="text-[var(--text-secondary)]">密码</label>
                      {config?.frps.has_password && (
                        <button
                          type="button"
                          onClick={() => setFrpsClearPass(!frpsClearPass)}
                          className={`text-[11px] cursor-pointer ${
                            frpsClearPass ? 'text-rose-400' : 'text-[var(--text-muted)]'
                          }`}
                        >
                          {frpsClearPass ? '已标记清空密码' : '清空已存密码'}
                        </button>
                      )}
                    </div>
                    <input
                      type="password"
                      value={frpsPass}
                      onChange={(e) => {
                        setFrpsPass(e.target.value);
                        if (e.target.value) setFrpsClearPass(false);
                      }}
                      placeholder={
                        config?.frps.has_password
                          ? '已设置加密密码（留空则保持不变）'
                          : '输入 frps webServer.password'
                      }
                      className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                    />
                  </div>
                </div>
              </div>

              {/* Global FRP Preferences */}
              <div className="glass-panel p-4 grid grid-cols-1 sm:grid-cols-3 gap-3">
                <div>
                  <label className="block mb-1 text-[var(--text-secondary)]">默认域名后缀</label>
                  <input
                    value={domainSuffix}
                    onChange={(e) => setDomainSuffix(e.target.value)}
                    placeholder="example.com"
                    className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                  />
                </div>
                <div>
                  <label className="block mb-1 text-[var(--text-secondary)]">公网出口 IP / 域名</label>
                  <input
                    value={publicHost}
                    onChange={(e) => setPublicHost(e.target.value)}
                    placeholder="203.0.113.10"
                    className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                  />
                </div>
                <div>
                  <label className="block mb-1 text-[var(--text-secondary)]">额外防删隧道（逗号分隔）</label>
                  <input
                    value={protectedInput}
                    onChange={(e) => setProtectedInput(e.target.value)}
                    placeholder="例如 qwq, gitea"
                    className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                  />
                </div>
              </div>

              {testResult && (
                <div className="glass-panel p-3.5 space-y-1.5">
                  <div className={testResult.frpc_ok ? 'text-emerald-300' : 'text-rose-300'}>
                    • frpc：{testResult.frpc_message}
                  </div>
                  <div className={testResult.frps_ok ? 'text-emerald-300' : 'text-rose-300'}>
                    • frps：{testResult.frps_message}
                  </div>
                </div>
              )}

              <div className="flex items-center justify-end gap-2">
                <button
                  type="button"
                  disabled={testingCfg}
                  onClick={() => void handleTestConfig()}
                  className="px-4 py-2 rounded-xl bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] border border-[var(--card-border)] cursor-pointer disabled:opacity-50"
                >
                  {testingCfg ? '测试中...' : '测试连接'}
                </button>
                <button
                  type="submit"
                  disabled={savingCfg}
                  className="px-5 py-2 rounded-xl bg-sky-500 hover:bg-sky-400 text-slate-950 font-medium cursor-pointer disabled:opacity-50"
                >
                  {savingCfg ? '保存中...' : '保存配置'}
                </button>
              </div>
            </form>
          )}
        </div>
      </div>
    </div>
  );
}
