package notify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"xm-hub/internal/db"
	"xm-hub/internal/model"
	"xm-hub/internal/protocol"
	"xm-hub/internal/server/frp"
)

const settingKeyAlert = "alert_config"

type HostSource interface {
	EnrichHosts(hosts []model.Host) []model.Host
}

type Engine struct {
	store  *db.Store
	hosts  HostSource
	frp    *frp.Manager
	box    *secretBox
	client *http.Client

	mu           sync.Mutex
	lastSent     map[string]time.Time
	activeAlerts map[string]bool
	svcFails     map[string]int
}

func NewEngine(dataDir string, store *db.Store, hosts HostSource, frpMgr *frp.Manager) *Engine {
	return &Engine{
		store:        store,
		hosts:        hosts,
		frp:          frpMgr,
		box:          newSecretBox(dataDir),
		client:       &http.Client{Timeout: 10 * time.Second},
		lastSent:     make(map[string]time.Time),
		activeAlerts: make(map[string]bool),
		svcFails:     make(map[string]int),
	}
}

func normalizeAlertConfig(cfg AlertConfig) AlertConfig {
	if cfg.CooldownMinutes < 1 {
		cfg.CooldownMinutes = 30
	}
	if cfg.CPUThreshold <= 0 {
		cfg.CPUThreshold = 90
	}
	if cfg.MemThreshold <= 0 {
		cfg.MemThreshold = 90
	}
	if cfg.DiskThreshold <= 0 {
		cfg.DiskThreshold = 92
	}
	if cfg.ServiceFailCount < 1 {
		cfg.ServiceFailCount = 3
	}
	if cfg.CertWarnDays < 1 {
		cfg.CertWarnDays = 14
	}
	return cfg
}

func (e *Engine) loadConfig(ctx context.Context) (AlertConfig, error) {
	raw, err := e.store.GetSetting(ctx, settingKeyAlert)
	if errors.Is(err, db.ErrNotFound) {
		return DefaultAlertConfig(), nil
	}
	if err != nil {
		return AlertConfig{}, err
	}
	var cfg AlertConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return DefaultAlertConfig(), err
	}
	cfg.Channels.Feishu.WebhookURL, _ = e.box.DecryptSecret(cfg.Channels.Feishu.WebhookURL)
	cfg.Channels.Feishu.Secret, _ = e.box.DecryptSecret(cfg.Channels.Feishu.Secret)
	cfg.Channels.WeCom.WebhookURL, _ = e.box.DecryptSecret(cfg.Channels.WeCom.WebhookURL)
	cfg.Channels.Bark.ServerURL, _ = e.box.DecryptSecret(cfg.Channels.Bark.ServerURL)
	cfg.Channels.Telegram.BotToken, _ = e.box.DecryptSecret(cfg.Channels.Telegram.BotToken)
	cfg.Channels.Webhook.URL, _ = e.box.DecryptSecret(cfg.Channels.Webhook.URL)
	return normalizeAlertConfig(cfg), nil
}

func (e *Engine) GetPublicConfig(ctx context.Context) (PublicAlertConfig, error) {
	cfg, err := e.loadConfig(ctx)
	if err != nil {
		return PublicAlertConfig{}, err
	}
	return toPublicAlertConfig(cfg), nil
}

func toPublicAlertConfig(cfg AlertConfig) PublicAlertConfig {
	out := PublicAlertConfig{
		Enabled:            cfg.Enabled,
		CooldownMinutes:    cfg.CooldownMinutes,
		HostOfflineEnabled: cfg.HostOfflineEnabled,
		CPUThreshold:       cfg.CPUThreshold,
		MemThreshold:       cfg.MemThreshold,
		DiskThreshold:      cfg.DiskThreshold,
		ServiceFailCount:   cfg.ServiceFailCount,
		CertWarnDays:       cfg.CertWarnDays,
		FRPOfflineEnabled:  cfg.FRPOfflineEnabled,
	}
	out.Channels.Feishu.Enabled = cfg.Channels.Feishu.Enabled
	out.Channels.Feishu.HasWebhookURL = cfg.Channels.Feishu.WebhookURL != ""
	out.Channels.Feishu.HasSecret = cfg.Channels.Feishu.Secret != ""
	out.Channels.WeCom.Enabled = cfg.Channels.WeCom.Enabled
	out.Channels.WeCom.HasWebhookURL = cfg.Channels.WeCom.WebhookURL != ""
	out.Channels.Bark.Enabled = cfg.Channels.Bark.Enabled
	out.Channels.Bark.HasServerURL = cfg.Channels.Bark.ServerURL != ""
	out.Channels.Telegram.Enabled = cfg.Channels.Telegram.Enabled
	out.Channels.Telegram.HasBotToken = cfg.Channels.Telegram.BotToken != ""
	out.Channels.Telegram.ChatID = cfg.Channels.Telegram.ChatID
	out.Channels.Webhook.Enabled = cfg.Channels.Webhook.Enabled
	out.Channels.Webhook.HasURL = cfg.Channels.Webhook.URL != ""
	return out
}

