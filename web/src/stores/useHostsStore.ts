import { create } from 'zustand';
import { api } from '../api/client';
import type { HostStatusPayload } from '../api/ws';
import type { ContainerStat, CreateHostResponse, DockerSnapshot, Host, HostMetricSample, HostMetrics } from '../types/api';

interface HostsState {
  hosts: Host[];
  containersByHost: Record<string, DockerSnapshot>;
  statsByHost: Record<string, ContainerStat[]>;
  metricsHistory: Record<string, HostMetricSample[]>;

  setHosts: (hosts: Host[]) => void;
  fetchHosts: () => Promise<void>;
  createHost: (name: string, type: 'agent' | 'probe_only', lanIp: string) => Promise<CreateHostResponse>;
  updateHost: (id: string, name: string, lanIp: string) => Promise<void>;
  deleteHost: (id: string) => Promise<void>;
  rotateHostToken: (id: string) => Promise<{ token: string; install_commands: Record<string, string> }>;
  fetchContainers: (hostId: string) => Promise<DockerSnapshot>;
  fetchContainerStats: (hostId: string) => Promise<ContainerStat[]>;
  fetchContainerLogs: (hostId: string, cid: string, tail?: number) => Promise<string>;
  containerAction: (hostId: string, cid: string, action: 'start' | 'stop' | 'restart') => Promise<void>;
  fetchMetricsHistory: (hostId: string, range?: '1h' | '24h') => Promise<void>;

  applyHostStatus: (ev: HostStatusPayload) => void;
  applyHostMetrics: (m: HostMetrics) => void;
  applyHostContainers: (snap: DockerSnapshot) => void;
}

export const useHostsStore = create<HostsState>((set, get) => ({
  hosts: [],
  containersByHost: {},
  statsByHost: {},
  metricsHistory: {},

  setHosts: (hosts) => set({ hosts }),

  fetchHosts: async () => {
    const hosts = await api.listHosts();
    set({ hosts });
  },

  createHost: async (name, type, lanIp) => {
    const res = await api.createHost({ name, type, lan_ip: lanIp });
    set((s) => ({ hosts: [...s.hosts, res.host] }));
    return res;
  },

  updateHost: async (id, name, lanIp) => {
    const updated = await api.updateHost(id, { name, lan_ip: lanIp });
    set((s) => ({
      hosts: s.hosts.map((h) => (h.id === id ? { ...h, name: updated.name, lan_ip: updated.lan_ip } : h)),
    }));
  },

  deleteHost: async (id) => {
    await api.deleteHost(id);
    set((s) => ({ hosts: s.hosts.filter((h) => h.id !== id) }));
  },

  rotateHostToken: async (id) => {
    return api.rotateHostToken(id);
  },

  fetchContainers: async (hostId) => {
    const snap = await api.listContainers(hostId);
    set((s) => ({
      containersByHost: { ...s.containersByHost, [hostId]: snap },
      hosts: s.hosts.map((h) =>
        h.id === hostId
          ? {
              ...h,
              docker_enabled: snap.docker_enabled,
              docker_readonly: snap.docker_readonly,
              containers_count: snap.containers.length,
            }
          : h
      ),
    }));
    return snap;
  },

  fetchContainerStats: async (hostId) => {
    const res = await api.containerStats(hostId);
    const stats = res.stats || [];
    set((s) => ({
      statsByHost: { ...s.statsByHost, [hostId]: stats },
    }));
    return stats;
  },

  fetchContainerLogs: async (hostId, cid, tail = 200) => {
    const res = await api.containerLogs(hostId, cid, tail);
    return res.logs || '';
  },

  containerAction: async (hostId, cid, action) => {
    await api.containerAction(hostId, cid, action);
    await get().fetchContainers(hostId);
  },

  fetchMetricsHistory: async (hostId, range = '1h') => {
    const samples = await api.hostMetrics(hostId, range);
    set((s) => ({
      metricsHistory: { ...s.metricsHistory, [hostId]: samples },
    }));
  },

  applyHostStatus: (ev) =>
    set((s) => ({
      hosts: s.hosts.map((h) =>
        h.id === ev.host_id
          ? {
              ...h,
              status: ev.status,
              docker_enabled: ev.docker_enabled,
              docker_readonly: ev.docker_readonly,
              meta: ev.meta ?? h.meta,
            }
          : h
      ),
    })),

  applyHostMetrics: (m) => {
    const hostId = m.host_id;
    if (!hostId) return;
    set((s) => ({
      hosts: s.hosts.map((h) => (h.id === hostId ? { ...h, status: 'online', metrics: m } : h)),
    }));
  },

  applyHostContainers: (snap) => {
    const hostId = snap.host_id;
    if (!hostId) return;
    set((s) => {
      const existing = s.containersByHost[hostId]?.containers || [];
      const adoptedMap = new Map(existing.map((c) => [c.name, c.adopted_service_id]));
      const mergedContainers = snap.containers.map((c) => ({
        ...c,
        adopted_service_id: c.adopted_service_id || adoptedMap.get(c.name),
      }));
      return {
        containersByHost: {
          ...s.containersByHost,
          [hostId]: { ...snap, containers: mergedContainers },
        },
        hosts: s.hosts.map((h) =>
          h.id === hostId
            ? {
                ...h,
                docker_enabled: snap.docker_enabled,
                docker_readonly: snap.docker_readonly,
                containers_count: mergedContainers.length,
              }
            : h
        ),
      };
    });
  },
}));
