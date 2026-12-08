import { create } from 'zustand';
import { api, onUnauthorized } from '../api/client';
import { computeDaylightFactor } from '../lib/daylight';
import type { AppearanceSettings, BootstrapState, NetworkMode, WeatherData } from '../types/api';

export type StudioTab = 'skin' | 'background' | 'ambient' | 'advanced' | 'backup';

export const DEFAULT_APPEARANCE: AppearanceSettings = {
  skin: 'minimal-bento',
  theme: 'dark',
  accent_color: '#3b82f6',
  glass_blur: 20,
  card_opacity: 0.52,
  scrim_opacity: 0.24,
  border_radius: 'md',
  bg_type: 'skin',
  bg_preset: 'mesh',
  bg_image_url: '',
  bg_slideshow_urls: [],
  bg_slideshow_minutes: 5,
  bg_video_url: '',
  bg_video_poster_url: '',
  shader_colors: ['#38bdf8', '#6366f1', '#10b981'],
  shader_speed: 1.0,
  ambient_day_night: false,
  ambient_weather: false,
  weather_city: 'Beijing',
  weather_lat: 39.9042,
  weather_lon: 116.4074,
  show_clock_weather: false,
  power_saver: false,
  custom_domain_suffixes: ['.local', '.lan', '.home.arpa'],
  custom_css: '',
  custom_shader: '',
};

const RADIUS_MAP: Record<AppearanceSettings['border_radius'], string> = {
  sm: '12px',
  md: '16px',
  lg: '20px',
  xl: '26px',
};

function hexToSoftRgba(hex: string, alpha = 0.16): string {
  const clean = hex.replace('#', '').trim();
  if (/^[0-9a-fA-F]{6}$/.test(clean)) {
    const r = parseInt(clean.slice(0, 2), 16);
    const g = parseInt(clean.slice(2, 4), 16);
    const b = parseInt(clean.slice(4, 6), 16);
    return `rgba(${r}, ${g}, ${b}, ${alpha})`;
  }
  return `rgba(59, 130, 246, ${alpha})`;
}

export function resolveEffectiveTheme(app: AppearanceSettings, weather?: WeatherData | null): 'dark' | 'light' {
  if (app.theme === 'auto') {
    const factor = computeDaylightFactor(new Date(), weather?.sunrise, weather?.sunset);
    return factor >= 0.45 ? 'light' : 'dark';
  }
  return app.theme === 'light' ? 'light' : 'dark';
}

export function syncAppearanceDOM(app: AppearanceSettings, weather?: WeatherData | null) {
  const root = document.documentElement;
  root.setAttribute('data-skin', app.skin || 'minimal-bento');
  root.setAttribute('data-theme', resolveEffectiveTheme(app, weather));
  const hasCustomBG = Boolean(app.bg_type && app.bg_type !== 'skin');
  if (hasCustomBG) {
    root.setAttribute('data-custom-bg', 'true');
  } else {
    root.removeAttribute('data-custom-bg');
  }

  root.style.setProperty('--glass-blur', `${app.glass_blur}px`);
  root.style.setProperty('--card-opacity', String(app.card_opacity));
  root.style.setProperty('--scrim-opacity', String(app.scrim_opacity));
  root.style.setProperty('--radius-card', RADIUS_MAP[app.border_radius] || '16px');
  const accent = app.accent_color || '#3b82f6';
  root.style.setProperty('--accent', accent);
  root.style.setProperty('--accent-soft', hexToSoftRgba(accent, 0.16));
}

function loadNetworkMode(): NetworkMode {
  try {
    const raw = localStorage.getItem('xm_network_mode');
    if (raw === 'internal' || raw === 'external' || raw === 'auto') {
      return raw;
    }
  } catch {
    // ignore
  }
  return 'auto';
}

function detectSafeMode(): boolean {
  try {
    return new URLSearchParams(window.location.search).get('safe') === '1';
  } catch {
    return false;
  }
}

interface AppState {
  bootstrap: BootstrapState | null;
  loading: boolean;
  error: string | null;
  safeMode: boolean;
  networkMode: NetworkMode;
  activeWorkspaceId: string;
  editMode: boolean;
  hostsDrawerOpen: boolean;
  alertsDrawerOpen: boolean;
  appearanceOpen: boolean;
  commandOpen: boolean;
  guestViewMode: boolean;
  studioTab: StudioTab;
  appearance: AppearanceSettings;
  weather: WeatherData | null;

