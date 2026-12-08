package notify

type FeishuConfig struct {
	Enabled    bool   `json:"enabled"`
	WebhookURL string `json:"webhook_url,omitempty"`
	Secret     string `json:"secret,omitempty"`
}

type WeComConfig struct {
	Enabled    bool   `json:"enabled"`
	WebhookURL string `json:"webhook_url,omitempty"`
}

type BarkConfig struct {
	Enabled   bool   `json:"enabled"`
	ServerURL string `json:"server_url,omitempty"` // e.g. https://api.day.app/<device_key>
}

type TelegramConfig struct {
	Enabled  bool   `json:"enabled"`
	BotToken string `json:"bot_token,omitempty"`
	ChatID   string `json:"chat_id,omitempty"`
}

type WebhookConfig struct {
	Enabled bool   `json:"enabled"`
	URL     string `json:"url,omitempty"`
}

type AlertChannels struct {
	Feishu   FeishuConfig   `json:"feishu"`
	WeCom    WeComConfig    `json:"wecom"`
	Bark     BarkConfig     `json:"bark"`
	Telegram TelegramConfig `json:"telegram"`
	Webhook  WebhookConfig  `json:"webhook"`
}

type AlertConfig struct {
	Enabled            bool          `json:"enabled"`
	CooldownMinutes    int           `json:"cooldown_minutes"`
	HostOfflineEnabled bool          `json:"host_offline_enabled"`
	CPUThreshold       float64       `json:"cpu_threshold"`
	MemThreshold       float64       `json:"mem_threshold"`
	DiskThreshold      float64       `json:"disk_threshold"`
	ServiceFailCount   int           `json:"service_fail_count"`
	CertWarnDays       int           `json:"cert_warn_days"`
	FRPOfflineEnabled  bool          `json:"frp_offline_enabled"`
	Channels           AlertChannels `json:"channels"`
}

type PublicAlertChannels struct {
	Feishu struct {
		Enabled       bool `json:"enabled"`
		HasWebhookURL bool `json:"has_webhook_url"`
		HasSecret     bool `json:"has_secret"`
	} `json:"feishu"`
	WeCom struct {
		Enabled       bool `json:"enabled"`
		HasWebhookURL bool `json:"has_webhook_url"`
	} `json:"wecom"`
	Bark struct {
		Enabled      bool `json:"enabled"`
		HasServerURL bool `json:"has_server_url"`
	} `json:"bark"`
	Telegram struct {
		Enabled     bool   `json:"enabled"`
		HasBotToken bool   `json:"has_bot_token"`
		ChatID      string `json:"chat_id"`
	} `json:"telegram"`
	Webhook struct {
		Enabled bool `json:"enabled"`
		HasURL  bool `json:"has_url"`
	} `json:"webhook"`
}

type PublicAlertConfig struct {
	Enabled            bool                `json:"enabled"`
	CooldownMinutes    int                 `json:"cooldown_minutes"`
	HostOfflineEnabled bool                `json:"host_offline_enabled"`
	CPUThreshold       float64             `json:"cpu_threshold"`
	MemThreshold       float64             `json:"mem_threshold"`
	DiskThreshold      float64             `json:"disk_threshold"`
	ServiceFailCount   int                 `json:"service_fail_count"`
	CertWarnDays       int                 `json:"cert_warn_days"`
	FRPOfflineEnabled  bool                `json:"frp_offline_enabled"`
	Channels           PublicAlertChannels `json:"channels"`
}

type AlertConfigUpdate struct {
	Enabled            bool    `json:"enabled"`
	CooldownMinutes    int     `json:"cooldown_minutes"`
	HostOfflineEnabled bool    `json:"host_offline_enabled"`
	CPUThreshold       float64 `json:"cpu_threshold"`
	MemThreshold       float64 `json:"mem_threshold"`
	DiskThreshold      float64 `json:"disk_threshold"`
	ServiceFailCount   int     `json:"service_fail_count"`
	CertWarnDays       int     `json:"cert_warn_days"`
	FRPOfflineEnabled  bool    `json:"frp_offline_enabled"`
	Channels           struct {
		Feishu struct {
			Enabled    bool   `json:"enabled"`
			WebhookURL string `json:"webhook_url,omitempty"`
			Secret     string `json:"secret,omitempty"`
			Clear      bool   `json:"clear,omitempty"`
		} `json:"feishu"`
		WeCom struct {
			Enabled    bool   `json:"enabled"`
			WebhookURL string `json:"webhook_url,omitempty"`
			Clear      bool   `json:"clear,omitempty"`
		} `json:"wecom"`
		Bark struct {
			Enabled   bool   `json:"enabled"`
			ServerURL string `json:"server_url,omitempty"`
			Clear     bool   `json:"clear,omitempty"`
		} `json:"bark"`
		Telegram struct {
			Enabled  bool   `json:"enabled"`
			BotToken string `json:"bot_token,omitempty"`
			ChatID   string `json:"chat_id"`
			Clear    bool   `json:"clear,omitempty"`
		} `json:"telegram"`
		Webhook struct {
			Enabled bool   `json:"enabled"`
			URL     string `json:"url,omitempty"`
			Clear   bool   `json:"clear,omitempty"`
		} `json:"webhook"`
	} `json:"channels"`
}

type ChannelSendResult struct {
	Channel string `json:"channel"`
	OK      bool   `json:"ok"`
	Error   string `json:"error,omitempty"`
}

func DefaultAlertConfig() AlertConfig {
	return AlertConfig{
		Enabled:            false,
		CooldownMinutes:    30,
		HostOfflineEnabled: true,
		CPUThreshold:       90,
		MemThreshold:       90,
		DiskThreshold:      92,
		ServiceFailCount:   3,
		CertWarnDays:       14,
		FRPOfflineEnabled:  true,
	}
}