func mergeSecret(incoming string, clearFlag bool, existing string) string {
	if clearFlag {
		return ""
	}
	if strings.TrimSpace(incoming) != "" {
		return strings.TrimSpace(incoming)
	}
	return existing
}

func (e *Engine) mergeUpdate(ctx context.Context, upd AlertConfigUpdate) AlertConfig {
	existing, err := e.loadConfig(ctx)
	if err != nil {
		existing = DefaultAlertConfig()
	}
	next := AlertConfig{
		Enabled:            upd.Enabled,
		CooldownMinutes:    upd.CooldownMinutes,
		HostOfflineEnabled: upd.HostOfflineEnabled,
		CPUThreshold:       upd.CPUThreshold,
		MemThreshold:       upd.MemThreshold,
		DiskThreshold:      upd.DiskThreshold,
		ServiceFailCount:   upd.ServiceFailCount,
		CertWarnDays:       upd.CertWarnDays,
		FRPOfflineEnabled:  upd.FRPOfflineEnabled,
	}
	next.Channels.Feishu = FeishuConfig{
		Enabled:    upd.Channels.Feishu.Enabled,
		WebhookURL: mergeSecret(upd.Channels.Feishu.WebhookURL, upd.Channels.Feishu.Clear, existing.Channels.Feishu.WebhookURL),
		Secret:     mergeSecret(upd.Channels.Feishu.Secret, upd.Channels.Feishu.Clear, existing.Channels.Feishu.Secret),
	}
	next.Channels.WeCom = WeComConfig{
		Enabled:    upd.Channels.WeCom.Enabled,
		WebhookURL: mergeSecret(upd.Channels.WeCom.WebhookURL, upd.Channels.WeCom.Clear, existing.Channels.WeCom.WebhookURL),
	}
	next.Channels.Bark = BarkConfig{
		Enabled:   upd.Channels.Bark.Enabled,
		ServerURL: mergeSecret(upd.Channels.Bark.ServerURL, upd.Channels.Bark.Clear, existing.Channels.Bark.ServerURL),
	}
	next.Channels.Telegram = TelegramConfig{
		Enabled:  upd.Channels.Telegram.Enabled,
		BotToken: mergeSecret(upd.Channels.Telegram.BotToken, upd.Channels.Telegram.Clear, existing.Channels.Telegram.BotToken),
		ChatID:   strings.TrimSpace(upd.Channels.Telegram.ChatID),
	}
	next.Channels.Webhook = WebhookConfig{
		Enabled: upd.Channels.Webhook.Enabled,
		URL:     mergeSecret(upd.Channels.Webhook.URL, upd.Channels.Webhook.Clear, existing.Channels.Webhook.URL),
	}
	return normalizeAlertConfig(next)
}

