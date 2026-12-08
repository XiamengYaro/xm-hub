import { clsx, type ClassValue } from 'clsx';
import { twMerge } from 'tailwind-merge';
import type { NetworkMode, Service } from '../types/api';

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

export function detectIsInternalHost(
  hostname: string = window.location.hostname,
  customSuffixes: string[] = ['.local', '.lan', '.home.arpa']
): boolean {
  const h = hostname.trim().toLowerCase();
  if (!h) return false;
  if (h === 'localhost' || h === '::1' || h === '[::1]' || h.startsWith('127.')) {
    return true;
  }

  for (const suffix of customSuffixes) {
    const clean = suffix.trim().toLowerCase();
    if (clean && h.endsWith(clean)) {
      return true;
    }
  }

  // IPv4 RFC1918 & Tailscale CGNAT (100.64.0.0/10)
  const ipv4Match = /^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})$/.exec(h);
  if (ipv4Match) {
    const a = Number(ipv4Match[1]);
    const b = Number(ipv4Match[2]);
    if (a === 10) return true;
    if (a === 172 && b >= 16 && b <= 31) return true;
    if (a === 192 && b === 168) return true;
    if (a === 100 && b >= 64 && b <= 127) return true;
  }

  return false;
}

export function resolveServiceUrl(
  service: Pick<Service, 'internal_url' | 'external_url'>,
  mode: NetworkMode,
  customSuffixes: string[] = ['.local', '.lan', '.home.arpa']
): { url: string; resolvedKind: 'internal' | 'external' | 'none' } {
  const internal = (service.internal_url || '').trim();
  const external = (service.external_url || '').trim();
  if (!internal && !external) {
    return { url: '', resolvedKind: 'none' };
  }

  const preferInternal =
    mode === 'internal' || (mode === 'auto' && detectIsInternalHost(window.location.hostname, customSuffixes));

  if (preferInternal) {
    if (internal) return { url: internal, resolvedKind: 'internal' };
    return { url: external, resolvedKind: 'external' };
  }
  if (external) return { url: external, resolvedKind: 'external' };
  return { url: internal, resolvedKind: 'internal' };
}

export function formatBytes(bytes: number): string {
  if (!bytes || bytes <= 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB', 'PB'];
  const idx = Math.min(units.length - 1, Math.floor(Math.log(bytes) / Math.log(1024)));
  const val = bytes / Math.pow(1024, idx);
  return `${val >= 100 ? val.toFixed(0) : val.toFixed(1)} ${units[idx]}`;
}

export function formatBps(bps: number): string {
  if (!bps || bps <= 0) return '0 B/s';
  return `${formatBytes(bps)}/s`;
}

export function formatUptime(sec: number): string {
  if (!sec || sec < 60) return '<1m';
  const days = Math.floor(sec / 86400);
  const hours = Math.floor((sec % 86400) / 3600);
  const mins = Math.floor((sec % 3600) / 60);
  if (days > 0) return `${days}d ${hours}h`;
  if (hours > 0) return `${hours}h ${mins}m`;
  return `${mins}m`;
}
