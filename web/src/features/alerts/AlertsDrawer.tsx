import { useCallback, useEffect, useState } from 'react';
import {
  AlertTriangle,
  Bell,
  CheckCircle2,
  History,
  RefreshCw,
  Save,
  Send,
  ShieldAlert,
  Trash2,
  X,
} from 'lucide-react';
import { api } from '../../api/client';
import { useAppStore } from '../../stores/useAppStore';
import type { AlertConfig, AlertConfigUpdate, AlertEvent } from '../../types/api';

function formatTime(iso: string) {
  try {
    return new Date(iso).toLocaleString();
  } catch {
    return iso;
  }
}

export function AlertsDrawer() {
  const open = useAppStore((s) => s.alertsDrawerOpen);
  const setOpen = useAppStore((s) => s.setAlertsDrawerOpen);

  const [tab, setTab] = useState<'rules' | 'history'>('rules');
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [testing, setTesting] = useState(false);
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);

  const [cfg, setCfg] = useState<AlertConfig | null>(null);
  const [events, setEvents] = useState<AlertEvent[]>([]);

  // Secret input fields (write-only unless cleared)
  const [feishuWebhook, setFeishuWebhook] = useState('');
  const [feishuSecret, setFeishuSecret] = useState('');
  const [clearFeishuWebhook, setClearFeishuWebhook] = useState(false);
  const [clearFeishuSecret, setClearFeishuSecret] = useState(false);

  const [wecomWebhook, setWecomWebhook] = useState('');
  const [clearWecomWebhook, setClearWecomWebhook] = useState(false);

  const [barkUrl, setBarkUrl] = useState('');
  const [clearBarkUrl, setClearBarkUrl] = useState(false);

  const [tgToken, setTgToken] = useState('');
  const [clearTgToken, setClearTgToken] = useState(false);

  const [webhookUrl, setWebhookUrl] = useState('');
  const [clearWebhookUrl, setClearWebhookUrl] = useState(false);

  const loadAll = useCallback(async () => {
    setLoading(true);
    try {
      const [c, ev] = await Promise.all([api.getAlertConfig(), api.listAlertEvents(50)]);
      setCfg(c);
      setEvents(ev || []);
      setFeishuWebhook('');
      setFeishuSecret('');
      setClearFeishuWebhook(false);
      setClearFeishuSecret(false);
      setWecomWebhook('');
      setClearWecomWebhook(false);
      setBarkUrl('');
      setClearBarkUrl(false);
      setTgToken('');
      setClearTgToken(false);
      setWebhookUrl('');
      setClearWebhookUrl(false);
    } catch (e) {
      setMsg({ ok: false, text: (e as Error).message });
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    if (open) {
      setMsg(null);
      void loadAll();
    }
  }, [open, loadAll]);

  if (!open) return null;

  const handleSave = async () => {
    if (!cfg) return;
    setSaving(true);
    setMsg(null);
    try {
      const payload: AlertConfigUpdate = {
        enabled: cfg.enabled,
        cooldown_minutes: cfg.cooldown_minutes,
        cpu_threshold: cfg.cpu_threshold,
        mem_threshold: cfg.mem_threshold,
        disk_threshold: cfg.disk_threshold,
        cert_warn_days: cfg.cert_warn_days,
        notify_service_down: cfg.notify_service_down,
        notify_host_offline: cfg.notify_host_offline,
        notify_frp_offline: cfg.notify_frp_offline,
        notify_recovery: cfg.notify_recovery,
        feishu_enabled: cfg.feishu_enabled,
        feishu_webhook: feishuWebhook.trim() || undefined,
        feishu_secret: feishuSecret.trim() || undefined,
        clear_feishu_webhook: clearFeishuWebhook,
        clear_feishu_secret: clearFeishuSecret,
        wecom_enabled: cfg.wecom_enabled,
        wecom_webhook: wecomWebhook.trim() || undefined,
        clear_wecom_webhook: clearWecomWebhook,
        bark_enabled: cfg.bark_enabled,
        bark_url: barkUrl.trim() || undefined,
        clear_bark_url: clearBarkUrl,
        telegram_enabled: cfg.telegram_enabled,
        telegram_bot_token: tgToken.trim() || undefined,
        telegram_chat_id: cfg.telegram_chat_id || '',
        clear_telegram_token: clearTgToken,
        webhook_enabled: cfg.webhook_enabled,
        webhook_url: webhookUrl.trim() || undefined,
        clear_webhook_url: clearWebhookUrl,
      };
      const saved = await api.saveAlertConfig(payload);
      setCfg(saved);
      setFeishuWebhook('');
      setFeishuSecret('');
      setWecomWebhook('');
      setBarkUrl('');
      setTgToken('');
      setWebhookUrl('');
      setMsg({ ok: true, text: '告警配置已保存' });
    } catch (e) {
      setMsg({ ok: false, text: (e as Error).message });
    } finally {
      setSaving(false);
    }
  };

  const handleTest = async () => {
    setTesting(true);
    setMsg(null);
    try {
      const res = await api.testAlert();
      if (res.ok) {
        setMsg({ ok: true, text: '测试告警已发送至所有已启用渠道' });
        const ev = await api.listAlertEvents(50);
        setEvents(ev || []);
      } else {
        setMsg({ ok: false, text: res.error || '发送失败' });
      }
    } catch (e) {
      setMsg({ ok: false, text: (e as Error).message });
    } finally {
      setTesting(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex justify-end bg-black/50 backdrop-blur-sm">
      <div className="w-full max-w-2xl h-full bg-[var(--panel-bg)] border-l border-[var(--card-border)] flex flex-col shadow-2xl">
        {/* Header */}
        <div className="flex items-center justify-between px-5 py-4 border-b border-[var(--card-border)]">
          <div className="flex items-center gap-2.5">
            <div className="w-8 h-8 rounded-xl bg-[var(--accent-soft)] flex items-center justify-center">
              <Bell size={16} style={{ color: 'var(--accent)' }} />
            </div>
            <div>
              <h2 className="text-sm font-semibold">告警通知与历史</h2>
              <p className="text-[11px] text-[var(--text-secondary)]">
                支持飞书 / 企业微信 / Bark / Telegram / Webhook
              </p>
            </div>
          </div>
          <div className="flex items-center gap-2">
            <button
              onClick={() => void loadAll()}
              className="p-2 rounded-lg hover:bg-[var(--surface-pill)] text-[var(--text-secondary)]"
              title="刷新"
            >
              <RefreshCw size={15} className={loading ? 'animate-spin' : ''} />
            </button>
            <button
              onClick={() => setOpen(false)}
              className="p-2 rounded-lg hover:bg-[var(--surface-pill)] text-[var(--text-secondary)]"
            >
              <X size={16} />
            </button>
          </div>
        </div>

        {/* Tabs */}
        <div className="flex items-center gap-1 px-5 pt-3 border-b border-[var(--card-border)]">
          <button
            onClick={() => setTab('rules')}
            className={`px-3 py-2 text-xs font-medium border-b-2 transition-colors ${
              tab === 'rules'
                ? 'border-[var(--accent)] text-[var(--text-primary)]'
                : 'border-transparent text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
            }`}
          >
            规则与渠道
          </button>
          <button
            onClick={() => setTab('history')}
            className={`px-3 py-2 text-xs font-medium border-b-2 transition-colors flex items-center gap-1.5 ${
              tab === 'history'
                ? 'border-[var(--accent)] text-[var(--text-primary)]'
                : 'border-transparent text-[var(--text-secondary)] hover:text-[var(--text-primary)]'
            }`}
          >
            <History size={13} />
            <span>告警历史 ({events.length})</span>
          </button>
        </div>

        {msg && (
          <div
            className={`mx-5 mt-3 px-3 py-2 rounded-xl text-xs flex items-center gap-2 ${
              msg.ok
                ? 'bg-emerald-500/15 text-emerald-300 border border-emerald-500/30'
                : 'bg-rose-500/15 text-rose-300 border border-rose-500/30'
            }`}
          >
            {msg.ok ? <CheckCircle2 size={14} /> : <AlertTriangle size={14} />}
            <span>{msg.text}</span>
          </div>
        )}

        <div className="flex-1 overflow-y-auto p-5 space-y-5">
          {tab === 'rules' && cfg && (
            <>
              {/* Global switch + thresholds */}
              <div className="rounded-2xl border border-[var(--card-border)] bg-[var(--surface-pill)]/40 p-4 space-y-4">
                <div className="flex items-center justify-between">
                  <div>
                    <div className="text-xs font-semibold">启用告警引擎</div>
                    <div className="text-[11px] text-[var(--text-secondary)]">
                      包含防抖冷却与故障恢复自动通知
                    </div>
                  </div>
                  <input
                    type="checkbox"
                    checked={cfg.enabled}
                    onChange={(e) => setCfg({ ...cfg, enabled: e.target.checked })}
                    className="h-4 w-4 accent-[var(--accent)]"
                  />
                </div>

                <div className="grid grid-cols-2 sm:grid-cols-3 gap-3 text-xs">
                  <label className="space-y-1">
                    <span className="text-[11px] text-[var(--text-secondary)]">冷却时间 (分钟)</span>
                    <input
                      type="number"
                      min={1}
                      max={1440}
                      value={cfg.cooldown_minutes}
                      onChange={(e) => setCfg({ ...cfg, cooldown_minutes: Number(e.target.value) || 15 })}
                      className="w-full px-2.5 py-1.5 rounded-lg bg-[var(--input-bg)] border border-[var(--card-border)]"
                    />
                  </label>
                  <label className="space-y-1">
                    <span className="text-[11px] text-[var(--text-secondary)]">CPU 阈值 (%)</span>
                    <input
                      type="number"
                      min={10}
                      max={100}
                      value={cfg.cpu_threshold}
                      onChange={(e) => setCfg({ ...cfg, cpu_threshold: Number(e.target.value) || 90 })}
                      className="w-full px-2.5 py-1.5 rounded-lg bg-[var(--input-bg)] border border-[var(--card-border)]"
                    />
                  </label>
                  <label className="space-y-1">
                    <span className="text-[11px] text-[var(--text-secondary)]">内存阈值 (%)</span>
                    <input
                      type="number"
                      min={10}
                      max={100}
                      value={cfg.mem_threshold}
                      onChange={(e) => setCfg({ ...cfg, mem_threshold: Number(e.target.value) || 90 })}
                      className="w-full px-2.5 py-1.5 rounded-lg bg-[var(--input-bg)] border border-[var(--card-border)]"
                    />
                  </label>
                  <label className="space-y-1">
                    <span className="text-[11px] text-[var(--text-secondary)]">磁盘阈值 (%)</span>
                    <input
                      type="number"
                      min={10}
                      max={100}
                      value={cfg.disk_threshold}
                      onChange={(e) => setCfg({ ...cfg, disk_threshold: Number(e.target.value) || 90 })}
                      className="w-full px-2.5 py-1.5 rounded-lg bg-[var(--input-bg)] border border-[var(--card-border)]"
                    />
                  </label>
                  <label className="space-y-1">
                    <span className="text-[11px] text-[var(--text-secondary)]">SSL 证书预警 (天)</span>
                    <input
                      type="number"
                      min={1}
                      max={90}
                      value={cfg.cert_warn_days}
                      onChange={(e) => setCfg({ ...cfg, cert_warn_days: Number(e.target.value) || 14 })}
                      className="w-full px-2.5 py-1.5 rounded-lg bg-[var(--input-bg)] border border-[var(--card-border)]"
                    />
                  </label>
                </div>

                <div className="grid grid-cols-2 gap-2 pt-1 text-xs">
                  <label className="flex items-center gap-2">
                    <input
                      type="checkbox"
                      checked={cfg.notify_service_down}
                      onChange={(e) => setCfg({ ...cfg, notify_service_down: e.target.checked })}
                    />
                    <span>服务探测异常</span>
                  </label>
                  <label className="flex items-center gap-2">
                    <input
                      type="checkbox"
                      checked={cfg.notify_host_offline}
                      onChange={(e) => setCfg({ ...cfg, notify_host_offline: e.target.checked })}
                    />
                    <span>主机离线</span>
                  </label>
                  <label className="flex items-center gap-2">
                    <input
                      type="checkbox"
                      checked={cfg.notify_frp_offline}
                      onChange={(e) => setCfg({ ...cfg, notify_frp_offline: e.target.checked })}
                    />
                    <span>FRP 隧道离线</span>
                  </label>
                  <label className="flex items-center gap-2">
                    <input
                      type="checkbox"
                      checked={cfg.notify_recovery}
                      onChange={(e) => setCfg({ ...cfg, notify_recovery: e.target.checked })}
                    />
                    <span>故障恢复通知</span>
                  </label>
                </div>
              </div>

              {/* Channels */}
              <div className="space-y-3">
                <div className="text-xs font-semibold text-[var(--text-secondary)]">通知渠道</div>

                {/* Feishu */}
                <div className="rounded-2xl border border-[var(--card-border)] p-3.5 space-y-2.5">
                  <div className="flex items-center justify-between">
                    <span className="text-xs font-semibold">飞书机器人 (Feishu)</span>
                    <input
                      type="checkbox"
                      checked={cfg.feishu_enabled}
                      onChange={(e) => setCfg({ ...cfg, feishu_enabled: e.target.checked })}
                    />
                  </div>
                  <div className="flex items-center gap-2">
                    <input
                      type="password"
                      placeholder={
                        cfg.has_feishu_webhook && !clearFeishuWebhook
                          ? `已配置: ${cfg.feishu_webhook_masked || '***'}`
                          : 'https://open.feishu.cn/open-apis/bot/v2/hook/...'
                      }
                      value={feishuWebhook}
                      onChange={(e) => {
                        setFeishuWebhook(e.target.value);
                        setClearFeishuWebhook(false);
                      }}
                      className="flex-1 px-2.5 py-1.5 rounded-lg text-xs bg-[var(--input-bg)] border border-[var(--card-border)]"
                    />
                    {cfg.has_feishu_webhook && (
                      <button
                        type="button"
                        onClick={() => {
                          setFeishuWebhook('');
                          setClearFeishuWebhook(!clearFeishuWebhook);
                        }}
                        className={`px-2 py-1.5 rounded-lg text-[11px] border ${
                          clearFeishuWebhook
                            ? 'border-rose-500 text-rose-400'
                            : 'border-[var(--card-border)] text-[var(--text-secondary)]'
                        }`}
                        title="清除已保存的 Webhook"
                      >
                        <Trash2 size={12} />
                      </button>
                    )}
                  </div>
                  <div className="flex items-center gap-2">
                    <input
                      type="password"
                      placeholder={
                        cfg.has_feishu_secret && !clearFeishuSecret
                          ? '已配置签名密钥 (留空保持不变)'
                          : '可选：签名校验密钥 (Secret)'
                      }
                      value={feishuSecret}
                      onChange={(e) => {
                        setFeishuSecret(e.target.value);
                        setClearFeishuSecret(false);
                      }}
                      className="flex-1 px-2.5 py-1.5 rounded-lg text-xs bg-[var(--input-bg)] border border-[var(--card-border)]"
                    />
                    {cfg.has_feishu_secret && (
                      <button
                        type="button"
                        onClick={() => {
                          setFeishuSecret('');
                          setClearFeishuSecret(!clearFeishuSecret);
                        }}
                        className={`px-2 py-1.5 rounded-lg text-[11px] border ${
                          clearFeishuSecret
                            ? 'border-rose-500 text-rose-400'
                            : 'border-[var(--card-border)] text-[var(--text-secondary)]'
                        }`}
                      >
                        <Trash2 size={12} />
                      </button>
                    )}
                  </div>
                </div>

                {/* WeCom */}
                <div className="rounded-2xl border border-[var(--card-border)] p-3.5 space-y-2">
                  <div className="flex items-center justify-between">
                    <span className="text-xs font-semibold">企业微信 (WeCom)</span>
                    <input
                      type="checkbox"
                      checked={cfg.wecom_enabled}
                      onChange={(e) => setCfg({ ...cfg, wecom_enabled: e.target.checked })}
                    />
                  </div>
                  <div className="flex items-center gap-2">
                    <input
                      type="password"
                      placeholder={
                        cfg.has_wecom_webhook && !clearWecomWebhook
                          ? `已配置: ${cfg.wecom_webhook_masked || '***'}`
                          : 'https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=...'
                      }
                      value={wecomWebhook}
                      onChange={(e) => {
                        setWecomWebhook(e.target.value);
                        setClearWecomWebhook(false);
                      }}
                      className="flex-1 px-2.5 py-1.5 rounded-lg text-xs bg-[var(--input-bg)] border border-[var(--card-border)]"
                    />
                    {cfg.has_wecom_webhook && (
                      <button
                        type="button"
                        onClick={() => {
                          setWecomWebhook('');
                          setClearWecomWebhook(!clearWecomWebhook);
                        }}
                        className={`px-2 py-1.5 rounded-lg text-[11px] border ${
                          clearWecomWebhook
                            ? 'border-rose-500 text-rose-400'
                            : 'border-[var(--card-border)] text-[var(--text-secondary)]'
                        }`}
                      >
                        <Trash2 size={12} />
                      </button>
                    )}
                  </div>
                </div>

                {/* Bark */}
                <div className="rounded-2xl border border-[var(--card-border)] p-3.5 space-y-2">
                  <div className="flex items-center justify-between">
                    <span className="text-xs font-semibold">Bark (iOS 推送)</span>
                    <input
                      type="checkbox"
                      checked={cfg.bark_enabled}
                      onChange={(e) => setCfg({ ...cfg, bark_enabled: e.target.checked })}
                    />
                  </div>
                  <div className="flex items-center gap-2">
                    <input
                      type="password"
                      placeholder={
                        cfg.has_bark_url && !clearBarkUrl
                          ? `已配置: ${cfg.bark_url_masked || '***'}`
                          : 'https://api.day.app/<your_key>/'
                      }
                      value={barkUrl}
                      onChange={(e) => {
                        setBarkUrl(e.target.value);
                        setClearBarkUrl(false);
                      }}
                      className="flex-1 px-2.5 py-1.5 rounded-lg text-xs bg-[var(--input-bg)] border border-[var(--card-border)]"
                    />
                    {cfg.has_bark_url && (
                      <button
                        type="button"
                        onClick={() => {
                          setBarkUrl('');
                          setClearBarkUrl(!clearBarkUrl);
                        }}
                        className={`px-2 py-1.5 rounded-lg text-[11px] border ${
                          clearBarkUrl
                            ? 'border-rose-500 text-rose-400'
                            : 'border-[var(--card-border)] text-[var(--text-secondary)]'
                        }`}
                      >
                        <Trash2 size={12} />
                      </button>
                    )}
                  </div>
                </div>

                {/* Telegram */}
                <div className="rounded-2xl border border-[var(--card-border)] p-3.5 space-y-2">
                  <div className="flex items-center justify-between">
                    <span className="text-xs font-semibold">Telegram Bot</span>
                    <input
                      type="checkbox"
                      checked={cfg.telegram_enabled}
                      onChange={(e) => setCfg({ ...cfg, telegram_enabled: e.target.checked })}
                    />
                  </div>
                  <div className="flex items-center gap-2">
                    <input
                      type="password"
                      placeholder={
                        cfg.has_telegram_token && !clearTgToken
                          ? '已配置 Bot Token (留空保持不变)'
                          : 'Bot Token (123456:ABC-...)'
                      }
                      value={tgToken}
                      onChange={(e) => {
                        setTgToken(e.target.value);
                        setClearTgToken(false);
                      }}
                      className="flex-1 px-2.5 py-1.5 rounded-lg text-xs bg-[var(--input-bg)] border border-[var(--card-border)]"
                    />
                    {cfg.has_telegram_token && (
                      <button
                        type="button"
                        onClick={() => {
                          setTgToken('');
                          setClearTgToken(!clearTgToken);
                        }}
                        className={`px-2 py-1.5 rounded-lg text-[11px] border ${
                          clearTgToken
                            ? 'border-rose-500 text-rose-400'
                            : 'border-[var(--card-border)] text-[var(--text-secondary)]'
                        }`}
                      >
                        <Trash2 size={12} />
                      </button>
                    )}
                  </div>
                  <input
                    type="text"
                    placeholder="Chat ID (如 -1001234567890)"
                    value={cfg.telegram_chat_id || ''}
                    onChange={(e) => setCfg({ ...cfg, telegram_chat_id: e.target.value })}
                    className="w-full px-2.5 py-1.5 rounded-lg text-xs bg-[var(--input-bg)] border border-[var(--card-border)]"
                  />
                </div>

                {/* Generic Webhook */}
                <div className="rounded-2xl border border-[var(--card-border)] p-3.5 space-y-2">
                  <div className="flex items-center justify-between">
                    <span className="text-xs font-semibold">通用 JSON Webhook</span>
                    <input
                      type="checkbox"
                      checked={cfg.webhook_enabled}
                      onChange={(e) => setCfg({ ...cfg, webhook_enabled: e.target.checked })}
                    />
                  </div>
                  <div className="flex items-center gap-2">
                    <input
                      type="password"
                      placeholder={
                        cfg.has_webhook_url && !clearWebhookUrl
                          ? `已配置: ${cfg.webhook_url_masked || '***'}`
                          : 'https://your-webhook.example.com/notify'
                      }
                      value={webhookUrl}
                      onChange={(e) => {
                        setWebhookUrl(e.target.value);
                        setClearWebhookUrl(false);
                      }}
                      className="flex-1 px-2.5 py-1.5 rounded-lg text-xs bg-[var(--input-bg)] border border-[var(--card-border)]"
                    />
                    {cfg.has_webhook_url && (
                      <button
                        type="button"
                        onClick={() => {
                          setWebhookUrl('');
                          setClearWebhookUrl(!clearWebhookUrl);
                        }}
                        className={`px-2 py-1.5 rounded-lg text-[11px] border ${
                          clearWebhookUrl
                            ? 'border-rose-500 text-rose-400'
                            : 'border-[var(--card-border)] text-[var(--text-secondary)]'
                        }`}
                      >
                        <Trash2 size={12} />
                      </button>
                    )}
                  </div>
                </div>
              </div>
            </>
          )}

          {tab === 'history' && (
            <div className="space-y-2.5">
              {events.length === 0 ? (
                <div className="py-12 text-center text-xs text-[var(--text-secondary)]">
                  <ShieldAlert size={28} className="mx-auto mb-2 opacity-40" />
                  暂无告警记录
                </div>
              ) : (
                events.map((ev) => (
                  <div
                    key={ev.id}
                    className="rounded-xl border border-[var(--card-border)] bg-[var(--surface-pill)]/30 p-3 space-y-1"
                  >
                    <div className="flex items-center justify-between gap-2">
                      <div className="flex items-center gap-2 min-w-0">
                        <span
                          className={`px-1.5 py-0.5 rounded text-[10px] font-medium ${
                            ev.level === 'critical'
                              ? 'bg-rose-500/20 text-rose-300'
                              : ev.level === 'warn'
                              ? 'bg-amber-500/20 text-amber-300'
                              : 'bg-emerald-500/20 text-emerald-300'
                          }`}
                        >
                          {ev.level.toUpperCase()}
                        </span>
                        <span className="text-xs font-semibold truncate">{ev.title}</span>
                      </div>
                      <span className="text-[10px] text-[var(--text-secondary)] shrink-0">
                        {formatTime(ev.created_at)}
                      </span>
                    </div>
                    <p className="text-[11px] text-[var(--text-secondary)] whitespace-pre-wrap break-all">
                      {ev.message}
                    </p>
                    {ev.sent_channels?.length > 0 && (
                      <div className="text-[10px] text-[var(--text-secondary)]">
                        已推送: {ev.sent_channels.join(', ')}
                      </div>
                    )}
                  </div>
                ))
              )}
            </div>
          )}
        </div>

        {/* Footer actions */}
        {tab === 'rules' && (
          <div className="px-5 py-3.5 border-t border-[var(--card-border)] flex items-center justify-between gap-2">
            <button
              type="button"
              onClick={() => void handleTest()}
              disabled={testing}
              className="px-3 py-2 rounded-xl border border-[var(--card-border)] hover:bg-[var(--surface-pill)] text-xs flex items-center gap-1.5"
            >
              <Send size={13} />
              <span>{testing ? '发送中...' : '发送测试告警'}</span>
            </button>
            <button
              type="button"
              onClick={() => void handleSave()}
              disabled={saving || !cfg}
              className="px-4 py-2 rounded-xl text-xs font-medium text-white flex items-center gap-1.5"
              style={{ backgroundColor: 'var(--accent)' }}
            >
              <Save size={13} />
              <span>{saving ? '保存中...' : '保存配置'}</span>
            </button>
          </div>
        )}
      </div>
    </div>
  );
}
