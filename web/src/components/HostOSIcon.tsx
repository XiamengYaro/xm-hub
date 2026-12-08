import { Apple, Laptop, Monitor, Router, Server } from 'lucide-react';
import type { Host } from '../types/api';

export function HostOSIcon({ host, size = 16 }: { host?: Host; size?: number }) {
  if (!host) return <Server size={size} />;
  if (host.type === 'probe_only') {
    return <Router size={size} className="text-amber-400" />;
  }
  const os = (host.meta?.os || '').toLowerCase();
  if (os === 'darwin') {
    return <Apple size={size} className="text-slate-800 dark:text-slate-100" />;
  }
  if (os === 'windows') {
    return <Monitor size={size} className="text-sky-500 dark:text-sky-400" />;
  }
  if (host.meta?.platform?.toLowerCase().includes('openwrt')) {
    return <Router size={size} className="text-emerald-400" />;
  }
  if (host.type === 'local') {
    return <Server size={size} className="text-sky-400" />;
  }
  return <Laptop size={size} className="text-indigo-400" />;
}
