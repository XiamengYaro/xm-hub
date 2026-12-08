import { useEffect, useState } from 'react';
import {
  Archive,
  Check,
  CloudSun,
  Code2,
  Download,
  FileJson,
  Image as ImageIcon,
  Layers,
  MapPin,
  Moon,
  Palette,
  Play,
  Plus,
  Search,
  Sparkles,
  Sun,
  SunMoon,
  Trash2,
  Upload,
  Video,
  X,
} from 'lucide-react';
import { api } from '../../api/client';
import { computeDaylightFactor, getDayPhaseLabel } from '../../lib/daylight';
import { useAppStore, type StudioTab } from '../../stores/useAppStore';
import { useDashboardStore } from '../../stores/useDashboardStore';
import type { AppearanceSettings, AssetItem, CityOption, SkinId } from '../../types/api';
import { extractVideoPosterBlob } from '../background/VideoLayer';
import {
  CUSTOM_SHADER_TEMPLATE,
  SHADER_PRESETS,
  compileAndValidateFragmentShader,
} from '../background/shaders/presets';

export const SKIN_OPTIONS: {
  id: SkinId;
  name: string;
  subtitle: string;
  previewBg: string;
  previewCard: string;
  previewBorder: string;
}[] = [
  {
    id: 'minimal-bento',
    name: '极简现代',
    subtitle: 'Linear · 克制线条与清晰层级',
    previewBg: 'bg-zinc-950',
    previewCard: 'bg-zinc-900',
    previewBorder: 'border-white/15',
  },
  {
    id: 'pure-clean',
    name: '苹果留白',
    subtitle: '微点阵底纹 · 柔和悬浮阴影',
    previewBg: 'bg-slate-900',
    previewCard: 'bg-slate-800/90',
    previewBorder: 'border-white/10',
  },
  {
    id: 'swiss-compact',
    name: '瑞士紧凑',
    subtitle: '方正小圆角 · 高密度高效扫览',
    previewBg: 'bg-neutral-950',
    previewCard: 'bg-neutral-900',
    previewBorder: 'border-white/25',
  },
  {
    id: 'liquid-glass',
    name: '液态毛玻璃',
    subtitle: '通透磨砂 · 流体极光动态背景',
    previewBg: 'bg-gradient-to-tr from-slate-950 via-sky-950 to-indigo-950',
    previewCard: 'bg-white/15',
    previewBorder: 'border-white/25',
  },
  {
    id: 'cyber-ambient',
    name: '赛博流光',
    subtitle: '黑曜石底 · 霓虹微光边缘',
    previewBg: 'bg-slate-950',
    previewCard: 'bg-slate-900/90',
    previewBorder: 'border-cyan-400/50',
  },
];

const ACCENT_SWATCHES = [
  { label: '极简蓝', color: '#3b82f6' },
  { label: '极简灰白', color: '#a1a1aa' },
  { label: '翡翠绿', color: '#10b981' },
  { label: '靛蓝紫', color: '#8b5cf6' },
  { label: '暖琥珀', color: '#f59e0b' },
  { label: '赛博青', color: '#06b6d4' },
];

const GRADIENT_PRESETS = [
  { id: 'aurora-slate', name: '极光星幕', dot: 'from-sky-400 to-indigo-500' },
  { id: 'midnight-ocean', name: '深海静谧', dot: 'from-cyan-400 to-blue-600' },
  { id: 'warm-dusk', name: '暮光绯影', dot: 'from-pink-400 to-orange-400' },
  { id: 'emerald-mist', name: '翡翠森雾', dot: 'from-emerald-400 to-teal-500' },
];

