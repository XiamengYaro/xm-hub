import { useEffect, useState, type FormEvent } from 'react';
import { Network, X } from 'lucide-react';
import { useDashboardStore } from '../../stores/useDashboardStore';
import { useFrpStore } from '../../stores/useFrpStore';
import { useHostsStore } from '../../stores/useHostsStore';
import type { CardSize, IconStyle, IconType, ProbeType, Service, WidgetType } from '../../types/api';
import { OmniIconPicker } from '../icons/OmniIconPicker';

interface ServiceModalProps {
  open: boolean;
  onClose: () => void;
  editingService?: Service | null;
  defaultGroupId?: string;
  adoptDraft?: Partial<Service> | null;
}

export function ServiceModal({
  open,
  onClose,
  editingService,
  defaultGroupId,
  adoptDraft,
}: ServiceModalProps) {
  const groups = useDashboardStore((s) => s.groups);
  const services = useDashboardStore((s) => s.services);
  const createService = useDashboardStore((s) => s.createService);
  const updateService = useDashboardStore((s) => s.updateService);

  const hosts = useHostsStore((s) => s.hosts);
  const containersByHost = useHostsStore((s) => s.containersByHost);
  const fetchContainers = useHostsStore((s) => s.fetchContainers);
  const openFrpDrawer = useFrpStore((s) => s.openDrawer);

  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [groupId, setGroupId] = useState('');
  const [cardSize, setCardSize] = useState<CardSize>('2x1');
  const [widgetType, setWidgetType] = useState<WidgetType>('service');
  const [hostId, setHostId] = useState('');
  const [containerName, setContainerName] = useState('');
  const [internalUrl, setInternalUrl] = useState('');
  const [externalUrl, setExternalUrl] = useState('');
  const [probeType, setProbeType] = useState<ProbeType>('none');
  const [probeTarget, setProbeTarget] = useState('');
  const [iconType, setIconType] = useState<IconType>('lucide');
  const [iconValue, setIconValue] = useState('Globe');
  const [iconStyle, setIconStyle] = useState<IconStyle>({ bg_color: 'rgba(56, 189, 248, 0.16)' });
  const [tagsInput, setTagsInput] = useState('');
  const [notesContent, setNotesContent] = useState('');
  const [isPublic, setIsPublic] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!open) return;
    setError('');
    const src = editingService || adoptDraft || {};
    setName(src.name || '');
    setDescription(src.description || '');
    setGroupId(src.group_id || defaultGroupId || groups[0]?.id || '');
    setCardSize(src.card_size || '2x1');
    setWidgetType(src.widget_type || 'service');
    setHostId(
      src.host_id ||
        (typeof src.widget_config?.host_id === 'string' ? src.widget_config.host_id : '') ||
        ''
    );
    setContainerName(src.container_name || '');
    setInternalUrl(src.internal_url || '');
    setExternalUrl(src.external_url || '');
    setProbeType(src.probe_type || (src.internal_url || src.external_url ? 'http' : 'none'));
    setProbeTarget(src.probe_target || '');
    setIconType(src.icon_type || 'lucide');
    setIconValue(src.icon_value || 'Globe');
    setIconStyle(src.icon_style || { bg_color: 'rgba(56, 189, 248, 0.16)' });
    setTagsInput((src.tags || []).join(', '));
    setNotesContent(typeof src.widget_config?.content === 'string' ? src.widget_config.content : '');
    setIsPublic(Boolean(src.is_public));
  }, [open, editingService, adoptDraft, defaultGroupId, groups]);

  useEffect(() => {
    if (open && hostId && !containersByHost[hostId]) {
      void fetchContainers(hostId).catch(() => {});
    }
  }, [open, hostId, containersByHost, fetchContainers]);

  if (!open) return null;

  const hostContainers = hostId ? containersByHost[hostId]?.containers || [] : [];

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError('');
    if (!groupId || !name.trim()) {
      setError('请填写名称并选择所属分组');
      return;
    }

    const tags = tagsInput
      .split(',')
      .map((t) => t.trim())
      .filter(Boolean);

    const payload: Partial<Service> = {
      group_id: groupId,
      name: name.trim(),
      description: description.trim(),
      card_size: widgetType === 'host_stats' ? '2x2' : cardSize,
      widget_type: widgetType,
      widget_config:
        widgetType === 'host_stats'
          ? { host_id: hostId || 'local' }
          : widgetType === 'notes'
            ? { content: notesContent }
            : {},
      host_id: hostId || null,
      container_name: widgetType === 'service' && containerName ? containerName : null,
      internal_url: internalUrl.trim(),
      external_url: externalUrl.trim(),
      probe_type: widgetType === 'service' ? probeType : 'none',
      probe_target: probeTarget.trim(),
      is_public: widgetType === 'notes' || widgetType === 'frp_stats' ? false : isPublic,
      icon_type: iconType,
      icon_value: iconValue.trim() || 'Globe',
      icon_style: iconStyle,
      tags,
      sort_order: editingService
        ? editingService.sort_order
        : services.filter((s) => s.group_id === groupId).length,
    };

    setSubmitting(true);
    try {
      if (editingService) {
        await updateService(editingService.id, payload);
      } else {
        await createService(payload);
      }
      onClose();
    } catch (err) {
      setError((err as Error).message || '保存失败');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/55 backdrop-blur-sm">
      <div className="glass-surface w-full max-w-xl rounded-2xl p-6 max-h-[90vh] overflow-y-auto shadow-2xl">
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-base font-semibold">
            {editingService ? '编辑服务卡片' : adoptDraft ? '纳管容器为服务卡片' : '新建卡片'}
          </h2>
          <button
            onClick={onClose}
            className="p-1.5 rounded-lg hover:bg-[var(--surface-pill)] text-[var(--text-secondary)] cursor-pointer"
          >
            <X size={16} />
          </button>
        </div>

        {error && (
          <div className="mb-4 px-3 py-2 rounded-xl bg-rose-500/15 border border-rose-500/30 text-rose-300 text-xs">
            {error}
          </div>
        )}

        <form onSubmit={handleSubmit} className="space-y-4 text-xs">
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label className="block mb-1 text-[var(--text-secondary)]">卡片类型</label>
              <select
                value={widgetType}
                onChange={(e) => {
                  const next = e.target.value as WidgetType;
                  setWidgetType(next);
                  if (next === 'host_stats') {
                    setCardSize('2x2');
                    if (!hostId) setHostId(hosts[0]?.id || 'local');
                  }
                }}
                className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
              >
                <option value="service">服务入口卡片</option>
                <option value="host_stats">主机实时监控微件 (2x2)</option>
                <option value="clock_weather">时钟与天气微件</option>
                <option value="frp_stats">FRP 穿透概览微件</option>
                <option value="notes">运维便签微件</option>
              </select>
            </div>

            <div>
              <label className="block mb-1 text-[var(--text-secondary)]">所属分组</label>
              <select
                value={groupId}
                onChange={(e) => setGroupId(e.target.value)}
                className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
              >
                {groups.map((g) => (
                  <option key={g.id} value={g.id}>
                    {g.name}
                  </option>
                ))}
              </select>
            </div>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
            <div className="sm:col-span-2">
              <label className="block mb-1 text-[var(--text-secondary)]">名称</label>
              <input
                required
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="例如 Jellyfin / 时钟天气"
                className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
              />
            </div>

            {widgetType !== 'host_stats' && (
              <div>
                <label className="block mb-1 text-[var(--text-secondary)]">Bento 尺寸</label>
                <select
                  value={cardSize}
                  onChange={(e) => setCardSize(e.target.value as CardSize)}
                  className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                >
                  <option value="1x1">1x1 紧凑</option>
                  <option value="2x1">2x1 标准</option>
                  <option value="2x2">2x2 大卡</option>
                </select>
              </div>
            )}
          </div>

          {widgetType === 'service' && (
            <>
              <div>
                <label className="block mb-1 text-[var(--text-secondary)]">描述</label>
                <input
                  value={description}
                  onChange={(e) => setDescription(e.target.value)}
                  placeholder="家庭影音媒体中心"
                  className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                />
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <div>
                  <label className="block mb-1 text-[var(--text-secondary)]">内网地址 (LAN)</label>
                  <input
                    value={internalUrl}
                    onChange={(e) => setInternalUrl(e.target.value)}
                    placeholder="http://192.168.1.10:8096"
                    className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                  />
                </div>
                <div>
                  <div className="flex items-center justify-between mb-1">
                    <label className="text-[var(--text-secondary)]">外网地址 (WAN)</label>
                    <button
                      type="button"
                      onClick={() => {
                        let localIP = '127.0.0.1';
                        let localPort = 0;
                        try {
                          if (internalUrl.trim()) {
                            const u = new URL(internalUrl.trim());
                            if (u.port) {
                              localPort = Number(u.port);
                            } else if (u.protocol === 'https:') {
                              localPort = 443;
                            } else if (u.protocol === 'http:') {
                              localPort = 80;
                            }
                            if (u.hostname && u.hostname !== 'localhost') {
                              localIP = u.hostname;
                            }
                          }
                        } catch {
                          // fallback defaults
                        }
                        const slug = (containerName || name || 'service')
                          .toLowerCase()
                          .replace(/[^a-z0-9._-]+/g, '-')
                          .replace(/^-+|-+$/g, '')
                          .slice(0, 32);
                        onClose();
                        openFrpDrawer('tunnels', {
                          name: slug || 'service',
                          type: 'http',
                          local_ip: localIP === '10.0.0.6' ? '127.0.0.1' : localIP,
                          local_port: localPort || undefined,
                          sync_service_id: editingService?.id,
                        });
                      }}
                      className="inline-flex items-center gap-1 text-[11px] text-sky-400 hover:underline cursor-pointer"
                      title="为该服务快速创建 FRP 隧道并回填外网地址"
                    >
                      <Network size={11} />
                      <span>FRP 穿透</span>
                    </button>
                  </div>
                  <input
                    value={externalUrl}
                    onChange={(e) => setExternalUrl(e.target.value)}
                    placeholder="https://media.example.com"
                    className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                  />
                </div>
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
                <div>
                  <label className="block mb-1 text-[var(--text-secondary)]">状态探活</label>
                  <select
                    value={probeType}
                    onChange={(e) => setProbeType(e.target.value as ProbeType)}
                    className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                  >
                    <option value="none">不探测</option>
                    <option value="http">HTTP(S)</option>
                    <option value="tcp">TCP 端口</option>
                  </select>
                </div>
                <div className="sm:col-span-2">
                  <label className="block mb-1 text-[var(--text-secondary)]">
                    探测目标（留空则自动取内/外网地址）
                  </label>
                  <input
                    value={probeTarget}
                    onChange={(e) => setProbeTarget(e.target.value)}
                    placeholder="http://192.168.1.10:8096 或 192.168.1.10:8096"
                    className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                  />
                </div>
              </div>

              <OmniIconPicker
                name={name}
                internalUrl={internalUrl}
                externalUrl={externalUrl}
                iconType={iconType}
                iconValue={iconValue}
                iconStyle={iconStyle}
                onChange={(next) => {
                  setIconType(next.iconType);
                  setIconValue(next.iconValue);
                  setIconStyle(next.iconStyle);
                }}
              />
            </>
          )}

          {/* Host / Docker Container Binding */}
          {widgetType !== 'clock_weather' && (
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label className="block mb-1 text-[var(--text-secondary)]">
                {widgetType === 'host_stats' ? '监控目标主机' : '关联主机（可选）'}
              </label>
              <select
                value={hostId}
                onChange={(e) => {
                  setHostId(e.target.value);
                  setContainerName('');
                }}
                className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
              >
                {widgetType === 'service' && <option value="">不关联主机</option>}
                {hosts.map((h) => (
                  <option key={h.id} value={h.id}>
                    {h.name} ({h.lan_ip || h.type})
                  </option>
                ))}
              </select>
            </div>

            {widgetType === 'service' && (
              <div>
                <label className="block mb-1 text-[var(--text-secondary)]">关联 Docker 容器（可选）</label>
                {hostContainers.length > 0 ? (
                  <select
                    value={containerName}
                    onChange={(e) => setContainerName(e.target.value)}
                    className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                  >
                    <option value="">不绑定容器</option>
                    {hostContainers.map((c) => (
                      <option key={c.id} value={c.name}>
                        {c.name} ({c.state})
                      </option>
                    ))}
                  </select>
                ) : (
                  <input
                    value={containerName}
                    onChange={(e) => setContainerName(e.target.value)}
                    placeholder="容器名（如 jellyfin）"
                    className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
                  />
                )}
              </div>
            )}
          </div>
          )}

          <div>
            <label className="block mb-1 text-[var(--text-secondary)]">标签（逗号分隔）</label>
            <input
              value={tagsInput}
              onChange={(e) => setTagsInput(e.target.value)}
              placeholder="影音, Docker"
              className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
            />
          </div>

          {widgetType === 'notes' && (
            <div>
              <label className="block mb-1 text-[var(--text-secondary)]">便签内容</label>
              <textarea
                rows={4}
                value={notesContent}
                onChange={(e) => setNotesContent(e.target.value)}
                placeholder="记录端口分配、维护说明或日常备忘..."
                className="w-full px-3 py-2 rounded-xl bg-[var(--input-bg)] border border-[var(--card-border)]"
              />
            </div>
          )}

          {(widgetType === 'service' || widgetType === 'clock_weather') && (
            <label className="flex items-center gap-2 text-[var(--text-secondary)] cursor-pointer select-none">
              <input
                type="checkbox"
                checked={isPublic}
                onChange={(e) => setIsPublic(e.target.checked)}
                className="accent-[var(--accent)]"
              />
              <span>在访客只读模式中公开展示（仅外网入口，不暴露内网地址与主机信息）</span>
            </label>
          )}

          <div className="flex justify-end gap-2 pt-2">
            <button
              type="button"
              onClick={onClose}
              className="px-4 py-2 rounded-xl bg-[var(--surface-pill)] hover:bg-[var(--surface-pill-hover)] cursor-pointer"
            >
              取消
            </button>
            <button
              type="submit"
              disabled={submitting}
              className="px-5 py-2 rounded-xl bg-sky-500 hover:bg-sky-400 text-slate-950 font-medium cursor-pointer disabled:opacity-60"
            >
              {submitting ? '保存中...' : '保存'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
