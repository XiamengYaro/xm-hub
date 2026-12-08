import { create } from 'zustand';
import { api } from '../api/client';
import type {
  FrpConfig,
  FrpConfigUpdate,
  FrpOverview,
  FrpProxyInput,
  FrpRestoreResult,
  FrpSnapshot,
  FrpTestResult,
  FrpTraffic,
  FrpTunnelDraft,
} from '../types/api';

export type FrpDrawerTab = 'tunnels' | 'snapshots' | 'settings';

interface FrpState {
  drawerOpen: boolean;
  activeTab: FrpDrawerTab;
  overview: FrpOverview | null;
  config: FrpConfig | null;
  snapshots: FrpSnapshot[];
  loading: boolean;
  error: string;
  draftTunnel: FrpTunnelDraft | null;

  openDrawer: (tab?: FrpDrawerTab, draft?: FrpTunnelDraft | null) => void;
  closeDrawer: () => void;
  setActiveTab: (tab: FrpDrawerTab) => void;
  clearDraft: () => void;

  fetchOverview: () => Promise<FrpOverview>;
  fetchConfig: () => Promise<FrpConfig>;
  saveConfig: (payload: FrpConfigUpdate) => Promise<FrpConfig>;
  testConnection: (payload: FrpConfigUpdate) => Promise<FrpTestResult>;
  createProxy: (payload: FrpProxyInput) => Promise<void>;
  updateProxy: (name: string, payload: FrpProxyInput) => Promise<void>;
  deleteProxy: (name: string) => Promise<void>;
  fetchTraffic: (name: string) => Promise<FrpTraffic>;
  clearOffline: () => Promise<void>;
  fetchSnapshots: () => Promise<FrpSnapshot[]>;
  createSnapshot: () => Promise<FrpSnapshot>;
  restoreSnapshot: (filename: string) => Promise<FrpRestoreResult>;
}

export const useFrpStore = create<FrpState>((set, get) => ({
  drawerOpen: false,
  activeTab: 'tunnels',
  overview: null,
  config: null,
  snapshots: [],
  loading: false,
  error: '',
  draftTunnel: null,

  openDrawer: (tab = 'tunnels', draft = null) =>
    set({
      drawerOpen: true,
      activeTab: tab,
      draftTunnel: draft,
      error: '',
    }),

  closeDrawer: () => set({ drawerOpen: false, draftTunnel: null }),
  setActiveTab: (tab) => set({ activeTab: tab }),
  clearDraft: () => set({ draftTunnel: null }),

  fetchOverview: async () => {
    set({ loading: true, error: '' });
    try {
      const ov = await api.frpOverview();
      set({ overview: ov, loading: false });
      return ov;
    } catch (err) {
      const msg = (err as Error).message;
      set({ error: msg, loading: false });
      throw err;
    }
  },

  fetchConfig: async () => {
    const cfg = await api.frpGetConfig();
    set({ config: cfg });
    return cfg;
  },

  saveConfig: async (payload) => {
    const saved = await api.frpSaveConfig(payload);
    set({ config: saved });
    void get().fetchOverview().catch(() => {});
    return saved;
  },

  testConnection: async (payload) => {
    return api.frpTestConnection(payload);
  },

  createProxy: async (payload) => {
    await api.frpCreateProxy(payload);
    await get().fetchOverview();
    void get().fetchSnapshots().catch(() => {});
  },

  updateProxy: async (name, payload) => {
    await api.frpUpdateProxy(name, payload);
    await get().fetchOverview();
    void get().fetchSnapshots().catch(() => {});
  },

  deleteProxy: async (name) => {
    await api.frpDeleteProxy(name);
    await get().fetchOverview();
    void get().fetchSnapshots().catch(() => {});
  },

  fetchTraffic: async (name) => {
    return api.frpTraffic(name);
  },

  clearOffline: async () => {
    await api.frpClearOffline();
    await get().fetchOverview();
  },

  fetchSnapshots: async () => {
    const snaps = await api.frpListSnapshots();
    set({ snapshots: snaps });
    return snaps;
  },

  createSnapshot: async () => {
    const snap = await api.frpCreateSnapshot();
    await get().fetchSnapshots();
    return snap;
  },

  restoreSnapshot: async (filename) => {
    const res = await api.frpRestoreSnapshot(filename);
    await get().fetchOverview();
    return res;
  },
}));