export function AppearanceDrawer() {
  const open = useAppStore((s) => s.appearanceOpen);
  const setOpen = useAppStore((s) => s.setAppearanceOpen);
  const tab = useAppStore((s) => s.studioTab);
  const setTab = useAppStore((s) => s.setStudioTab);
  const appearance = useAppStore((s) => s.appearance);
  const updateLocal = useAppStore((s) => s.updateAppearanceLocal);
  const saveAppearance = useAppStore((s) => s.saveAppearance);
  const weather = useAppStore((s) => s.weather);
  const fetchWeather = useAppStore((s) => s.fetchWeather);

  const [saving, setSaving] = useState(false);
  const [wallpapers, setWallpapers] = useState<AssetItem[]>([]);
  const [videos, setVideos] = useState<AssetItem[]>([]);
  const [uploading, setUploading] = useState(false);
  const [uploadError, setUploadError] = useState('');

  // Ambient city search
  const [cityQuery, setCityQuery] = useState('');
  const [cityResults, setCityResults] = useState<CityOption[]>([]);
  const [searchingCity, setSearchingCity] = useState(false);

  // Advanced CSS / GLSL drafts
  const [cssDraft, setCssDraft] = useState('');
  const [shaderDraft, setShaderDraft] = useState('');
  const [shaderCompileMsg, setShaderCompileMsg] = useState<{ ok: boolean; text: string } | null>(null);

  // Backup / Restore state
  const [jsonMode, setJsonMode] = useState<'replace' | 'merge'>('replace');
  const [restoring, setRestoring] = useState(false);
  const [backupMsg, setBackupMsg] = useState<{ ok: boolean; text: string } | null>(null);

  useEffect(() => {
    if (!open) return;
    setCssDraft(appearance.custom_css || '');
    setShaderDraft(appearance.custom_shader || '');
    setShaderCompileMsg(null);
    setUploadError('');
    void loadAssets();
  }, [open]);

  const loadAssets = async () => {
    try {
      const [wps, vids] = await Promise.all([
        api.listAssets('wallpaper'),
        api.listAssets('video'),
      ]);
      setWallpapers(wps);
      setVideos(vids);
    } catch {
      // ignore
    }
  };

  if (!open) return null;

  const commitPatch = async (partial: Partial<AppearanceSettings>) => {
    const next = { ...appearance, ...partial };
    setSaving(true);
    try {
      await saveAppearance(next);
    } finally {
      setSaving(false);
    }
  };

  const handleUploadWallpaper = async (file: File) => {
    setUploadError('');
    setUploading(true);
    try {
      const asset = await api.uploadAsset('wallpaper', file);
      await loadAssets();
      if (appearance.bg_type === 'slideshow') {
        const nextList = Array.from(new Set([...(appearance.bg_slideshow_urls || []), asset.url]));
        await commitPatch({ bg_slideshow_urls: nextList });
      } else {
        await commitPatch({ bg_type: 'image', bg_image_url: asset.url });
      }
    } catch (err) {
      setUploadError((err as Error).message);
    } finally {
      setUploading(false);
    }
  };

  const handleUploadVideo = async (file: File) => {
    setUploadError('');
    setUploading(true);
    try {
      const posterBlob = await extractVideoPosterBlob(file);
      const asset = await api.uploadAsset('video', file, posterBlob);
      await loadAssets();
      await commitPatch({
        bg_type: 'video',
        bg_video_url: asset.url,
        bg_video_poster_url: asset.thumb_url || '',
      });
    } catch (err) {
      setUploadError((err as Error).message);
    } finally {
      setUploading(false);
    }
  };

  const handleDeleteAsset = async (asset: AssetItem) => {
    await api.deleteAsset(asset.id);
    await loadAssets();
  };

  const handleCitySearch = async () => {
    if (!cityQuery.trim()) return;
    setSearchingCity(true);
    try {
      const res = await api.geocodeCity(cityQuery.trim());
      setCityResults(res);
    } finally {
      setSearchingCity(false);
    }
  };

  const handleApplyCity = async (c: CityOption) => {
    const label = c.admin1 ? `${c.name} · ${c.admin1}` : c.name;
    setCityResults([]);
    setCityQuery('');
    await commitPatch({
      weather_city: label,
      weather_lat: c.latitude,
      weather_lon: c.longitude,
    });
    await fetchWeather(c.latitude, c.longitude);
  };

  const handleValidateShader = () => {
    const res = compileAndValidateFragmentShader(shaderDraft);
    setShaderCompileMsg({
      ok: res.ok,
      text: res.ok ? 'GLSL 编译校验通过！可以保存并启用' : res.error || '编译失败',
    });
  };

  const handleSaveAdvanced = async (activateCustomShader: boolean) => {
    if (shaderDraft.trim()) {
      const check = compileAndValidateFragmentShader(shaderDraft);
      if (!check.ok) {
        setShaderCompileMsg({ ok: false, text: check.error || 'GLSL 编译校验失败，未保存' });
        return;
      }
      setShaderCompileMsg({ ok: true, text: '编译通过并已保存生效' });
    }
    await commitPatch({
      custom_css: cssDraft,
      custom_shader: shaderDraft,
      ...(activateCustomShader ? { bg_type: 'shader', bg_preset: 'custom' } : {}),
    });
  };

  const handleImportJSON = async (file: File) => {
    setBackupMsg(null);
    setRestoring(true);
    try {
      const text = await file.text();
      const parsed = JSON.parse(text);
      const res = await api.importBackupJSON(parsed, jsonMode);
      await useDashboardStore.getState().fetchDashboard();
      setBackupMsg({
        ok: true,
        text: `JSON 导入成功：${res.summary.workspaces} 个工作区、${res.summary.groups} 个分组、${res.summary.services} 张卡片`,
      });
    } catch (err) {
      setBackupMsg({ ok: false, text: `JSON 导入失败：${(err as Error).message}` });
    } finally {
      setRestoring(false);
    }
  };

  const handleImportZIP = async (file: File) => {
    setBackupMsg(null);
    setRestoring(true);
    try {
      const res = await api.importBackupZIP(file);
      await useDashboardStore.getState().fetchDashboard();
      setBackupMsg({
        ok: true,
        text: `ZIP 全量恢复成功：${res.summary.services} 张卡片、${res.summary.hosts} 台主机、${res.summary.assets} 项媒体资产`,
      });
    } catch (err) {
      setBackupMsg({ ok: false, text: `ZIP 恢复失败：${(err as Error).message}` });
    } finally {
      setRestoring(false);
    }
  };

  const showGlassSliders =
    appearance.skin === 'liquid-glass' ||
    appearance.skin === 'cyber-ambient' ||
    appearance.bg_type !== 'skin';

  const daylightFactor = computeDaylightFactor(new Date(), weather?.sunrise, weather?.sunset);
  const dayPhase = getDayPhaseLabel(daylightFactor, new Date().getHours());

  return (
    <div className="fixed inset-0 z-50 flex justify-end pointer-events-none">
      {/* Light click-away zone so live preview remains completely visible */}
      <div
        onClick={() => setOpen(false)}
        className="flex-1 pointer-events-auto bg-black/20"
      />

      <aside className="pointer-events-auto w-full max-w-[430px] h-full glass-surface border-l border-[var(--card-border)] flex flex-col shadow-2xl">
        {/* Header */}
        <div className="px-5 py-4 border-b border-[var(--card-border)] flex items-center justify-between">
          <div className="flex items-center gap-2">
            <Palette size={17} style={{ color: 'var(--accent)' }} />
            <h2 className="text-sm font-semibold">桌面个性化工作室</h2>
            {saving && <span className="text-[11px] text-[var(--text-muted)]">保存中...</span>}
          </div>
          <button
            onClick={() => setOpen(false)}
            className="p-1.5 rounded-xl hover:bg-[var(--surface-pill)] text-[var(--text-secondary)] cursor-pointer"
          >
            <X size={16} />
          </button>
        </div>

        {/* 5 Studio Tabs */}
        <div className="px-5 pt-3 pb-2 border-b border-[var(--card-border)] grid grid-cols-5 gap-1.5 text-xs">
          {(
            [
              ['skin', '风格', Palette],
              ['background', '背景', Sparkles],
              ['ambient', '氛围', CloudSun],
              ['advanced', '高级', Code2],
              ['backup', '备份', Archive],
            ] as [StudioTab, string, typeof Palette][]
          ).map(([id, label, Icon]) => {
            const active = tab === id;
            return (
              <button
                key={id}
                onClick={() => setTab(id)}
                className={`py-2 rounded-xl flex items-center justify-center gap-1.5 font-medium transition cursor-pointer border ${
                  active
                    ? 'bg-[var(--accent-soft)] text-[var(--text-primary)]'
                    : 'bg-[var(--surface-pill)] text-[var(--text-secondary)] border-transparent hover:bg-[var(--surface-pill-hover)]'
                }`}
                style={active ? { borderColor: 'var(--accent)' } : undefined}
              >
                <Icon size={13} />
                <span>{label}</span>
              </button>
            );
          })}
        </div>

        {/* Tab Content */}
        <div className="flex-1 overflow-y-auto p-5 space-y-5 text-xs">
          {tab === 'skin' && (
            <>
              <div>
                <div className="mb-2 font-medium text-[var(--text-secondary)]">5 套视觉皮肤</div>
                <div className="grid grid-cols-2 gap-2.5">
                  {SKIN_OPTIONS.map((opt) => {
                    const active = appearance.skin === opt.id;
                    return (
                      <button
                        key={opt.id}
                        onClick={() => void commitPatch({ skin: opt.id })}
                        className={`p-2.5 rounded-xl border text-left transition cursor-pointer ${
                          active
                            ? 'bg-[var(--accent-soft)]'
                            : 'border-[var(--card-border)] bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)]'
                        }`}
                        style={active ? { borderColor: 'var(--accent)' } : undefined}
                      >
                        <div
                          className={`h-9 rounded-lg ${opt.previewBg} p-1.5 mb-2 flex items-center gap-1 border border-white/10 overflow-hidden`}
                        >
                          <div className={`w-4 h-full rounded-sm ${opt.previewCard} border ${opt.previewBorder}`} />
                          <div className={`flex-1 h-full rounded-sm ${opt.previewCard} border ${opt.previewBorder}`} />
                        </div>
                        <div className="font-medium text-[var(--text-primary)]">{opt.name}</div>
                        <div className="text-[10px] text-[var(--text-muted)] truncate mt-0.5">
                          {opt.subtitle}
                        </div>
                      </button>
                    );
                  })}
                </div>
              </div>

              <div>
                <div className="mb-1.5 font-medium text-[var(--text-secondary)]">明暗模式</div>
                <div className="grid grid-cols-3 gap-1.5 p-1 rounded-xl bg-[var(--surface-pill)] border border-[var(--card-border)]">
                  {(
                    [
                      ['dark', '深色', Moon],
                      ['light', '浅色', Sun],
                      ['auto', '跟随昼夜', SunMoon],
                    ] as const
                  ).map(([val, label, Icon]) => (
                    <button
                      key={val}
                      onClick={() => void commitPatch({ theme: val })}
                      className={`py-1.5 rounded-lg flex items-center justify-center gap-1 font-medium transition cursor-pointer ${
                        appearance.theme === val
                          ? 'bg-[var(--card-bg)] text-[var(--text-primary)] shadow-xs'
                          : 'text-[var(--text-secondary)]'
                      }`}
                    >
                      <Icon size={13} />
                      <span>{label}</span>
                    </button>
                  ))}
                </div>
              </div>

              <div>
                <div className="mb-1.5 font-medium text-[var(--text-secondary)]">强调色</div>
                <div className="flex items-center gap-2 flex-wrap">
                  {ACCENT_SWATCHES.map((sw) => {
                    const active = appearance.accent_color.toLowerCase() === sw.color.toLowerCase();
                    return (
                      <button
                        key={sw.color}
                        onClick={() => void commitPatch({ accent_color: sw.color })}
                        title={sw.label}
                        className={`w-6 h-6 rounded-full border-2 transition cursor-pointer ${
                          active ? 'scale-110 border-[var(--text-primary)]' : 'border-transparent'
                        }`}
                        style={{ backgroundColor: sw.color }}
                      />
                    );
                  })}
                  <input
                    type="color"
                    value={appearance.accent_color}
                    onChange={(e) => updateLocal({ accent_color: e.target.value })}
                    onBlur={() => void saveAppearance(appearance)}
                    className="w-7 h-7 rounded-lg cursor-pointer bg-transparent border-0"
                    title="自定义强调色"
                  />
                </div>
              </div>

              {showGlassSliders && (
                <div className="pt-3 border-t border-[var(--card-border)] space-y-3">
                  <div className="font-medium text-[var(--text-secondary)]">通透度与可读性调节</div>
                  <SliderRow
                    label="毛玻璃模糊度"
                    valueText={`${appearance.glass_blur}px`}
                    min={0}
                    max={40}
                    step={1}
                    value={appearance.glass_blur}
                    onChange={(v) => updateLocal({ glass_blur: v })}
                    onCommit={() => void saveAppearance(appearance)}
                  />
                  <SliderRow
                    label="卡片不透明度"
                    valueText={`${Math.round(appearance.card_opacity * 100)}%`}
                    min={0.15}
                    max={0.95}
                    step={0.02}
                    value={appearance.card_opacity}
                    onChange={(v) => updateLocal({ card_opacity: v })}
                    onCommit={() => void saveAppearance(appearance)}
                  />
                  <SliderRow
                    label="背景压暗遮罩"
                    valueText={`${Math.round(appearance.scrim_opacity * 100)}%`}
                    min={0}
                    max={0.7}
                    step={0.02}
                    value={appearance.scrim_opacity}
                    onChange={(v) => updateLocal({ scrim_opacity: v })}
                    onCommit={() => void saveAppearance(appearance)}
                  />
                </div>
              )}
            </>
          )}

          {tab === 'background' && (
            <>
              <div>
                <div className="mb-2 font-medium text-[var(--text-secondary)]">背景引擎模式</div>
                <div className="grid grid-cols-3 gap-1.5">
                  {(
                    [
                      ['skin', '跟随皮肤', Layers],
                      ['image', '静态壁纸', ImageIcon],
                      ['slideshow', '壁纸轮播', Play],
                      ['video', '动态视频', Video],
                      ['shader', 'WebGL 特效', Sparkles],
                      ['gradient', '流体渐变', Palette],
                    ] as const
                  ).map(([id, label, Icon]) => {
                    const active = appearance.bg_type === id;
                    return (
                      <button
                        key={id}
                        onClick={() => void commitPatch({ bg_type: id })}
                        className={`px-2.5 py-2 rounded-xl border flex items-center gap-1.5 transition cursor-pointer ${
                          active
                            ? 'bg-[var(--accent-soft)] text-[var(--text-primary)]'
                            : 'border-[var(--card-border)] bg-[var(--surface-pill)] text-[var(--text-secondary)]'
                        }`}
                        style={active ? { borderColor: 'var(--accent)' } : undefined}
                      >
                        <Icon size={13} />
                        <span>{label}</span>
                      </button>
                    );
                  })}
                </div>
              </div>

              {uploadError && (
                <div className="px-3 py-2 rounded-xl bg-rose-500/15 border border-rose-500/30 text-rose-300">
                  {uploadError}
                </div>
              )}

              {/* Image or Slideshow Panel */}
              {(appearance.bg_type === 'image' || appearance.bg_type === 'slideshow') && (
                <div className="space-y-3">
                  <label className="flex items-center justify-center gap-2 p-3 rounded-xl border border-dashed border-[var(--card-border)] bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] cursor-pointer">
                    <Upload size={14} />
                    <span>{uploading ? '上传中...' : '上传壁纸 (PNG / JPG / WebP，≤15MB)'}</span>
                    <input
                      type="file"
                      accept="image/png,image/jpeg,image/webp,image/gif"
                      className="hidden"
                      disabled={uploading}
                      onChange={(e) => {
                        const f = e.target.files?.[0];
                        if (f) void handleUploadWallpaper(f);
                        e.target.value = '';
                      }}
                    />
                  </label>

                  {appearance.bg_type === 'image' ? (
                    <div>
                      <div className="mb-1 text-[var(--text-secondary)]">壁纸链接（本地或外链）</div>
                      <input
                        value={appearance.bg_image_url}
                        onChange={(e) => updateLocal({ bg_image_url: e.target.value })}
                        onBlur={() => void saveAppearance(appearance)}
                        placeholder="https://... 或从下方已上传图库选择"
                        className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                      />
                    </div>
                  ) : (
                    <div className="space-y-2">
                      <div className="flex items-center justify-between">
                        <span className="text-[var(--text-secondary)]">
                          轮播清单（已选 {appearance.bg_slideshow_urls?.length || 0} 张）
                        </span>
                        <div className="flex items-center gap-1.5">
                          <span>每</span>
                          <input
                            type="number"
                            min={1}
                            max={1440}
                            value={appearance.bg_slideshow_minutes}
                            onChange={(e) =>
                              updateLocal({ bg_slideshow_minutes: Number(e.target.value) || 5 })
                            }
                            onBlur={() => void saveAppearance(appearance)}
                            className="w-14 px-2 py-1 rounded-lg bg-[var(--input-bg)] border border-[var(--card-border)] text-center"
                          />
                          <span>分钟切换</span>
                        </div>
                      </div>
                      {(appearance.bg_slideshow_urls || []).map((url, idx) => (
                        <div key={`${url}-${idx}`} className="flex items-center gap-2">
                          <img src={url} alt="" className="w-10 h-7 rounded object-cover" />
                          <span className="flex-1 truncate text-[11px]">{url}</span>
                          <button
                            onClick={() =>
                              void commitPatch({
                                bg_slideshow_urls: appearance.bg_slideshow_urls.filter((_, i) => i !== idx),
                              })
                            }
                            className="p-1 text-rose-400 hover:bg-rose-500/15 rounded cursor-pointer"
                          >
                            <Trash2 size={12} />
                          </button>
                        </div>
                      ))}
                    </div>
                  )}

                  {wallpapers.length > 0 && (
                    <div>
                      <div className="mb-1.5 text-[var(--text-secondary)]">已上传壁纸库</div>
                      <div className="grid grid-cols-3 gap-2">
                        {wallpapers.map((wp) => {
                          const selected =
                            appearance.bg_type === 'image'
                              ? appearance.bg_image_url === wp.url
                              : appearance.bg_slideshow_urls?.includes(wp.url);
                          return (
                            <div
                              key={wp.id}
                              className={`relative group rounded-xl overflow-hidden border h-16 cursor-pointer ${
                                selected ? 'border-sky-400 ring-1 ring-sky-400' : 'border-[var(--card-border)]'
                              }`}
                              onClick={() => {
                                if (appearance.bg_type === 'image') {
                                  void commitPatch({ bg_image_url: wp.url });
                                } else {
                                  const list = appearance.bg_slideshow_urls || [];
                                  const next = list.includes(wp.url)
                                    ? list.filter((u) => u !== wp.url)
                                    : [...list, wp.url];
                                  void commitPatch({ bg_slideshow_urls: next });
                                }
                              }}
                            >
                              <img src={wp.url} alt="" className="w-full h-full object-cover" />
                              {selected && (
                                <span className="absolute top-1 left-1 p-0.5 rounded bg-sky-500 text-slate-950">
                                  <Check size={10} />
                                </span>
                              )}
                              <button
                                onClick={(e) => {
                                  e.stopPropagation();
                                  void handleDeleteAsset(wp);
                                }}
                                className="opacity-0 group-hover:opacity-100 absolute top-1 right-1 p-1 rounded bg-black/70 text-rose-300 cursor-pointer"
                              >
                                <Trash2 size={10} />
                              </button>
                            </div>
                          );
                        })}
                      </div>
                    </div>
                  )}
                </div>
              )}

              {/* Video Wallpaper Panel */}
              {appearance.bg_type === 'video' && (
                <div className="space-y-3">
                  <label className="flex items-center justify-center gap-2 p-3 rounded-xl border border-dashed border-[var(--card-border)] bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] cursor-pointer">
                    <Upload size={14} />
                    <span>{uploading ? '提取首帧并上传中...' : '上传循环视频 (MP4 / WebM，≤80MB)'}</span>
                    <input
                      type="file"
                      accept="video/mp4,video/webm"
                      className="hidden"
                      disabled={uploading}
                      onChange={(e) => {
                        const f = e.target.files?.[0];
                        if (f) void handleUploadVideo(f);
                        e.target.value = '';
                      }}
                    />
                  </label>

                  <div>
                    <div className="mb-1 text-[var(--text-secondary)]">视频壁纸地址</div>
                    <input
                      value={appearance.bg_video_url}
                      onChange={(e) => updateLocal({ bg_video_url: e.target.value })}
                      onBlur={() => void saveAppearance(appearance)}
                      placeholder="/api/assets/videos/... 或外链 MP4/WebM"
                      className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                    />
                  </div>

                  {videos.length > 0 && (
                    <div className="grid grid-cols-2 gap-2">
                      {videos.map((v) => (
                        <div
                          key={v.id}
                          onClick={() =>
                            void commitPatch({
                              bg_video_url: v.url,
                              bg_video_poster_url: v.thumb_url || '',
                            })
                          }
                          className={`relative group rounded-xl overflow-hidden border h-20 cursor-pointer bg-slate-900 flex items-center justify-center ${
                            appearance.bg_video_url === v.url ? 'border-sky-400' : 'border-[var(--card-border)]'
                          }`}
                        >
                          {v.thumb_url ? (
                            <img src={v.thumb_url} alt="" className="w-full h-full object-cover" />
                          ) : (
                            <Video size={20} className="text-[var(--text-muted)]" />
                          )}
                          <button
                            onClick={(e) => {
                              e.stopPropagation();
                              void handleDeleteAsset(v);
                            }}
                            className="opacity-0 group-hover:opacity-100 absolute top-1 right-1 p-1 rounded bg-black/70 text-rose-300 cursor-pointer"
                          >
                            <Trash2 size={10} />
                          </button>
                        </div>
                      ))}
                    </div>
                  )}
                </div>
              )}

              {/* WebGL2 Shader Panel */}
              {appearance.bg_type === 'shader' && (
                <div className="space-y-3">
                  <div className="grid grid-cols-2 gap-2">
                    {SHADER_PRESETS.map((sp) => (
                      <button
                        key={sp.id}
                        onClick={() => void commitPatch({ bg_preset: sp.id })}
                        className={`p-2.5 rounded-xl border text-left cursor-pointer ${
                          appearance.bg_preset === sp.id
                            ? 'bg-[var(--accent-soft)]'
                            : 'border-[var(--card-border)] bg-[var(--surface-pill)]'
                        }`}
                        style={appearance.bg_preset === sp.id ? { borderColor: 'var(--accent)' } : undefined}
                      >
                        <div className="font-medium">{sp.name}</div>
                        <div className="text-[10px] text-[var(--text-muted)] mt-0.5">{sp.desc}</div>
                      </button>
                    ))}
                  </div>

                  {appearance.custom_shader?.trim() && (
                    <button
                      onClick={() => void commitPatch({ bg_preset: 'custom' })}
                      className={`w-full py-2 rounded-xl border text-center font-medium cursor-pointer ${
                        appearance.bg_preset === 'custom'
                          ? 'bg-[var(--accent-soft)]'
                          : 'border-[var(--card-border)] bg-[var(--surface-pill)]'
                      }`}
                      style={appearance.bg_preset === 'custom' ? { borderColor: 'var(--accent)' } : undefined}
                    >
                      使用自定义 GLSL Shader
                    </button>
                  )}

                  <div>
                    <div className="mb-1.5 text-[var(--text-secondary)]">着色器调色板</div>
                    <div className="flex items-center gap-3">
                      {[0, 1, 2].map((idx) => {
                        const col =
                          appearance.shader_colors?.[idx] ||
                          ['#38bdf8', '#6366f1', '#10b981'][idx];
                        return (
                          <label key={idx} className="flex items-center gap-1.5 cursor-pointer">
                            <input
                              type="color"
                              value={col}
                              onChange={(e) => {
                                const next = [...(appearance.shader_colors || ['#38bdf8', '#6366f1', '#10b981'])];
                                next[idx] = e.target.value;
                                updateLocal({ shader_colors: next });
                              }}
                              onBlur={() => void saveAppearance(appearance)}
                              className="w-7 h-7 rounded cursor-pointer bg-transparent border-0"
                            />
                            <span className="text-[11px] text-[var(--text-muted)]">色 {idx + 1}</span>
                          </label>
                        );
                      })}
                    </div>
                  </div>

                  <SliderRow
                    label="动画流速"
                    valueText={`${(appearance.shader_speed || 1).toFixed(1)}x`}
                    min={0.2}
                    max={2.5}
                    step={0.1}
                    value={appearance.shader_speed || 1}
                    onChange={(v) => updateLocal({ shader_speed: v })}
                    onCommit={() => void saveAppearance(appearance)}
                  />
                </div>
              )}

              {/* Gradient Presets */}
              {(appearance.bg_type === 'gradient' ||
                (appearance.bg_type === 'skin' && appearance.skin === 'liquid-glass')) && (
                <div className="grid grid-cols-2 gap-2">
                  {GRADIENT_PRESETS.map((p) => (
                    <button
                      key={p.id}
                      onClick={() => void commitPatch({ bg_preset: p.id })}
                      className={`flex items-center gap-2 px-2.5 py-2 rounded-xl border text-left transition cursor-pointer ${
                        appearance.bg_preset === p.id
                          ? 'bg-[var(--accent-soft)]'
                          : 'border-[var(--card-border)] bg-[var(--surface-pill)]'
                      }`}
                      style={appearance.bg_preset === p.id ? { borderColor: 'var(--accent)' } : undefined}
                    >
                      <span className={`w-3.5 h-3.5 rounded-full bg-gradient-to-tr ${p.dot} shrink-0`} />
                      <span className="truncate">{p.name}</span>
                    </button>
                  ))}
                </div>
              )}

              <label className="flex items-center justify-between pt-2 border-t border-[var(--card-border)] cursor-pointer">
                <span className="text-[var(--text-secondary)]">省电模式（暂停视频与动态着色器）</span>
                <input
                  type="checkbox"
                  checked={appearance.power_saver}
                  onChange={(e) => void commitPatch({ power_saver: e.target.checked })}
                  className="w-4 h-4"
                  style={{ accentColor: 'var(--accent)' }}
                />
              </label>
            </>
          )}

          {tab === 'ambient' && (
            <>
              <div className="space-y-2.5">
                <label className="flex items-center justify-between p-3 rounded-xl bg-[var(--surface-pill)] border border-[var(--card-border)] cursor-pointer">
                  <div>
                    <div className="font-medium">昼夜色调联动</div>
                    <div className="text-[10px] text-[var(--text-muted)]">
                      当前时段：{dayPhase}（系数 {(daylightFactor * 100).toFixed(0)}%）
                    </div>
                  </div>
                  <input
                    type="checkbox"
                    checked={appearance.ambient_day_night}
                    onChange={(e) => void commitPatch({ ambient_day_night: e.target.checked })}
                    className="w-4 h-4"
                    style={{ accentColor: 'var(--accent)' }}
                  />
                </label>

                <label className="flex items-center justify-between p-3 rounded-xl bg-[var(--surface-pill)] border border-[var(--card-border)] cursor-pointer">
                  <div>
                    <div className="font-medium">实时天气粒子氛围</div>
                    <div className="text-[10px] text-[var(--text-muted)]">
                      Open-Meteo 气象代理（雨 / 雪 / 云 / 晴，离线自动回退）
                    </div>
                  </div>
                  <input
                    type="checkbox"
                    checked={appearance.ambient_weather}
                    onChange={(e) => {
                      const v = e.target.checked;
                      void commitPatch({ ambient_weather: v });
                      if (v) void fetchWeather();
                    }}
                    className="w-4 h-4"
                    style={{ accentColor: 'var(--accent)' }}
                  />
                </label>

                <label className="flex items-center justify-between p-3 rounded-xl bg-[var(--surface-pill)] border border-[var(--card-border)] cursor-pointer">
                  <div>
                    <div className="font-medium">顶栏显示迷你时钟与天气</div>
                    <div className="text-[10px] text-[var(--text-muted)]">也可添加专门的时钟天气 Bento 微件</div>
                  </div>
                  <input
                    type="checkbox"
                    checked={appearance.show_clock_weather}
                    onChange={(e) => {
                      const v = e.target.checked;
                      void commitPatch({ show_clock_weather: v });
                      if (v) void fetchWeather();
                    }}
                    className="w-4 h-4"
                    style={{ accentColor: 'var(--accent)' }}
                  />
                </label>
              </div>

              {/* City Search & Coordinates */}
              <div className="space-y-2.5 pt-2 border-t border-[var(--card-border)]">
                <div className="font-medium text-[var(--text-secondary)]">气象城市与坐标</div>
                <div className="flex gap-2">
                  <input
                    value={cityQuery}
                    onChange={(e) => setCityQuery(e.target.value)}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter') void handleCitySearch();
                    }}
                    placeholder="搜索城市名（如 上海 / Tokyo）"
                    className="flex-1 px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                  />
                  <button
                    onClick={() => void handleCitySearch()}
                    disabled={searchingCity}
                    className="px-3 py-2 rounded-xl bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] border border-[var(--card-border)] flex items-center gap-1 cursor-pointer"
                  >
                    <Search size={13} />
                    <span>查找</span>
                  </button>
                </div>

                {cityResults.length > 0 && (
                  <div className="rounded-xl border border-[var(--card-border)] bg-[var(--input-bg)] divide-y divide-[var(--card-border)]">
                    {cityResults.map((c, idx) => (
                      <button
                        key={`${c.name}-${idx}`}
                        onClick={() => void handleApplyCity(c)}
                        className="w-full px-3 py-2 text-left hover:bg-[var(--surface-pill)] flex items-center justify-between cursor-pointer"
                      >
                        <span>
                          {c.name}
                          {c.admin1 ? ` · ${c.admin1}` : ''}
                          {c.country ? ` (${c.country})` : ''}
                        </span>
                        <span className="text-[10px] text-[var(--text-muted)] tabular-nums">
                          {c.latitude.toFixed(2)}, {c.longitude.toFixed(2)}
                        </span>
                      </button>
                    ))}
                  </div>
                )}

                <div className="p-3 rounded-xl bg-[var(--surface-pill)] border border-[var(--card-border)] flex items-center justify-between">
                  <div className="flex items-center gap-2">
                    <MapPin size={14} style={{ color: 'var(--accent)' }} />
                    <div>
                      <div className="font-medium">{appearance.weather_city || '未命名坐标'}</div>
                      <div className="text-[10px] text-[var(--text-muted)] tabular-nums">
                        {appearance.weather_lat?.toFixed(2)}, {appearance.weather_lon?.toFixed(2)}
                      </div>
                    </div>
                  </div>
                  <div className="text-right">
                    {weather?.available ? (
                      <>
                        <div className="font-semibold tabular-nums">{weather.temp_c.toFixed(1)}°C</div>
                        <div className="text-[10px] text-[var(--text-secondary)]">
                          {weather.label} · 湿度 {weather.humidity}%
                        </div>
                      </>
                    ) : (
                      <button
                        onClick={() => void fetchWeather()}
                        className="text-sky-400 hover:underline cursor-pointer"
                      >
                        拉取实时天气
                      </button>
                    )}
                  </div>
                </div>
              </div>
            </>
          )}

          {tab === 'advanced' && (
            <>
              <GuestModeSection />

              <div className="p-3 rounded-xl bg-amber-500/12 border border-amber-400/30 text-amber-200 text-[11px]">
                安全提示：若自定义 CSS 误遮挡或锁死界面，访问 <code>/?safe=1</code> 即可跳过全部自定义样式并一键恢复。
              </div>

              <div>
                <div className="flex items-center justify-between mb-1.5">
                  <span className="font-medium text-[var(--text-secondary)]">自定义 CSS 注入</span>
                  <button
                    onClick={() => setCssDraft('')}
                    className="text-[11px] text-[var(--text-muted)] hover:text-rose-300 cursor-pointer"
                  >
                    清空
                  </button>
                </div>
                <textarea
                  rows={5}
                  value={cssDraft}
                  onChange={(e) => setCssDraft(e.target.value)}
                  placeholder="/* 例：.glass-panel { border-radius: 24px; } */"
                  className="w-full p-3 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)] font-mono text-[11px] leading-relaxed focus:outline-none focus:border-sky-400"
                />
              </div>

              <div>
                <div className="flex items-center justify-between mb-1.5">
                  <span className="font-medium text-[var(--text-secondary)]">自定义 GLSL Shader</span>
                  <div className="flex items-center gap-2">
                    <button
                      onClick={() => {
                        setShaderDraft(CUSTOM_SHADER_TEMPLATE);
                        setShaderCompileMsg(null);
                      }}
                      className="text-[11px] text-sky-400 hover:underline flex items-center gap-0.5 cursor-pointer"
                    >
                      <Plus size={11} />
                      插入示例模板
                    </button>
                    <button
                      onClick={handleValidateShader}
                      className="px-2 py-0.5 rounded-lg bg-[var(--surface-pill)] border border-[var(--card-border)] hover:bg-[var(--surface-pill-hover)] cursor-pointer"
                    >
                      编译校验
                    </button>
                  </div>
                </div>
                <textarea
                  rows={7}
                  value={shaderDraft}
                  onChange={(e) => {
                    setShaderDraft(e.target.value);
                    setShaderCompileMsg(null);
                  }}
                  placeholder="编写 void mainImage(out vec4 fragColor, in vec2 fragCoord)..."
                  className="w-full p-3 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)] font-mono text-[11px] leading-relaxed focus:outline-none focus:border-sky-400"
                />
                {shaderCompileMsg && (
                  <div
                    className={`mt-2 px-3 py-2 rounded-xl border text-[11px] font-mono break-all ${
                      shaderCompileMsg.ok
                        ? 'bg-emerald-500/15 border-emerald-400/30 text-emerald-300'
                        : 'bg-rose-500/15 border-rose-400/30 text-rose-300'
                    }`}
                  >
                    {shaderCompileMsg.text}
                  </div>
                )}
              </div>

              <div className="flex gap-2">
                <button
                  onClick={() => void handleSaveAdvanced(false)}
                  className="flex-1 py-2 rounded-xl bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] border border-[var(--card-border)] font-medium cursor-pointer"
                >
                  保存样式
                </button>
                <button
                  onClick={() => void handleSaveAdvanced(true)}
                  className="flex-1 py-2 rounded-xl bg-sky-500 hover:bg-sky-400 text-slate-950 font-medium cursor-pointer"
                >
                  保存并启用 Shader
                </button>
              </div>
            </>
          )}

          {tab === 'backup' && (
            <>
              <div className="p-3 rounded-xl bg-[var(--surface-pill)] border border-[var(--card-border)] space-y-2.5">
                <div className="flex items-center gap-2 font-medium">
                  <FileJson size={15} style={{ color: 'var(--accent)' }} />
                  <span>纯配置快照（JSON）</span>
                </div>
                <p className="text-[11px] text-[var(--text-secondary)]">
                  导出工作区、分组、服务、主机拓扑及外观配置（不含管理员密码和节点密钥）。
                </p>
                <div className="flex items-center gap-2">
                  <a
                    href="/api/backup/json"
                    download
                    className="flex-1 py-2 rounded-xl bg-[var(--input-bg)] hover:bg-[var(--surface-pill-hover)] border border-[var(--card-border)] flex items-center justify-center gap-1.5 font-medium"
                  >
                    <Download size={13} />
                    <span>导出 JSON</span>
                  </a>
                  <label className="flex-1 py-2 rounded-xl bg-sky-500 hover:bg-sky-400 text-slate-950 flex items-center justify-center gap-1.5 font-medium cursor-pointer">
                    <Upload size={13} />
                    <span>{restoring ? '导入中...' : '导入 JSON'}</span>
                    <input
                      type="file"
                      accept="application/json,.json"
                      className="hidden"
                      disabled={restoring}
                      onChange={(e) => {
                        const f = e.target.files?.[0];
                        if (f) void handleImportJSON(f);
                        e.target.value = '';
                      }}
                    />
                  </label>
                </div>
                <div className="flex items-center gap-3 text-[11px] text-[var(--text-secondary)] pt-1">
                  <span>导入策略：</span>
                  <label className="flex items-center gap-1 cursor-pointer">
                    <input
                      type="radio"
                      name="jsonMode"
                      checked={jsonMode === 'replace'}
                      onChange={() => setJsonMode('replace')}
                    />
                    <span>覆盖替换</span>
                  </label>
                  <label className="flex items-center gap-1 cursor-pointer">
                    <input
                      type="radio"
                      name="jsonMode"
                      checked={jsonMode === 'merge'}
                      onChange={() => setJsonMode('merge')}
                    />
                    <span>合并保留现有</span>
                  </label>
                </div>
              </div>

              <div className="p-3 rounded-xl bg-[var(--surface-pill)] border border-[var(--card-border)] space-y-2.5">
                <div className="flex items-center gap-2 font-medium">
                  <Archive size={15} className="text-emerald-400" />
                  <span>全量一致性迁移包（ZIP）</span>
                </div>
                <p className="text-[11px] text-[var(--text-secondary)]">
                  使用 SQLite 在线一致性热备（VACUUM INTO）并打包全部本地图标、壁纸与视频资产，附带 SHA-256 完整性校验清单。
                </p>
                <div className="flex items-center gap-2">
                  <a
                    href="/api/backup/zip"
                    download
                    className="flex-1 py-2 rounded-xl bg-[var(--input-bg)] hover:bg-[var(--surface-pill-hover)] border border-[var(--card-border)] flex items-center justify-center gap-1.5 font-medium"
                  >
                    <Download size={13} />
                    <span>导出全量 ZIP</span>
                  </a>
                  <label className="flex-1 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-400 text-slate-950 flex items-center justify-center gap-1.5 font-medium cursor-pointer">
                    <Upload size={13} />
                    <span>{restoring ? '恢复中...' : '从 ZIP 恢复'}</span>
                    <input
                      type="file"
                      accept="application/zip,.zip"
                      className="hidden"
                      disabled={restoring}
                      onChange={(e) => {
                        const f = e.target.files?.[0];
                        if (f) void handleImportZIP(f);
                        e.target.value = '';
                      }}
                    />
                  </label>
                </div>
              </div>

              {backupMsg && (
                <div
                  className={`px-3 py-2 rounded-xl border text-[11px] ${
                    backupMsg.ok
                      ? 'bg-emerald-500/15 border-emerald-400/30 text-emerald-300'
                      : 'bg-rose-500/15 border-rose-400/30 text-rose-300'
                  }`}
                >
                  {backupMsg.text}
                </div>
              )}
            </>
          )}
        </div>
      </aside>
    </div>
  );
}

