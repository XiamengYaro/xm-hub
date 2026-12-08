package model

import (
	"encoding/json"
	"time"

	"xm-hub/internal/protocol"
)

type AdminUser struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type Session struct {
	TokenHash string    `json:"-"`
	UserID    int64     `json:"user_id"`
	UserAgent string    `json:"user_agent"`
	IPAddr    string    `json:"ip_addr"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

type Host struct {
	ID             string                `json:"id"`
	Name           string                `json:"name"`
	Type           string                `json:"type"` // local | agent | probe_only
	LanIP          string                `json:"lan_ip"`
	TokenHash      string                `json:"-"`
	Status         string                `json:"status"` // online | offline
	DockerEnabled  bool                  `json:"docker_enabled"`
	DockerReadonly bool                  `json:"docker_readonly"`
	Meta           protocol.HostMeta     `json:"meta"`
	LastSeenAt     *time.Time            `json:"last_seen_at"`
	CreatedAt      time.Time             `json:"created_at"`
	Metrics        *protocol.HostMetrics `json:"metrics,omitempty"`
	ContainersCnt  int                   `json:"containers_count"`
}

type Workspace struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Icon      string    `json:"icon"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
}

type Group struct {
	ID          string    `json:"id"`
	WorkspaceID string    `json:"workspace_id"`
	Name        string    `json:"name"`
	Collapsed   bool      `json:"collapsed"`
	SortOrder   int       `json:"sort_order"`
	CreatedAt   time.Time `json:"created_at"`
}

type IconStyle struct {
	BgColor        string `json:"bg_color,omitempty"`
	Padding        int    `json:"padding,omitempty"`
	BorderRadius   int    `json:"border_radius,omitempty"`
	DarkModeFilter string `json:"dark_mode_filter,omitempty"` // none | invert | brighten | light-badge
}