func (e *Engine) SaveConfig(ctx context.Context, upd AlertConfigUpdate) (PublicAlertConfig, error) {
	next := e.mergeUpdate(ctx, upd)
	stored := next
	var err error
	if stored.Channels.Feishu.WebhookURL, err = e.box.EncryptSecret(next.Channels.Feishu.WebhookURL); err != nil {
		return PublicAlertConfig{}, err
	}
	if stored.Channels.Feishu.Secret, err = e.box.EncryptSecret(next.Channels.Feishu.Secret); err != nil {
		return PublicAlertConfig{}, err
	}
	if stored.Channels.WeCom.WebhookURL, err = e.box.EncryptSecret(next.Channels.WeCom.WebhookURL); err != nil {
		return PublicAlertConfig{}, err
	}
	if stored.Channels.Bark.ServerURL, err = e.box.EncryptSecret(next.Channels.Bark.ServerURL); err != nil {
		return PublicAlertConfig{}, err
	}
	if stored.Channels.Telegram.BotToken, err = e.box.EncryptSecret(next.Channels.Telegram.BotToken); err != nil {
		return PublicAlertConfig{}, err
	}
	if stored.Channels.Webhook.URL, err = e.box.EncryptSecret(next.Channels.Webhook.URL); err != nil {
		return PublicAlertConfig{}, err
	}
	b, err := json.Marshal(stored)
	if err != nil {
		return PublicAlertConfig{}, err
	}
	if err := e.store.SetSetting(ctx, settingKeyAlert, b); err != nil {
		return PublicAlertConfig{}, err
	}
	return toPublicAlertConfig(next), nil
}

func (e *Engine) Start(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(60 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				e.EvaluatePeriodic(ctx)
			}
		}
	}()
}

func (e *Engine) EvaluatePeriodic(ctx context.Context) {
	cfg, err := e.loadConfig(ctx)
	if err != nil || !cfg.Enabled {
		return
	}

	if e.hosts != nil {
		hosts, err := e.store.ListHosts(ctx)
		if err == nil {
			enriched := e.hosts.EnrichHosts(hosts)
			for _, h := range enriched {
				if h.Type == "probe_only" {
					continue
				}
				offlineKey := "host:" + h.ID + ":offline"
				if cfg.HostOfflineEnabled {
					if h.Status != "online" {
						e.trigger(ctx, cfg, offlineKey, "critical", "host",
							fmt.Sprintf("主机离线：%s", h.Name),
							fmt.Sprintf("节点 %s (%s) 已离线", h.Name, h.LanIP),
						)
					} else {
						e.recover(ctx, cfg, offlineKey, "host",
							fmt.Sprintf("主机恢复在线：%s", h.Name),
							fmt.Sprintf("节点 %s (%s) 已重新上线", h.Name, h.LanIP),
						)
					}
				}
				if h.Status == "online" && h.Metrics != nil {
					cpuKey := "host:" + h.ID + ":cpu"
					if h.Metrics.CPUPct >= cfg.CPUThreshold {
						e.trigger(ctx, cfg, cpuKey, "warn", "host",
							fmt.Sprintf("CPU 过载：%s (%.1f%%)", h.Name, h.Metrics.CPUPct),
							fmt.Sprintf("节点 %s 当前 CPU 占用 %.1f%%，超过阈值 %.0f%%", h.Name, h.Metrics.CPUPct, cfg.CPUThreshold),
						)
					} else if h.Metrics.CPUPct < cfg.CPUThreshold-5 {
						e.recover(ctx, cfg, cpuKey, "host",
							fmt.Sprintf("CPU 恢复正常：%s", h.Name),
							fmt.Sprintf("节点 %s 当前 CPU 占用 %.1f%%", h.Name, h.Metrics.CPUPct),
						)
					}

					memKey := "host:" + h.ID + ":mem"
					if h.Metrics.MemPct >= cfg.MemThreshold {
						e.trigger(ctx, cfg, memKey, "warn", "host",
							fmt.Sprintf("内存告警：%s (%.1f%%)", h.Name, h.Metrics.MemPct),
							fmt.Sprintf("节点 %s 当前内存占用 %.1f%%，超过阈值 %.0f%%", h.Name, h.Metrics.MemPct, cfg.MemThreshold),
						)
					} else if h.Metrics.MemPct < cfg.MemThreshold-5 {
						e.recover(ctx, cfg, memKey, "host",
							fmt.Sprintf("内存恢复正常：%s", h.Name),
							fmt.Sprintf("节点 %s 当前内存占用 %.1f%%", h.Name, h.Metrics.MemPct),
						)
					}

					for _, d := range h.Metrics.Disks {
						diskKey := fmt.Sprintf("host:%s:disk:%s", h.ID, d.Mount)
						if d.UsedPct >= cfg.DiskThreshold {
							e.trigger(ctx, cfg, diskKey, "warn", "host",
								fmt.Sprintf("磁盘空间不足：%s (%s %.1f%%)", h.Name, d.Mount, d.UsedPct),
								fmt.Sprintf("节点 %s 挂载点 %s 已使用 %.1f%%（阈值 %.0f%%）", h.Name, d.Mount, d.UsedPct, cfg.DiskThreshold),
							)
						} else if d.UsedPct < cfg.DiskThreshold-3 {
							e.recover(ctx, cfg, diskKey, "host",
								fmt.Sprintf("磁盘空间恢复：%s (%s)", h.Name, d.Mount),
								fmt.Sprintf("节点 %s 挂载点 %s 使用率 %.1f%%", h.Name, d.Mount, d.UsedPct),
							)
						}
					}
				}
			}
		}
	}

	if e.frp != nil && cfg.FRPOfflineEnabled {
		if ov, err := e.frp.GetOverview(ctx); err == nil && ov.Configured && ov.FRPSOk {
			for _, c := range ov.Clients {
				key := "frp:client:" + c.ClientID
				label := c.Hostname
				if label == "" {
					label = c.ClientID
				}
				if !c.Online {
					e.trigger(ctx, cfg, key, "critical", "frp",
						fmt.Sprintf("FRP 客户端离线：%s", label),
						fmt.Sprintf("FRP 客户端 %s (%s) 已断开与 frps 的连接", label, c.ClientIP),
					)
				} else {
					e.recover(ctx, cfg, key, "frp",
						fmt.Sprintf("FRP 客户端恢复在线：%s", label),
						fmt.Sprintf("FRP 客户端 %s (%s) 已重新连上 frps", label, c.ClientIP),
					)
				}
			}
		}
	}
}

