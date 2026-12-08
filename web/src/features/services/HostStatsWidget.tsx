import { useEffect, useState } from 'react';
import { ArrowDown, ArrowUp, Cpu, HardDrive, MemoryStick, Thermometer } from 'lucide-react';
import { HostOSIcon } from '../../components/HostOSIcon';
import { Sparkline } from '../../components/Sparkline';
import { formatBps, formatBytes, formatUptime } from '../../lib/network';
import { useAppStore } from '../../stores/useAppStore';
import { useHostsStore } from '../../stores/useHostsStore';
import type { Service } from '../../types/api';

interface HostStatsWidgetProps {
  service: Service;
}

export function HostStatsWidget({ service }: HostStatsWidgetProps) {
  const hosts = useHostsStore((s) => s.hosts);
  const metricsHistory = useHostsStore((s) => s.metricsHistory);
  const fetchMetricsHistory = useHostsStore((s) => s.fetchMetricsHistory);
  const setHostsDrawerOpen = useAppStore((s) => s.setHostsDrawerOpen);
  const editMode = useAppStore((s) => s.editMode);
  const skin = useAppStore((s) => s.appearance.skin);
  const isCompact = skin === 'swiss-compact';

  const cfgHostId =
    (typeof service.widget_config?.host_id === 'string' && service.widget_config.host_id) ||
    service.host_id ||
    'local';

  const host = hosts.find((h) => h.id === cfgHostId) || hosts[0];
  const [liveTail, setLiveTail] = useState<number[]>([]);

  useEffect(() => {
    if (host?.id) {
      void fetchMetricsHistory(host.id, '1h').catch(() => {});
    }
  }, [host?.id, fetchMetricsHistory]);

  useEffect(() => {
    if (host?.metrics) {
      setLiveTail((prev) => [...prev.slice(-29), host.metrics!.cpu_pct]);
    }
  }, [host?.metrics?.ts, host?.metrics?.cpu_pct]);

  const samples = host ? metricsHistory[host.id] || [] : [];
  const cpuSeries = samples.length >= 2 ? samples.map((s) => s.cpu_pct) : liveTail;
  const memSeries = samples.length >= 2 ? samples.map((s) => s.mem_pct) : undefined;
  const m = host?.metrics;

  return (
    <div
      onClick={() => {
        if (!editMode) setHostsDrawerOpen(true);
      }}
      className={`h-full w-full ${isCompact ? 'p-3' : 'p-4'} flex flex-col justify-between cursor-pointer select-none`}
    >
      {/* Header */}
      <div className="flex items-start justify-between gap-2">
        <div className="flex items-center gap-2.5 min-w-0">
          <div
            className={`${isCompact ? 'w-8 h-8' : 'w-9 h-9'} rounded-xl bg-[var(--surface-pill)] border border-[var(--card-border)] flex items-center justify-center shrink-0`}
          >
            <HostOSIcon host={host} size={isCompact ? 16 : 18} />
          </div>
          <div className="min-w-0">
            <div className="flex items-center gap-1.5">
              <span className={`font-semibold ${isCompact ? 'text-xs' : 'text-sm'} truncate`}>
                {host?.name || service.name}
              </span>
              <span
                className={`w-2 h-2 rounded-full shrink-0 ${
                  host?.status === 'online' ? 'bg-emerald-400 shadow-[0_0_8px_#34d399]' : 'bg-rose-400'
                }`}
              />
            </div>
            <div className="text-[11px] text-[var(--text-secondary)] truncate tabular-nums">
              {host?.lan_ip || host?.meta?.hostname || '等待节点连接'}
              {m ? ` · 在线 ${formatUptime(m.uptime_sec)}` : ''}
            </div>
          </div>
        </div>

        {m?.temp_c !== undefined && m?.temp_c !== null && (
          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg text-[11px] bg-amber-500/15 text-amber-300 tabular-nums">
            <Thermometer size={11} />
            {m.temp_c.toFixed(0)}°C
          </span>
        )}
      </div>

      {/* Bars */}
      {m ? (
        <div className={isCompact ? 'space-y-1.5 my-0.5' : 'space-y-2 my-1'}>
          <MetricRow icon={<Cpu size={12} className="text-sky-400" />} label="CPU" value={m.cpu_pct} />
          <MetricRow
            icon={<MemoryStick size={12} className="text-purple-400" />}
            label={`内存 ${formatBytes(m.mem_used)}/${formatBytes(m.mem_total)}`}
            value={m.mem_pct}
          />
          <MetricRow icon={<HardDrive size={12} className="text-emerald-400" />} label="磁盘" value={m.disk_pct} />
        </div>
      ) : (
        <div className="py-6 text-center text-xs text-[var(--text-muted)]">暂无实时硬件指标</div>
      )}

      {/* Sparkline + Network */}
      <div>
        <Sparkline
          values={cpuSeries}
          secondaryValues={memSeries}
          height={isCompact ? 22 : 34}
          primaryColor="var(--accent)"
        />
        {m && (
          <div className="mt-1 flex items-center justify-between text-[11px] text-[var(--text-secondary)] tabular-nums">
            <span className="inline-flex items-center gap-1">
              <ArrowDown size={11} className="text-emerald-400" />
              {formatBps(m.net_rx_bps)}
            </span>
            <span className="inline-flex items-center gap-1">
              <ArrowUp size={11} style={{ color: 'var(--accent)' }} />
              {formatBps(m.net_tx_bps)}
            </span>
          </div>
        )}
      </div>
    </div>
  );
}

function MetricRow({ icon, label, value }: { icon: React.ReactNode; label: string; value: number }) {
  return (
    <div>
      <div className="flex items-center justify-between text-[11px] mb-0.5">
        <span className="flex items-center gap-1.5 text-[var(--text-secondary)] truncate">
          {icon}
          <span className="truncate">{label}</span>
        </span>
        <span className="font-medium tabular-nums">{value.toFixed(1)}%</span>
      </div>
      <div className="h-1.5 rounded-full bg-[var(--surface-pill)] overflow-hidden">
        <div
          className="h-full rounded-full transition-all duration-500"
          style={{
            width: `${Math.min(100, Math.max(0, value))}%`,
            background: 'var(--accent)',
          }}
        />
      </div>
    </div>
  );
}
