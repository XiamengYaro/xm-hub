import { useState } from 'react';
import { useSortable } from '@dnd-kit/sortable';
import { CSS } from '@dnd-kit/utilities';
import {
  Check,
  Copy,
  ExternalLink,
  GripVertical,
  Pencil,
  RotateCw,
  ShieldAlert,
  Trash2,
} from 'lucide-react';
import { api } from '../../api/client';
import { ServiceIcon } from '../../components/ServiceIcon';
import { resolveServiceUrl } from '../../lib/network';
import { useAppStore } from '../../stores/useAppStore';
import { useDashboardStore } from '../../stores/useDashboardStore';
import { useHostsStore } from '../../stores/useHostsStore';
import type { Service, ServiceUptimeResponse } from '../../types/api';
import { ClockWeatherWidget } from './ClockWeatherWidget';
import { FrpStatsWidget } from './FrpStatsWidget';
import { HostStatsWidget } from './HostStatsWidget';
import { NotesWidget } from './NotesWidget';

interface ServiceCardProps {
  service: Service;
  onEdit: (service: Service) => void;
  isOverlay?: boolean;
  readOnly?: boolean;
}

export function ServiceCard({ service, onEdit, isOverlay = false, readOnly = false }: ServiceCardProps) {
  const editMode = useAppStore((s) => s.editMode);
  const networkMode = useAppStore((s) => s.networkMode);
  const appearance = useAppStore((s) => s.appearance);
  const probe = useDashboardStore((s) => s.probes[service.id]);
  const deleteService = useDashboardStore((s) => s.deleteService);

  const hosts = useHostsStore((s) => s.hosts);
  const containersByHost = useHostsStore((s) => s.containersByHost);
  const containerAction = useHostsStore((s) => s.containerAction);

  const [copied, setCopied] = useState(false);
  const [restarting, setRestarting] = useState(false);
  const [uptime, setUptime] = useState<ServiceUptimeResponse | null>(null);
  const [uptimeLoaded, setUptimeLoaded] = useState(false);

  const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({
    id: service.id,
    data: { type: 'service', service },
    disabled: !editMode || isOverlay,
  });

  const style: React.CSSProperties = {
    transform: CSS.Transform.toString(transform),
    transition,
  };

  const spanClass =
    service.card_size === '1x1'
      ? 'bento-span-1x1'
      : service.card_size === '2x2'
        ? 'bento-span-2x2'
        : 'bento-span-2x1';

  const resolved = resolveServiceUrl(
    service,
    networkMode,
    appearance.custom_domain_suffixes
  );

  // Bound Docker container status (if container snapshot is available)
  const boundHost = service.host_id ? hosts.find((h) => h.id === service.host_id) : undefined;
  const boundContainer =
    service.host_id && service.container_name
      ? containersByHost[service.host_id]?.containers.find(
          (c) => c.name === service.container_name || c.short_id === service.container_name
        )
      : undefined;

  const canQuickRestart =
    Boolean(boundContainer) &&
    !boundContainer?.protected &&
    !boundHost?.docker_readonly &&
    boundHost?.status === 'online';

  const handleCardClick = () => {
    if (editMode || service.widget_type !== 'service') return;
    if (resolved.url) {
      window.open(resolved.url, '_blank', 'noopener,noreferrer');
    }
  };

  const handleCopy = (e: React.MouseEvent) => {
    e.stopPropagation();
    if (!resolved.url) return;
    void navigator.clipboard.writeText(resolved.url);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  };

  const handleRestartContainer = async (e: React.MouseEvent) => {
    e.stopPropagation();
    if (!service.host_id || !boundContainer || restarting) return;
    if (!window.confirm(`确定重启容器 ${boundContainer.name}？`)) return;
    setRestarting(true);
    try {
      await containerAction(service.host_id, boundContainer.id, 'restart');
    } catch (err) {
      window.alert((err as Error).message);
    } finally {
      setRestarting(false);
    }
  };

  const handleDelete = (e: React.MouseEvent) => {
    e.stopPropagation();
    if (window.confirm(`确定删除卡片「${service.name}」？`)) {
      void deleteService(service.id);
    }
  };

  const probeDotColor = !probe
    ? 'bg-slate-400/50'
    : probe.up
      ? 'bg-emerald-400 shadow-[0_0_8px_#34d399]'
      : 'bg-rose-400 shadow-[0_0_8px_#fb7185]';

  const handleMouseEnter = () => {
    if (readOnly || uptimeLoaded || service.widget_type !== 'service' || service.probe_type === 'none') {
      return;
    }
    setUptimeLoaded(true);
    api
      .serviceUptime(service.id)
      .then((res) => setUptime(res))
      .catch(() => {});
  };

  return (
    <div
      ref={setNodeRef}
      style={style}
      onClick={handleCardClick}
      onMouseEnter={handleMouseEnter}
      title={resolved.url ? `${service.name} · ${resolved.url}` : service.name}
      className={`group relative glass-panel ${
        editMode ? '' : 'glass-panel-interactive cursor-pointer'
      } ${spanClass} ${isDragging ? 'opacity-35' : ''} overflow-hidden`}
    >
      {/* Edit Mode Drag & Actions Overlay */}
      {editMode && (
        <div className="absolute top-2 right-2 z-20 flex items-center gap-1">
          <button
            {...attributes}
            {...listeners}
            onClick={(e) => e.stopPropagation()}
            className="p-1.5 rounded-lg bg-[var(--surface-elevated)] border border-[var(--card-border)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] cursor-grab active:cursor-grabbing"
            title="拖拽排序或跨分组移动"
          >
            <GripVertical size={13} />
          </button>
          <button
            onClick={(e) => {
              e.stopPropagation();
              onEdit(service);
            }}
            className="p-1.5 rounded-lg bg-[var(--surface-elevated)] border border-[var(--card-border)] text-sky-400 hover:bg-sky-500/20 cursor-pointer"
            title="编辑"
          >
            <Pencil size={13} />
          </button>
          <button
            onClick={handleDelete}
            className="p-1.5 rounded-lg bg-[var(--surface-elevated)] border border-[var(--card-border)] text-rose-400 hover:bg-rose-500/20 cursor-pointer"
            title="删除"
          >
            <Trash2 size={13} />
          </button>
        </div>
      )}

      {service.widget_type === 'host_stats' ? (
        <HostStatsWidget service={service} />
      ) : service.widget_type === 'clock_weather' ? (
        <ClockWeatherWidget service={service} />
      ) : service.widget_type === 'frp_stats' ? (
        <FrpStatsWidget service={service} />
      ) : service.widget_type === 'notes' ? (
        <NotesWidget service={service} readOnly={readOnly} />
      ) : service.card_size === '1x1' ? (
        <div className="h-full p-3.5 flex flex-col items-center justify-center text-center gap-2 relative">
          {service.probe_type !== 'none' && (
            <span
              className={`absolute top-3 left-3 w-2 h-2 rounded-full ${probeDotColor}`}
              title={probe ? (probe.up ? `在线 ${probe.latency_ms}ms` : '离线') : '探测中'}
            />
          )}
          <ServiceIcon
            iconType={service.icon_type}
            iconValue={service.icon_value}
            iconStyle={service.icon_style}
            name={service.name}
            size="md"
          />
          <div className="w-full px-1 text-xs font-medium truncate">{service.name}</div>
        </div>
      ) : (
        <div className="h-full p-4 flex flex-col justify-between">
          <div className="flex items-start gap-3 min-w-0">
            <ServiceIcon
              iconType={service.icon_type}
              iconValue={service.icon_value}
              iconStyle={service.icon_style}
              name={service.name}
              size="md"
            />
            <div className="min-w-0 flex-1">
              <div className="flex items-center gap-1.5">
                <h3 className="font-semibold text-sm truncate">{service.name}</h3>
                {service.probe_type !== 'none' && (
                  <span className={`w-2 h-2 rounded-full shrink-0 ${probeDotColor}`} />
                )}
              </div>
              <p className="text-xs text-[var(--text-secondary)] truncate mt-0.5">
                {service.description || resolved.url || '未配置访问地址'}
              </p>
            </div>
          </div>

          {/* Bottom status & hover action strip */}
          <div className="flex items-center justify-between gap-2 text-[11px] text-[var(--text-muted)]">
            <div className="flex items-center gap-1.5 min-w-0">
              {resolved.resolvedKind !== 'none' && (
                <span className="px-1.5 py-0.5 rounded-md bg-[var(--surface-pill)] text-[var(--text-secondary)]">
                  {resolved.resolvedKind === 'internal' ? '内网' : '外网'}
                </span>
              )}
              {service.probe_type !== 'none' && probe && (
                <span className="tabular-nums">
                  {probe.up ? `${probe.latency_ms}ms` : '离线'}
                </span>
              )}
              {probe?.cert_days_left != null && probe.cert_days_left <= 14 && (
                <span
                  className={`inline-flex items-center gap-0.5 px-1.5 py-0.5 rounded-md text-[10px] ${
                    probe.cert_days_left <= 3
                      ? 'bg-rose-500/20 text-rose-300'
                      : 'bg-amber-500/20 text-amber-300'
                  }`}
                  title={`HTTPS 证书将在 ${probe.cert_days_left} 天后过期`}
                >
                  <ShieldAlert size={10} />
                  <span>{probe.cert_days_left}d</span>
                </span>
              )}
              {uptime && uptime.sample_count > 0 && (
                <span
                  className="hidden group-hover:inline-flex items-center gap-0.5"
                  title={`24h 可用率 ${uptime.uptime_pct.toFixed(1)}%`}
                >
                  <span className="inline-flex items-center gap-[1.5px]">
                    {uptime.buckets.slice(-16).map((b, idx) => (
                      <span
                        key={idx}
                        className={`w-[2.5px] h-2.5 rounded-full ${
                          b.status === 'up'
                            ? 'bg-emerald-400/80'
                            : b.status === 'partial'
                              ? 'bg-amber-400/80'
                              : b.status === 'down'
                                ? 'bg-rose-400/80'
                                : 'bg-slate-500/30'
                        }`}
                      />
                    ))}
                  </span>
                  <span className="text-[10px] tabular-nums ml-0.5">
                    {uptime.uptime_pct.toFixed(0)}%
                  </span>
                </span>
              )}
              {boundContainer && (
                <span
                  className={`px-1.5 py-0.5 rounded-md truncate max-w-[100px] ${
                    boundContainer.state === 'running'
                      ? 'bg-emerald-500/15 text-emerald-300'
                      : 'bg-rose-500/15 text-rose-300'
                  }`}
                >
                  {boundContainer.state}
                </span>
              )}
            </div>

            {!editMode && (
              <div className="opacity-0 group-hover:opacity-100 transition-opacity flex items-center gap-1">
                {canQuickRestart && (
                  <button
                    onClick={handleRestartContainer}
                    className="p-1 rounded-md hover:bg-[var(--surface-pill)] text-[var(--text-secondary)] hover:text-sky-400 cursor-pointer"
                    title={`重启容器 ${boundContainer?.name}`}
                  >
                    <RotateCw size={12} className={restarting ? 'animate-spin' : ''} />
                  </button>
                )}
                {resolved.url && (
                  <>
                    <button
                      onClick={handleCopy}
                      className="p-1 rounded-md hover:bg-[var(--surface-pill)] text-[var(--text-secondary)] hover:text-sky-400 cursor-pointer"
                      title="复制访问地址"
                    >
                      {copied ? <Check size={12} className="text-emerald-400" /> : <Copy size={12} />}
                    </button>
                    <ExternalLink size={12} className="text-[var(--text-secondary)] ml-0.5" />
                  </>
                )}
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