func (e *Engine) EvaluateServiceProbe(svc model.Service, res protocol.ProbeResult) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cfg, err := e.loadConfig(ctx)
	if err != nil || !cfg.Enabled {
		return
	}

	probeKey := "service:" + svc.ID + ":down"
	e.mu.Lock()
	if res.Up {
		e.svcFails[svc.ID] = 0
	} else {
		e.svcFails[svc.ID]++
	}
	fails := e.svcFails[svc.ID]
	e.mu.Unlock()

	if !res.Up && fails >= cfg.ServiceFailCount {
		e.trigger(ctx, cfg, probeKey, "critical", "service",
			fmt.Sprintf("服务不可用：%s", svc.Name),
			fmt.Sprintf("服务「%s」连续 %d 次探活失败：%s", svc.Name, fails, res.Error),
		)
	} else if res.Up {
		e.recover(ctx, cfg, probeKey, "service",
			fmt.Sprintf("服务已恢复：%s", svc.Name),
			fmt.Sprintf("服务「%s」恢复正常（延迟 %d ms）", svc.Name, res.LatencyMs),
		)
	}

	if res.CertDaysLeft != nil && *res.CertDaysLeft < cfg.CertWarnDays {
		certCfg := cfg
		certCfg.CooldownMinutes = 24 * 60
		certKey := "service:" + svc.ID + ":cert"
		e.trigger(ctx, certCfg, certKey, "warn", "ssl",
			fmt.Sprintf("HTTPS 证书即将过期：%s（剩余 %d 天）", svc.Name, *res.CertDaysLeft),
			fmt.Sprintf("服务「%s」(%s) SSL 证书将在 %d 天后到期（%s）", svc.Name, svc.ExternalURL, *res.CertDaysLeft, res.CertNotAfter),
		)
	}
}

func (e *Engine) trigger(ctx context.Context, cfg AlertConfig, ruleKey, level, source, title, message string) {
	cooldown := time.Duration(cfg.CooldownMinutes) * time.Minute
	e.mu.Lock()
	last, seen := e.lastSent[ruleKey]
	if seen && time.Since(last) < cooldown {
		e.mu.Unlock()
		return
	}
	e.lastSent[ruleKey] = time.Now()
	e.activeAlerts[ruleKey] = true
	e.mu.Unlock()

	sent := e.dispatch(ctx, cfg, level, source, title, message)
	if err := e.store.InsertAlertEvent(ctx, model.AlertEvent{
		RuleKey:      ruleKey,
		Level:        level,
		Source:       source,
		Title:        title,
		Message:      message,
		SentChannels: sent,
	}); err != nil {
		log.Printf("[alerts] record event error: %v", err)
	}
}