function SliderRow({
  label,
  valueText,
  min,
  max,
  step,
  value,
  onChange,
  onCommit,
}: {
  label: string;
  valueText: string;
  min: number;
  max: number;
  step: number;
  value: number;
  onChange: (v: number) => void;
  onCommit: () => void;
}) {
  return (
    <div>
      <div className="flex justify-between mb-1 text-[var(--text-secondary)]">
        <span>{label}</span>
        <span className="tabular-nums">{valueText}</span>
      </div>
      <input
        type="range"
        min={min}
        max={max}
        step={step}
        value={value}
        onChange={(e) => onChange(Number(e.target.value))}
        onMouseUp={onCommit}
        onTouchEnd={onCommit}
        className="w-full"
        style={{ accentColor: 'var(--accent)' }}
      />
    </div>
  );
}

function GuestModeSection() {
  const [enabled, setEnabled] = useState(false);
  const [title, setTitle] = useState('XM-Hub');
  const [saving, setSaving] = useState(false);
  const [savedMsg, setSavedMsg] = useState('');

  useEffect(() => {
    void api
      .getGuestSettings()
      .then((g) => {
        setEnabled(Boolean(g.enabled));
        setTitle(g.title || 'XM-Hub');
      })
      .catch(() => {});
  }, []);

  const save = async () => {
    setSaving(true);
    setSavedMsg('');
    try {
      await api.saveGuestSettings({ enabled, title: title.trim() || 'XM-Hub' });
      setSavedMsg('已保存访客模式配置');
      setTimeout(() => setSavedMsg(''), 2500);
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="p-3.5 rounded-xl bg-[var(--surface-pill)] border border-[var(--card-border)] space-y-2.5 text-xs">
      <div className="flex items-center justify-between">
        <div>
          <div className="font-medium">访客只读模式 (Guest Mode)</div>
          <div className="text-[11px] text-[var(--text-secondary)]">
            开启后未登录访客可查看标记为“公开”的外网服务入口
          </div>
        </div>
        <input
          type="checkbox"
          checked={enabled}
          onChange={(e) => setEnabled(e.target.checked)}
          className="h-4 w-4 accent-[var(--accent)]"
        />
      </div>
      <div className="flex items-center gap-2">
        <input
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          placeholder="访客页面标题 (如 XM-Hub)"
          className="flex-1 px-2.5 py-1.5 rounded-lg bg-[var(--input-bg)] border border-[var(--card-border)]"
        />
        <button
          type="button"
          onClick={() => void save()}
          disabled={saving}
          className="px-3 py-1.5 rounded-lg bg-[var(--accent)] text-white font-medium cursor-pointer"
        >
          {saving ? '保存中' : '保存'}
        </button>
      </div>
      {savedMsg && <div className="text-[11px] text-emerald-400">{savedMsg}</div>}
    </div>
  );
}