  fetchBootstrap: () => Promise<void>;
  fetchWeather: (lat?: number, lon?: number) => Promise<void>;
  setAuthenticated: (ok: boolean) => void;
  setSafeMode: (v: boolean) => void;
  setNetworkMode: (mode: NetworkMode) => void;
  setActiveWorkspaceId: (id: string) => void;
  setEditMode: (v: boolean) => void;
  setHostsDrawerOpen: (v: boolean) => void;
  setAlertsDrawerOpen: (v: boolean) => void;
  setAppearanceOpen: (v: boolean, tab?: StudioTab) => void;
  setCommandOpen: (v: boolean) => void;
  setGuestViewMode: (v: boolean) => void;
  setStudioTab: (tab: StudioTab) => void;
  setAppearance: (app: AppearanceSettings) => void;
  updateAppearanceLocal: (partial: Partial<AppearanceSettings>) => void;
  saveAppearance: (next: AppearanceSettings) => Promise<void>;
}

export const useAppStore = create<AppState>((set, get) => {
  onUnauthorized(() => {
    set((state) => ({
      bootstrap: state.bootstrap ? { ...state.bootstrap, authenticated: false } : state.bootstrap,
    }));
  });

  syncAppearanceDOM(DEFAULT_APPEARANCE, null);

  return {
    bootstrap: null,
    loading: true,
    error: null,
    safeMode: detectSafeMode(),
    networkMode: loadNetworkMode(),
    activeWorkspaceId: '',
    editMode: false,
    hostsDrawerOpen: false,
    alertsDrawerOpen: false,
    appearanceOpen: false,
    commandOpen: false,
    guestViewMode: false,
    studioTab: 'skin',
    appearance: DEFAULT_APPEARANCE,
    weather: null,

    fetchBootstrap: async () => {
      set({ loading: true, error: null });
      try {
        const bs = await api.bootstrap();
        const app = { ...DEFAULT_APPEARANCE, ...(bs.appearance || {}) };
        syncAppearanceDOM(app, get().weather);
        set({ bootstrap: bs, appearance: app, loading: false });
      } catch (err) {
        set({ error: (err as Error).message, loading: false });
      }
    },

    fetchWeather: async (lat, lon) => {
      const app = get().appearance;
      const targetLat = lat ?? app.weather_lat ?? 39.9042;
      const targetLon = lon ?? app.weather_lon ?? 116.4074;
      try {
        const w = await api.getWeather(targetLat, targetLon);
        set({ weather: w });
        syncAppearanceDOM(get().appearance, w);
      } catch {
        // Silent fallback in offline environments
      }
    },

    setAuthenticated: (ok) =>
      set((state) => ({
        bootstrap: state.bootstrap ? { ...state.bootstrap, initialized: true, authenticated: ok } : null,
      })),

    setSafeMode: (v) => set({ safeMode: v }),

    setNetworkMode: (mode) => {
      try {
        localStorage.setItem('xm_network_mode', mode);
      } catch {
        // ignore
      }
      set({ networkMode: mode });
    },

    setActiveWorkspaceId: (id) => set({ activeWorkspaceId: id }),
    setEditMode: (v) => set({ editMode: v }),
    setHostsDrawerOpen: (v) => set({ hostsDrawerOpen: v }),
    setAlertsDrawerOpen: (v) => set({ alertsDrawerOpen: v }),
    setAppearanceOpen: (v, tab) =>
      set((s) => ({
        appearanceOpen: v,
        studioTab: tab ?? s.studioTab,
      })),
    setCommandOpen: (v) => set({ commandOpen: v }),
    setGuestViewMode: (v) => set({ guestViewMode: v }),
    setStudioTab: (tab) => set({ studioTab: tab }),

    setAppearance: (app) => {
      const merged = { ...DEFAULT_APPEARANCE, ...app };
      syncAppearanceDOM(merged, get().weather);
      set({ appearance: merged });
    },

    updateAppearanceLocal: (partial) =>
      set((state) => {
        const next = { ...state.appearance, ...partial };
        syncAppearanceDOM(next, state.weather);
        return { appearance: next };
      }),

    saveAppearance: async (next) => {
      const weather = get().weather;
      syncAppearanceDOM(next, weather);
      set({ appearance: next });
      const saved = await api.updateAppearance(next);
      const merged = { ...DEFAULT_APPEARANCE, ...saved };
      syncAppearanceDOM(merged, weather);
      set({ appearance: merged });
    },
  };
});
