import { create } from 'zustand';
import { api } from '../api/client';
import type { Group, ProbeResult, Service, Workspace } from '../types/api';
import { useAppStore } from './useAppStore';
import { useHostsStore } from './useHostsStore';

interface DashboardState {
  workspaces: Workspace[];
  groups: Group[];
  services: Service[];
  probes: Record<string, ProbeResult>;
  loading: boolean;

  fetchDashboard: () => Promise<void>;
  applyProbe: (p: ProbeResult) => void;

  createWorkspace: (name: string) => Promise<Workspace>;
  updateWorkspace: (id: string, name: string, icon: string, sortOrder: number) => Promise<void>;
  deleteWorkspace: (id: string) => Promise<void>;

  createGroup: (workspaceId: string, name: string) => Promise<Group>;
  updateGroup: (id: string, name: string, collapsed: boolean, sortOrder: number) => Promise<void>;
  deleteGroup: (id: string) => Promise<void>;

  createService: (payload: Partial<Service>) => Promise<Service>;
  updateService: (id: string, payload: Partial<Service>) => Promise<Service>;
  deleteService: (id: string) => Promise<void>;
  reorderServices: (
    nextServices: Service[],
    items: { id: string; group_id: string; sort_order: number }[]
  ) => Promise<void>;
}

export const useDashboardStore = create<DashboardState>((set, get) => ({
  workspaces: [],
  groups: [],
  services: [],
  probes: {},
  loading: false,

  fetchDashboard: async () => {
    set({ loading: true });
    try {
      const data = await api.dashboard();
      set({
        workspaces: data.workspaces,
        groups: data.groups,
        services: data.services,
        probes: data.probes || {},
        loading: false,
      });
      useHostsStore.getState().setHosts(data.hosts);
      if (data.appearance) {
        useAppStore.getState().setAppearance(data.appearance);
      }
      const curWs = useAppStore.getState().activeWorkspaceId;
      if ((!curWs || !data.workspaces.some((w) => w.id === curWs)) && data.workspaces.length > 0) {
        useAppStore.getState().setActiveWorkspaceId(data.workspaces[0].id);
      }
    } catch (err) {
      set({ loading: false });
      throw err;
    }
  },

  applyProbe: (p) =>
    set((state) => ({
      probes: { ...state.probes, [p.service_id]: p },
    })),

  createWorkspace: async (name) => {
    const order = get().workspaces.length;
    const ws = await api.createWorkspace({ name, icon: 'LayoutGrid', sort_order: order });
    set((s) => ({ workspaces: [...s.workspaces, ws] }));
    useAppStore.getState().setActiveWorkspaceId(ws.id);
    return ws;
  },

  updateWorkspace: async (id, name, icon, sortOrder) => {
    const ws = await api.updateWorkspace(id, { name, icon, sort_order: sortOrder });
    set((s) => ({ workspaces: s.workspaces.map((item) => (item.id === id ? ws : item)) }));
  },

  deleteWorkspace: async (id) => {
    await api.deleteWorkspace(id);
    set((s) => {
      const remaining = s.workspaces.filter((w) => w.id !== id);
      const removedGroupIds = new Set(s.groups.filter((g) => g.workspace_id === id).map((g) => g.id));
      if (useAppStore.getState().activeWorkspaceId === id && remaining.length > 0) {
        useAppStore.getState().setActiveWorkspaceId(remaining[0].id);
      }
      return {
        workspaces: remaining,
        groups: s.groups.filter((g) => g.workspace_id !== id),
        services: s.services.filter((svc) => !removedGroupIds.has(svc.group_id)),
      };
    });
  },

  createGroup: async (workspaceId, name) => {
    const order = get().groups.filter((g) => g.workspace_id === workspaceId).length;
    const g = await api.createGroup({ workspace_id: workspaceId, name, sort_order: order });
    set((s) => ({ groups: [...s.groups, g] }));
    return g;
  },

  updateGroup: async (id, name, collapsed, sortOrder) => {
    const g = await api.updateGroup(id, { name, collapsed, sort_order: sortOrder });
    set((s) => ({ groups: s.groups.map((item) => (item.id === id ? g : item)) }));
  },

  deleteGroup: async (id) => {
    await api.deleteGroup(id);
    set((s) => ({
      groups: s.groups.filter((g) => g.id !== id),
      services: s.services.filter((svc) => svc.group_id !== id),
    }));
  },

  createService: async (payload) => {
    const created = await api.createService(payload);
    set((s) => ({ services: [...s.services, created] }));
    return created;
  },

  updateService: async (id, payload) => {
    const updated = await api.updateService(id, payload);
    set((s) => ({ services: s.services.map((item) => (item.id === id ? updated : item)) }));
    return updated;
  },

  deleteService: async (id) => {
    await api.deleteService(id);
    set((s) => ({ services: s.services.filter((item) => item.id !== id) }));
  },

  reorderServices: async (nextServices, items) => {
    const prev = get().services;
    set({ services: nextServices });
    try {
      await api.reorderServices(items);
    } catch (err) {
      set({ services: prev });
      throw err;
    }
  },
}));