type Service struct {
	ID            string          `json:"id"`
	GroupID       string          `json:"group_id"`
	HostID        *string         `json:"host_id"`
	ContainerName *string         `json:"container_name"`
	Name          string          `json:"name"`
	Description   string          `json:"description"`
	InternalURL   string          `json:"internal_url"`
	ExternalURL   string          `json:"external_url"`
	CardSize      string          `json:"card_size"`   // 1x1 | 2x1 | 2x2
	WidgetType    string          `json:"widget_type"` // service | host_stats | clock_weather | frp_stats | notes
	WidgetConfig  json.RawMessage `json:"widget_config"`
	IconType      string          `json:"icon_type"` // upload | favicon | library | text | lucide
	IconValue     string          `json:"icon_value"`
	IconStyle     IconStyle       `json:"icon_style"`
	ProbeType     string          `json:"probe_type"` // none | http | tcp
	ProbeTarget   string          `json:"probe_target"`
	Tags          []string        `json:"tags"`
	IsPublic      bool            `json:"is_public"`
	SortOrder     int             `json:"sort_order"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

type ReorderItem struct {
	ID        string `json:"id"`
	GroupID   string `json:"group_id"`
	SortOrder int    `json:"sort_order"`
}

type Asset struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"` // icon | wallpaper | video
	SHA256    string    `json:"sha256"`
	Filename  string    `json:"filename"`
	MimeType  string    `json:"mime_type"`
	SizeBytes int64     `json:"size_bytes"`
	ThumbPath string    `json:"thumb_path,omitempty"`
	URL       string    `json:"url,omitempty"`
	ThumbURL  string    `json:"thumb_url,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type HostMetricSample struct {
	ID       int64   `json:"id"`
	HostID   string  `json:"host_id"`
	CPUPct   float64 `json:"cpu_pct"`
	MemPct   float64 `json:"mem_pct"`
	DiskPct  float64 `json:"disk_pct"`
	NetRxBps uint64  `json:"net_rx_bps"`
	NetTxBps uint64  `json:"net_tx_bps"`
	TempC    float64 `json:"temp_c"`
	TSUnix   int64   `json:"ts_unix"`
}

type ServiceProbeSample struct {
	ID           int64  `json:"id"`
	ServiceID    string `json:"service_id"`
	Up           bool   `json:"up"`
	LatencyMs    int64  `json:"latency_ms"`
	StatusCode   int    `json:"status_code"`
	CertDaysLeft *int   `json:"cert_days_left,omitempty"`
	TSUnix       int64  `json:"ts_unix"`
}

type AlertEvent struct {
	ID           int64     `json:"id"`
	RuleKey      string    `json:"rule_key"`
	Level        string    `json:"level"` // info | warn | critical
	Source       string    `json:"source"`
	Title        string    `json:"title"`
	Message      string    `json:"message"`
	SentChannels []string  `json:"sent_channels"`
	CreatedAt    time.Time `json:"created_at"`
}

type WOLDevice struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	MacAddr     string    `json:"mac_addr"`
	BroadcastIP string    `json:"broadcast_ip"`
	Port        int       `json:"port"`
	HostID      *string   `json:"host_id,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

type GuestModeSettings struct {
	Enabled bool   `json:"enabled"`
	Title   string `json:"title"`
}

type AppearanceSettings struct {
	Skin               string   `json:"skin"`  // minimal-bento | pure-clean | swiss-compact | liquid-glass | cyber-ambient
	Theme              string   `json:"theme"` // dark | light | auto
	AccentColor        string   `json:"accent_color"`
	GlassBlur          int      `json:"glass_blur"`
	CardOpacity        float64  `json:"card_opacity"`
	ScrimOpacity       float64  `json:"scrim_opacity"`
	BorderRadius       string   `json:"border_radius"` // sm | md | lg | xl
	BgType             string   `json:"bg_type"`       // skin | gradient | image | slideshow | video | shader
	BgPreset           string   `json:"bg_preset"`     // mesh | aurora | starfield | waves | custom | aurora-slate | midnight-ocean | warm-dusk | emerald-mist
	BgImageURL         string   `json:"bg_image_url"`
	BgSlideshowURLs    []string `json:"bg_slideshow_urls"`
	BgSlideshowMinutes int      `json:"bg_slideshow_minutes"`
	BgVideoURL         string   `json:"bg_video_url"`
	BgVideoPosterURL   string   `json:"bg_video_poster_url"`
	ShaderColors       []string `json:"shader_colors"`
	ShaderSpeed        float64  `json:"shader_speed"`
	AmbientDayNight    bool     `json:"ambient_day_night"`
	AmbientWeather     bool     `json:"ambient_weather"`
	WeatherCity        string   `json:"weather_city"`
	WeatherLat         float64  `json:"weather_lat"`
	WeatherLon         float64  `json:"weather_lon"`
	ShowClockWeather   bool     `json:"show_clock_weather"`
	PowerSaver         bool     `json:"power_saver"`
	CustomDomainSuffix []string `json:"custom_domain_suffixes"`
	CustomCSS          string   `json:"custom_css"`
	CustomShader       string   `json:"custom_shader"`
}

func DefaultAppearanceSettings() AppearanceSettings {
	return AppearanceSettings{
		Skin:               "minimal-bento",
		Theme:              "dark",
		AccentColor:        "#3b82f6",
		GlassBlur:          20,
		CardOpacity:        0.52,
		ScrimOpacity:       0.24,
		BorderRadius:       "md",
		BgType:             "skin",
		BgPreset:           "mesh",
		BgImageURL:         "",
		BgSlideshowURLs:    []string{},
		BgSlideshowMinutes: 5,
		BgVideoURL:         "",
		BgVideoPosterURL:   "",
		ShaderColors:       []string{"#38bdf8", "#6366f1", "#10b981"},
		ShaderSpeed:        1.0,
		AmbientDayNight:    false,
		AmbientWeather:     false,
		WeatherCity:        "Beijing",
		WeatherLat:         39.9042,
		WeatherLon:         116.4074,
		ShowClockWeather:   false,
		PowerSaver:         false,
		CustomDomainSuffix: []string{".local", ".lan", ".home.arpa"},
		CustomCSS:          "",
		CustomShader:       "",
	}
}
