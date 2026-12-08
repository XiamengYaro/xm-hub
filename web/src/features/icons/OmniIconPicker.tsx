import { useEffect, useState } from 'react';
import { Download, Globe, Search, Trash2, Upload } from 'lucide-react';
import { api } from '../../api/client';
import { LUCIDE_ICON_MAP, LUCIDE_ICON_NAMES, ServiceIcon } from '../../components/ServiceIcon';
import type { AssetItem, IconLibraryItem, IconStyle, IconType } from '../../types/api';

const BG_SWATCHES = [
  'transparent',
  'rgba(56, 189, 248, 0.16)',
  'rgba(99, 102, 241, 0.18)',
  'rgba(16, 185, 129, 0.18)',
  'rgba(244, 63, 94, 0.18)',
  'rgba(245, 158, 11, 0.18)',
  'rgba(255, 255, 255, 0.12)',
];

type PickerTab = 'library' | 'upload' | 'favicon' | 'text';

interface OmniIconPickerProps {
  name: string;
  internalUrl: string;
  externalUrl: string;
  iconType: IconType;
  iconValue: string;
  iconStyle: IconStyle;
  onChange: (next: { iconType: IconType; iconValue: string; iconStyle: IconStyle }) => void;
}

export function OmniIconPicker({
  name,
  internalUrl,
  externalUrl,
  iconType,
  iconValue,
  iconStyle,
  onChange,
}: OmniIconPickerProps) {
  const initialTab: PickerTab =
    iconType === 'upload'
      ? 'upload'
      : iconType === 'favicon'
        ? 'favicon'
        : iconType === 'text'
          ? 'text'
          : 'library';

  const [tab, setTab] = useState<PickerTab>(initialTab);
  const [uploadedIcons, setUploadedIcons] = useState<AssetItem[]>([]);
  const [uploading, setUploading] = useState(false);

  const [faviconTarget, setFaviconTarget] = useState('');
  const [fetchingFavicon, setFetchingFavicon] = useState(false);

  const [libQuery, setLibQuery] = useState('');
  const [libEntries, setLibEntries] = useState<IconLibraryItem[]>([]);
  const [cachingSlug, setCachingSlug] = useState('');

  const [error, setError] = useState('');

  useEffect(() => {
    setFaviconTarget((prev) => prev || internalUrl || externalUrl || '');
  }, [internalUrl, externalUrl]);

  useEffect(() => {
    void api
      .listAssets('icon')
      .then(setUploadedIcons)
      .catch(() => {});
  }, []);

  useEffect(() => {
    let active = true;
    void api
      .searchIconLibrary(libQuery)
      .then((res) => {
        if (active) setLibEntries(res);
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  }, [libQuery]);

  const filteredLucide = LUCIDE_ICON_NAMES.filter((n) =>
    !libQuery.trim() ? true : n.toLowerCase().includes(libQuery.trim().toLowerCase())
  );

  const handleUpload = async (file: File) => {
    setError('');
    setUploading(true);
    try {
      const saved = await api.uploadAsset('icon', file);
      const list = await api.listAssets('icon');
      setUploadedIcons(list);
      onChange({ iconType: 'upload', iconValue: saved.url, iconStyle });
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setUploading(false);
    }
  };

  const handleDeleteIcon = async (id: string) => {
    await api.deleteAsset(id);
    const list = await api.listAssets('icon');
    setUploadedIcons(list);
  };

  const handleFetchFavicon = async () => {
    const target = (faviconTarget || internalUrl || externalUrl).trim();
    if (!target) {
      setError('请先填写目标服务 URL');
      return;
    }
    setError('');
    setFetchingFavicon(true);
    try {
      const saved = await api.fetchFavicon(target);
      const list = await api.listAssets('icon');
      setUploadedIcons(list);
      onChange({ iconType: 'favicon', iconValue: saved.url, iconStyle });
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setFetchingFavicon(false);
    }
  };

  const handleSelectCatalogIcon = async (entry: IconLibraryItem) => {
    setError('');
    setCachingSlug(entry.slug);
    try {
      const saved = await api.cacheLibraryIcon(entry.slug);
      const list = await api.listAssets('icon');
      setUploadedIcons(list);
      onChange({ iconType: 'library', iconValue: saved.url, iconStyle });
    } catch (err) {
      setError(`缓存图标失败：${(err as Error).message}`);
    } finally {
      setCachingSlug('');
    }
  };

  const updateStyle = (partial: Partial<IconStyle>) => {
    onChange({
      iconType,
      iconValue,
      iconStyle: { ...iconStyle, ...partial },
    });
  };

  return (
    <div className="p-3.5 rounded-xl bg-[var(--surface-pill)] border border-[var(--card-border)] space-y-3 text-xs">
      {/* Preview + 4 Tabs */}
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex items-center gap-2.5">
          <ServiceIcon
            iconType={iconType}
            iconValue={iconValue}
            iconStyle={iconStyle}
            name={name || 'XM'}
            size="md"
          />
          <div>
            <div className="font-medium">全能图标选择器</div>
            <div className="text-[10px] text-[var(--text-muted)]">全部本地化缓存，内网零跨域裂图</div>
          </div>
        </div>

        <div className="flex gap-1 flex-wrap">
          {(
            [
              ['library', '图标库'],
              ['upload', '上传图标'],
              ['favicon', '抓 Favicon'],
              ['text', '文字/Emoji'],
            ] as [PickerTab, string][]
          ).map(([id, label]) => (
            <button
              type="button"
              key={id}
              onClick={() => {
                setTab(id);
                setError('');
                if (id === 'text' && (!iconValue || LUCIDE_ICON_MAP[iconValue] || iconValue.startsWith('/'))) {
                  onChange({
                    iconType: 'text',
                    iconValue: (name || 'XM').slice(0, 2),
                    iconStyle,
                  });
                }
              }}
              className={`px-2.5 py-1 rounded-lg cursor-pointer transition ${
                tab === id
                  ? 'bg-sky-500 text-slate-950 font-medium'
                  : 'bg-[var(--input-bg)] text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
              }`}
            >
              {label}
            </button>
          ))}
        </div>
      </div>

      {error && (
        <div className="px-2.5 py-1.5 rounded-lg bg-rose-500/15 border border-rose-500/30 text-rose-300 text-[11px]">
          {error}
        </div>
      )}

      {/* Tab 1: Self-hosted Catalog + Lucide */}
      {tab === 'library' && (
        <div className="space-y-2.5">
          <div className="relative">
            <Search size={13} className="absolute left-2.5 top-1/2 -translate-y-1/2 text-[var(--text-muted)]" />
            <input
              value={libQuery}
              onChange={(e) => setLibQuery(e.target.value)}
              placeholder="搜索应用或中英文关键词（如 jellyfin / 影音 / 软路由 / docker）"
              className="w-full pl-8 pr-3 py-1.5 rounded-lg bg-[var(--input-bg)] border border-[var(--card-border)]"
            />
          </div>

          <div>
            <div className="text-[10px] text-[var(--text-muted)] mb-1">常用 NAS 应用图标（点击自动本地化缓存）</div>
            <div className="grid grid-cols-4 sm:grid-cols-6 gap-1.5 max-h-28 overflow-y-auto p-0.5">
              {libEntries.slice(0, 36).map((entry) => (
                <button
                  type="button"
                  key={entry.slug}
                  disabled={cachingSlug === entry.slug}
                  onClick={() => void handleSelectCatalogIcon(entry)}
                  className="p-1.5 rounded-lg bg-[var(--input-bg)] hover:border-sky-400/60 border border-[var(--card-border)] flex flex-col items-center gap-1 cursor-pointer disabled:opacity-50"
                  title={`${entry.name} (${entry.category})`}
                >
                  <img
                    src={entry.preview_url}
                    alt={entry.name}
                    className="w-5 h-5 object-contain"
                    loading="lazy"
                    onError={(e) => {
                      const img = e.currentTarget;
                      if (!img.dataset.fallback) {
                        img.dataset.fallback = '1';
                        img.src = `https://cdn.jsdelivr.net/gh/walkxcode/dashboard-icons/svg/${entry.slug}.svg`;
                      } else {
                        img.style.visibility = 'hidden';
                      }
                    }}
                  />
                  <span className="text-[10px] truncate w-full text-center">
                    {cachingSlug === entry.slug ? '缓存中' : entry.name}
                  </span>
                </button>
              ))}
            </div>
          </div>

          <div>
            <div className="text-[10px] text-[var(--text-muted)] mb-1">内置 Lucide 矢量图标</div>
            <div className="grid grid-cols-9 gap-1 max-h-24 overflow-y-auto p-0.5">
              {filteredLucide.map((iconName) => {
                const Comp = LUCIDE_ICON_MAP[iconName];
                const active = iconType === 'lucide' && iconValue === iconName;
                return (
                  <button
                    type="button"
                    key={iconName}
                    onClick={() => onChange({ iconType: 'lucide', iconValue: iconName, iconStyle })}
                    className={`p-1.5 rounded-lg flex items-center justify-center cursor-pointer border ${
                      active
                        ? 'border-sky-400 bg-sky-500/20 text-sky-300'
                        : 'border-transparent hover:bg-white/10 text-[var(--text-secondary)]'
                    }`}
                    title={iconName}
                  >
                    <Comp size={15} />
                  </button>
                );
              })}
            </div>
          </div>
        </div>
      )}

      {/* Tab 2: Local Upload */}
      {tab === 'upload' && (
        <div className="space-y-2.5">
          <label className="flex items-center justify-center gap-2 p-2.5 rounded-xl border border-dashed border-[var(--card-border)] bg-[var(--input-bg)] hover:border-sky-400/60 cursor-pointer">
            <Upload size={14} />
            <span>{uploading ? '清洗并上传中...' : '上传本地图标 (SVG 自动去脚本 / PNG / WebP / ICO，≤2MB)'}</span>
            <input
              type="file"
              accept=".svg,.png,.webp,.ico,.jpg,.jpeg,image/svg+xml,image/png,image/webp,image/x-icon"
              className="hidden"
              disabled={uploading}
              onChange={(e) => {
                const f = e.target.files?.[0];
                if (f) void handleUpload(f);
                e.target.value = '';
              }}
            />
          </label>

          {uploadedIcons.length > 0 && (
            <div className="grid grid-cols-7 gap-1.5 max-h-28 overflow-y-auto">
              {uploadedIcons.map((item) => {
                const active = iconValue === item.url;
                return (
                  <div
                    key={item.id}
                    onClick={() => onChange({ iconType: 'upload', iconValue: item.url, iconStyle })}
                    className={`relative group h-10 rounded-lg bg-[var(--input-bg)] border flex items-center justify-center cursor-pointer ${
                      active ? 'border-sky-400 ring-1 ring-sky-400' : 'border-[var(--card-border)]'
                    }`}
                  >
                    <img src={item.url} alt="" className="w-6 h-6 object-contain" />
                    <button
                      type="button"
                      onClick={(e) => {
                        e.stopPropagation();
                        void handleDeleteIcon(item.id);
                      }}
                      className="opacity-0 group-hover:opacity-100 absolute -top-1 -right-1 p-0.5 rounded-full bg-rose-600 text-white cursor-pointer"
                    >
                      <Trash2 size={9} />
                    </button>
                  </div>
                );
              })}
            </div>
          )}
        </div>
      )}

      {/* Tab 3: Auto Fetch Favicon */}
      {tab === 'favicon' && (
        <div className="space-y-2">
          <div className="flex gap-2">
            <div className="relative flex-1">
              <Globe size={13} className="absolute left-2.5 top-1/2 -translate-y-1/2 text-[var(--text-muted)]" />
              <input
                value={faviconTarget}
                onChange={(e) => setFaviconTarget(e.target.value)}
                placeholder="http://192.168.1.10:8096"
                className="w-full pl-8 pr-3 py-1.5 rounded-lg bg-[var(--input-bg)] border border-[var(--card-border)]"
              />
            </div>
            <button
              type="button"
              disabled={fetchingFavicon}
              onClick={() => void handleFetchFavicon()}
              className="px-3 py-1.5 rounded-lg bg-sky-500 hover:bg-sky-400 text-slate-950 font-medium flex items-center gap-1 cursor-pointer disabled:opacity-50"
            >
              <Download size={12} />
              <span>{fetchingFavicon ? '抓取中...' : '一键抓取'}</span>
            </button>
          </div>
          <p className="text-[10px] text-[var(--text-muted)]">
            由后端代理抓取目标站点最高清图标并保存至本地，内网 HTTP 站点在 HTTPS 面板下也不会被浏览器拦截。
          </p>
        </div>
      )}

      {/* Tab 4: Text / Emoji */}
      {tab === 'text' && (
        <input
          value={iconValue}
          onChange={(e) => onChange({ iconType: 'text', iconValue: e.target.value, iconStyle })}
          placeholder="输入 1~3 个字符或 Emoji（如 🎬 / NAS）"
          className="w-full px-3 py-1.5 rounded-lg bg-[var(--input-bg)] border border-[var(--card-border)]"
        />
      )}

      {/* Visual Refinement Controls */}
      <div className="pt-2.5 border-t border-[var(--card-border)] space-y-2">
        <div className="flex flex-wrap items-center justify-between gap-2">
          <div className="flex items-center gap-1.5">
            <span className="text-[var(--text-secondary)]">底色：</span>
            {BG_SWATCHES.map((swatch) => (
              <button
                type="button"
                key={swatch}
                onClick={() => updateStyle({ bg_color: swatch })}
                title={swatch === 'transparent' ? '透明去底' : swatch}
                className={`w-4 h-4 rounded-full border cursor-pointer ${
                  (iconStyle.bg_color || 'rgba(56, 189, 248, 0.16)') === swatch
                    ? 'border-[var(--text-primary)] scale-110'
                    : 'border-white/25'
                }`}
                style={{
                  background:
                    swatch === 'transparent'
                      ? 'linear-gradient(45deg, transparent 44%, #f43f5e 45%, #f43f5e 55%, transparent 56%)'
                      : swatch,
                }}
              />
            ))}
            <input
              type="color"
              value={iconStyle.bg_color?.startsWith('#') ? iconStyle.bg_color : '#38bdf8'}
              onChange={(e) => updateStyle({ bg_color: e.target.value })}
              className="w-5 h-5 rounded cursor-pointer bg-transparent border-0"
              title="自定义底色"
            />
          </div>

          <div className="flex items-center gap-1.5">
            <span className="text-[var(--text-secondary)]">深色适配：</span>
            <select
              value={iconStyle.dark_mode_filter || 'none'}
              onChange={(e) => updateStyle({ dark_mode_filter: e.target.value })}
              className="px-2 py-1 rounded-lg bg-[var(--input-bg)] border border-[var(--card-border)]"
            >
              <option value="none">默认</option>
              <option value="invert">反色 Invert</option>
              <option value="brighten">提亮 Brighten</option>
              <option value="light-badge">浅色衬底</option>
            </select>
          </div>
        </div>

        <div className="grid grid-cols-2 gap-3 text-[11px]">
          <label className="flex items-center gap-2">
            <span className="text-[var(--text-secondary)] shrink-0">圆角</span>
            <input
              type="range"
              min={0}
              max={24}
              value={iconStyle.border_radius ?? 14}
              onChange={(e) => updateStyle({ border_radius: Number(e.target.value) })}
              className="w-full"
              style={{ accentColor: 'var(--accent)' }}
            />
          </label>
          <label className="flex items-center gap-2">
            <span className="text-[var(--text-secondary)] shrink-0">内距</span>
            <input
              type="range"
              min={0}
              max={10}
              value={iconStyle.padding ?? 0}
              onChange={(e) => updateStyle({ padding: Number(e.target.value) })}
              className="w-full"
              style={{ accentColor: 'var(--accent)' }}
            />
          </label>
        </div>
      </div>
    </div>
  );
}
