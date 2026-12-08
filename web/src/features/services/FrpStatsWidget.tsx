import { useEffect, useState } from 'react';
import { ArrowDown, ArrowUp, Network, Radio } from 'lucide-react';
import { api } from '../../api/client';
import { formatBytes } from '../../lib/network';
import { useAppStore } from '../../stores/useAppStore';
import type { FrpOverview, Service } from '../../types/api';

export function FrpStatsWidget({ service }: { service: Service }) {
  const editMode = useAppStore((s) => s.editMode);
  const [overview, setOverview] = useState<FrpOverview | null>(null);

  useEffect(() => {
    let active = true;
    const load = () => {
      api
        .frpOverview()
        .then((res) => {
          if (active) setOverview(res);
        })
        .catch(() => {});
    };
    load();
    const timer = window.setInterval(load, 15000);
    return () => {
      active = false;
      window.clearInterval(timer);
    };
  }, []);

  const tunnels = overview?.tunnels || [];
  const onlineCount = tunnels.filter((t) => t.status === 'running' || t.status === 'online').length;
  const totalConns = tunnels.reduce((sum, t) => sum + (t.cur_conns || 0), 0);
  const totalIn = tunnels.reduce((sum, t) => sum + (t.today_traffic_in || 0), 0);
  const totalOut = tunnels.reduce((sum, t) => sum + (t.today_traffic_out || 0), 0);

  return (
    <div
      onClick={() => {
        if (!editMode) {
          window.dispatchEvent(new CustomEvent('xm:open-frp'));
        }
      }}
      className="h-full w-full p-3.5 flex flex-col justify-between cursor-pointer select-none"
    >
      <div className="flex items-center justify-between gap-2">
        <div className="flex items-center gap-2 min-w-0">
          <div className="w-8 h-8 rounded-xl bg-[var(--surface-pill)] border border-[var(--card-border)] flex items-center justify-center shrink-0">
            <Network size={15} style={{ color: 'var(--accent)' }} />
          </div>
          <div className="min-w-0">
            <div className="text-xs font-semibold truncate">{service.name || 'FRP 内网穿透'}</div>
            <div className="text-[10px] text-[var(--text-secondary)] truncate">
              {overview?.configured ? `客户端 ${overview.clients?.length || 0} 个` : '未配置 FRP'}
            </div>
          </div>
        </div>
        <div className="flex items-center gap-1 text-[10px] px-2 py-0.5 rounded-full bg-[var(--surface-pill)]">
          <Radio
            size={10}
            className={overview?.frps_ok || overview?.frpc_ok ? 'text-emerald-400' : 'text-amber-400'}
          />
          <span className="tabular-nums">
            {onlineCount}/{tunnels.length}
          </span>
        </div>
      </div>

      <div className="grid grid-cols-3 gap-2 pt-2 text-[11px]">
        <div className="rounded-lg bg-[var(--surface-pill)]/50 px-2 py-1.5">
          <div className="text-[10px] text-[var(--text-secondary)]">活跃连接</div>
          <div className="font-semibold tabular-nums">{totalConns}</div>
        </div>
        <div className="rounded-lg bg-[var(--surface-pill)]/50 px-2 py-1.5">
          <div className="text-[10px] text-[var(--text-secondary)] flex items-center gap-0.5">
            <ArrowDown size={9} className="text-emerald-400" />
            <span>今日入站</span>
          </div>
          <div className="font-semibold tabular-nums truncate">{formatBytes(totalIn)}</div>
        </div>
        <div className="rounded-lg bg-[var(--surface-pill)]/50 px-2 py-1.5">
          <div className="text-[10px] text-[var(--text-secondary)] flex items-center gap-0.5">
            <ArrowUp size={9} className="text-sky-400" />
            <span>今日出站</span>
          </div>
          <div className="font-semibold tabular-nums truncate">{formatBytes(totalOut)}</div>
        </div>
      </div>
    </div>
  );
}
