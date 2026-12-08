import { useEffect, useState } from 'react';
import { api } from './api/client';
import { connectRealtimeWS } from './api/ws';
import { AlertsDrawer } from './features/alerts/AlertsDrawer';
import { AuthScreen } from './features/auth/AuthScreen';
import { BackgroundStage } from './features/background/BackgroundStage';
import { CustomStyleInjector } from './features/background/CustomStyleInjector';
import { SafeModeBanner } from './features/background/SafeModeBanner';
import { CommandPalette } from './features/command/CommandPalette';
import { BentoBoard } from './features/dashboard/BentoBoard';
import { FrpDrawer } from './features/frp/FrpDrawer';
import { HostsDrawer } from './features/hosts/HostsDrawer';
import { TopBar } from './features/layout/TopBar';
import { ServiceModal } from './features/services/ServiceModal';
import { AppearanceDrawer } from './features/settings/AppearanceDrawer';
import { useAppStore } from './stores/useAppStore';
import { useDashboardStore } from './stores/useDashboardStore';
import { useFrpStore } from './stores/useFrpStore';
import { useHostsStore } from './stores/useHostsStore';
import type { Service } from './types/api';

export function App() {
  const bootstrap = useAppStore((s) => s.bootstrap);
  const loading = useAppStore((s) => s.loading);
  const error = useAppStore((s) => s.error);
  const appearance = useAppStore((s) => s.appearance);
  const fetchBootstrap = useAppStore((s) => s.fetchBootstrap);
  const fetchWeather = useAppStore((s) => s.fetchWeather);

  const fetchDashboard = useDashboardStore((s) => s.fetchDashboard);
  const applyProbe = useDashboardStore((s) => s.applyProbe);

  const applyHostStatus = useHostsStore((s) => s.applyHostStatus);
  const applyHostMetrics = useHostsStore((s) => s.applyHostMetrics);
  const applyHostContainers = useHostsStore((s) => s.applyHostContainers);
  const fetchFrpOverview = useFrpStore((s) => s.fetchOverview);

  const [modalOpen, setModalOpen] = useState(false);
  const [editingService, setEditingService] = useState<Service | null>(null);
  const [defaultGroupId, setDefaultGroupId] = useState<string | undefined>(undefined);
  const [adoptDraft, setAdoptDraft] = useState<Partial<Service> | null>(null);
  const [loginRequested, setLoginRequested] = useState(false);

  useEffect(() => {
    void fetchBootstrap();
  }, [fetchBootstrap]);

  useEffect(() => {
    const handler = () => {
      useFrpStore.getState().openDrawer('tunnels');
    };
    window.addEventListener('xm:open-frp', handler);
    return () => window.removeEventListener('xm:open-frp', handler);
  }, []);

  const isAuthed =
    bootstrap !== null && (bootstrap.auth_mode === 'none' || bootstrap.authenticated);
  const isGuestMode =
    bootstrap !== null && !isAuthed && Boolean(bootstrap.guest_enabled) && !loginRequested;

  useEffect(() => {
    if (!isGuestMode) return;
    api
      .guestDashboard()
      .then((g) => {
        useDashboardStore.setState({
          workspaces: g.workspaces || [],
          groups: g.groups || [],
          services: g.services || [],
          probes: g.probes || {},
        });
        if (g.workspaces?.length > 0 && !useAppStore.getState().activeWorkspaceId) {
          useAppStore.getState().setActiveWorkspaceId(g.workspaces[0].id);
        }
        if (g.appearance) {
          useAppStore.getState().setAppearance(g.appearance);
        }
      })
      .catch(() => {});
  }, [isGuestMode]);

  useEffect(() => {
    if (!isAuthed) return;
    setLoginRequested(false);

    void fetchDashboard().catch(() => {});
    void fetchFrpOverview().catch(() => {});

    const disconnect = connectRealtimeWS({
      onHostStatus: applyHostStatus,
      onHostMetrics: applyHostMetrics,
      onHostContainers: applyHostContainers,
      onServiceProbe: applyProbe,
      onReconnect: () => {
        void fetchDashboard().catch(() => {});
      },
    });

    return disconnect;
  }, [isAuthed, fetchDashboard, fetchFrpOverview, applyHostStatus, applyHostMetrics, applyHostContainers, applyProbe]);

  useEffect(() => {
    if (!isAuthed) return;
    if (!appearance.ambient_weather && !appearance.show_clock_weather) return;

    void fetchWeather();
    const timer = window.setInterval(() => {
      void fetchWeather();
    }, 30 * 60 * 1000);
    return () => window.clearInterval(timer);
  }, [isAuthed, appearance.ambient_weather, appearance.show_clock_weather, appearance.weather_lat, appearance.weather_lon, fetchWeather]);

  const openAddService = (groupId: string) => {
    setEditingService(null);
    setAdoptDraft(null);
    setDefaultGroupId(groupId);
    setModalOpen(true);
  };

  const openEditService = (svc: Service) => {
    setEditingService(svc);
    setAdoptDraft(null);
    setDefaultGroupId(svc.group_id);
    setModalOpen(true);
  };

  const openAdoptContainer = (draft: Partial<Service>) => {
    setEditingService(null);
    setAdoptDraft(draft);
    setDefaultGroupId(undefined);
    setModalOpen(true);
  };

  return (
    <div className="relative min-h-screen">
      <BackgroundStage />
      <CustomStyleInjector />
      <SafeModeBanner />

      {loading ? (
        <div className="relative z-10 min-h-screen flex items-center justify-center text-sm text-[var(--text-secondary)]">
          正在连接 XM-Hub...
        </div>
      ) : error ? (
        <div className="relative z-10 min-h-screen flex items-center justify-center p-4">
          <div className="glass-panel p-6 text-center space-y-3 max-w-sm">
            <div className="text-sm font-semibold text-rose-300">连接后端失败</div>
            <div className="text-xs text-[var(--text-secondary)]">{error}</div>
            <button
              onClick={() => void fetchBootstrap()}
              className="px-4 py-2 rounded-xl text-xs bg-sky-500 text-slate-950 font-medium cursor-pointer"
            >
              重试
            </button>
          </div>
        </div>
      ) : isGuestMode ? (
        <>
          <TopBar readOnly onGuestLogin={() => setLoginRequested(true)} />
          <BentoBoard readOnly onAddService={() => {}} onEditService={() => {}} />
        </>
      ) : !isAuthed && bootstrap ? (
        <AuthScreen initialized={bootstrap.initialized} />
      ) : (
        <>
          <TopBar />
          <AppearanceDrawer />
          <CommandPalette />
          <BentoBoard onAddService={openAddService} onEditService={openEditService} />
          <HostsDrawer onAdoptContainer={openAdoptContainer} />
          <FrpDrawer />
          <AlertsDrawer />
          <ServiceModal
            open={modalOpen}
            onClose={() => setModalOpen(false)}
            editingService={editingService}
            defaultGroupId={defaultGroupId}
            adoptDraft={adoptDraft}
          />
        </>
      )}
    </div>
  );
}

export default App;