func (e *Engine) recover(ctx context.Context, cfg AlertConfig, ruleKey, source, title, message string) {
	e.mu.Lock()
	wasActive := e.activeAlerts[ruleKey]
	if wasActive {
		delete(e.activeAlerts, ruleKey)
		delete(e.lastSent, ruleKey)
	}
	e.mu.Unlock()
	if !wasActive {
		return
	}

	sent := e.dispatch(ctx, cfg, "info", source, title, message)
	_ = e.store.InsertAlertEvent(ctx, model.AlertEvent{
		RuleKey:      ruleKey,
		Level:        "info",
		Source:       source,
		Title:        title,
		Message:      message,
		SentChannels: sent,
	})
}

func (e *Engine) dispatch(ctx context.Context, cfg AlertConfig, level, source, title, message string) []string {
	var sent []string
	if cfg.Channels.Feishu.Enabled {
		if err := sendFeishu(ctx, e.client, cfg.Channels.Feishu, title, message); err == nil {
			sent = append(sent, "feishu")
		} else {
			log.Printf("[alerts] feishu send error: %v", err)
		}
	}
	if cfg.Channels.WeCom.Enabled {
		if err := sendWeCom(ctx, e.client, cfg.Channels.WeCom, title, message); err == nil {
			sent = append(sent, "wecom")
		} else {
			log.Printf("[alerts] wecom send error: %v", err)
		}
	}
	if cfg.Channels.Bark.Enabled {
		if err := sendBark(ctx, e.client, cfg.Channels.Bark, title, message); err == nil {
			sent = append(sent, "bark")
		} else {
			log.Printf("[alerts] bark send error: %v", err)
		}
	}
	if cfg.Channels.Telegram.Enabled {
		if err := sendTelegram(ctx, e.client, cfg.Channels.Telegram, title, message); err == nil {
			sent = append(sent, "telegram")
		} else {
			log.Printf("[alerts] telegram send error: %v", err)
		}
	}
	if cfg.Channels.Webhook.Enabled {
		if err := sendWebhook(ctx, e.client, cfg.Channels.Webhook, level, source, title, message); err == nil {
			sent = append(sent, "webhook")
		} else {
			log.Printf("[alerts] webhook send error: %v", err)
		}
	}
	return sent
}

func (e *Engine) TestNotification(ctx context.Context, upd AlertConfigUpdate) []ChannelSendResult {
	cfg := e.mergeUpdate(ctx, upd)
	title := "测试告警通知"
	msg := "来自 XM-Hub 的测试通知：所有已启用渠道工作正常。"
	var results []ChannelSendResult

	if cfg.Channels.Feishu.Enabled {
		err := sendFeishu(ctx, e.client, cfg.Channels.Feishu, title, msg)
		results = append(results, toChannelResult("feishu", err))
	}
	if cfg.Channels.WeCom.Enabled {
		err := sendWeCom(ctx, e.client, cfg.Channels.WeCom, title, msg)
		results = append(results, toChannelResult("wecom", err))
	}
	if cfg.Channels.Bark.Enabled {
		err := sendBark(ctx, e.client, cfg.Channels.Bark, title, msg)
		results = append(results, toChannelResult("bark", err))
	}
	if cfg.Channels.Telegram.Enabled {
		err := sendTelegram(ctx, e.client, cfg.Channels.Telegram, title, msg)
		results = append(results, toChannelResult("telegram", err))
	}
	if cfg.Channels.Webhook.Enabled {
		err := sendWebhook(ctx, e.client, cfg.Channels.Webhook, "info", "test", title, msg)
		results = append(results, toChannelResult("webhook", err))
	}
	if results == nil {
		results = []ChannelSendResult{}
	}
	return results
}

func toChannelResult(ch string, err error) ChannelSendResult {
	if err != nil {
		return ChannelSendResult{Channel: ch, OK: false, Error: err.Error()}
	}
	return ChannelSendResult{Channel: ch, OK: true}
}
