package frp

// FRPEndpointConfig defines connection credentials to an frpc or frps admin API.
type FRPEndpointConfig struct {
	Enabled  bool   `json:"enabled"`
	HostID   string `json:"host_id"`
	URL      string `json:"url"`
	Username string `json:"username"`
	Password string `json:"password,omitempty"`
}

// PublicFRPEndpointConfig omits plaintext password while reporting whether one is configured.
type PublicFRPEndpointConfig struct {
	Enabled     bool   `json:"enabled"`
	HostID      string `json:"host_id"`
	URL         string `json:"url"`
	Username    string `json:"username"`
	HasPassword bool   `json:"has_password"`
}

// FRPEndpointUpdate is the write payload accepted from the UI settings form.
type FRPEndpointUpdate struct {
	Enabled       bool   `json:"enabled"`
	HostID        string `json:"host_id"`
	URL           string `json:"url"`
	Username      string `json:"username"`
	Password      string `json:"password,omitempty"`
	ClearPassword bool   `json:"clear_password,omitempty"`
}

// FRPConfig is stored under settings["frp_config"] (with passwords encrypted via AES-256-GCM).
type FRPConfig struct {
	Enabled             bool              `json:"enabled"`
	FRPC                FRPEndpointConfig `json:"frpc"`
	FRPS                FRPEndpointConfig `json:"frps"`
	ProtectedProxies    []string          `json:"protected_proxies"`
	DefaultDomainSuffix string            `json:"default_domain_suffix"`
	PublicHost          string            `json:"public_host"`
}

// PublicFRPConfig is safe to return to the frontend UI.
type PublicFRPConfig struct {
	Enabled             bool                    `json:"enabled"`
	FRPC                PublicFRPEndpointConfig `json:"frpc"`
	FRPS                PublicFRPEndpointConfig `json:"frps"`
	ProtectedProxies    []string                `json:"protected_proxies"`
	DefaultDomainSuffix string                  `json:"default_domain_suffix"`
	PublicHost          string                  `json:"public_host"`
}

// FRPConfigUpdate represents the settings update body from the UI.
type FRPConfigUpdate struct {
	Enabled             bool              `json:"enabled"`
	FRPC                FRPEndpointUpdate `json:"frpc"`
	FRPS                FRPEndpointUpdate `json:"frps"`
	ProtectedProxies    []string          `json:"protected_proxies"`
	DefaultDomainSuffix string            `json:"default_domain_suffix"`
	PublicHost          string            `json:"public_host"`
}

type FRPSServerInfo struct {
	Version           string         `json:"version"`
	BindPort          int            `json:"bind_port"`
	VhostHTTPPort     int            `json:"vhost_http_port"`
	VhostHTTPSPort    int            `json:"vhost_https_port"`
	TotalTrafficIn    int64          `json:"total_traffic_in"`
	TotalTrafficOut   int64          `json:"total_traffic_out"`
	TodayTrafficIn    int64          `json:"today_traffic_in"`
	TodayTrafficOut   int64          `json:"today_traffic_out"`
	CurConns          int64          `json:"cur_conns"`
	ClientCounts      int64          `json:"client_counts"`
	MaxPoolCount      int            `json:"max_pool_count"`
	MaxPortsPerClient int            `json:"max_ports_per_client"`
	ProxyTypeCount    map[string]int `json:"proxy_type_count"`
}

type FRPSClientInfo struct {
	ClientID         string `json:"client_id"`
	RunID            string `json:"run_id,omitempty"`
	User             string `json:"user,omitempty"`
	Hostname         string `json:"hostname,omitempty"`
	ClientIP         string `json:"client_ip,omitempty"`
	Version          string `json:"version,omitempty"`
	WireProtocol     string `json:"wire_protocol,omitempty"`
	Online           bool   `json:"online"`
	FirstConnectedAt int64  `json:"first_connected_at,omitempty"`
	LastConnectedAt  int64  `json:"last_connected_at,omitempty"`
}

type TunnelItem struct {
	Name               string   `json:"name"`
	Type               string   `json:"type"`
	Source             string   `json:"source"`
	Editable           bool     `json:"editable"`
	Protected          bool     `json:"protected"`
	Status             string   `json:"status"`
	Err                string   `json:"err,omitempty"`
	LocalIP            string   `json:"local_ip"`
	LocalPort          int      `json:"local_port"`
	RemotePort         int      `json:"remote_port,omitempty"`
	CustomDomains      []string `json:"custom_domains,omitempty"`
	Subdomain          string   `json:"subdomain,omitempty"`
	BandwidthLimit     string   `json:"bandwidth_limit,omitempty"`
	BandwidthLimitMode string   `json:"bandwidth_limit_mode,omitempty"`
	LoadBalancerGroup  string   `json:"load_balancer_group,omitempty"`
	HealthCheckType    string   `json:"health_check_type,omitempty"`
	HostHeaderRewrite  string   `json:"host_header_rewrite,omitempty"`
	Plugin             string   `json:"plugin,omitempty"`
	RemoteAddr         string   `json:"remote_addr,omitempty"`
	ClientID           string   `json:"client_id,omitempty"`
	ClientHostname     string   `json:"client_hostname,omitempty"`
	ClientIP           string   `json:"client_ip,omitempty"`
	TodayTrafficIn     int64    `json:"today_traffic_in"`
	TodayTrafficOut    int64    `json:"today_traffic_out"`
	CurConns           int64    `json:"cur_conns"`
	LastStartTime      string   `json:"last_start_time,omitempty"`
	LastCloseTime      string   `json:"last_close_time,omitempty"`
	MatchedServiceID   string   `json:"matched_service_id,omitempty"`
	MatchedServiceName string   `json:"matched_service_name,omitempty"`
}

type OverviewResponse struct {
	Configured          bool             `json:"configured"`
	FRPCOk              bool             `json:"frpc_ok"`
	FRPCError           string           `json:"frpc_error,omitempty"`
	FRPSOk              bool             `json:"frps_ok"`
	FRPSError           string           `json:"frps_error,omitempty"`
	FRPCHostID          string           `json:"frpc_host_id,omitempty"`
	FRPSHostID          string           `json:"frps_host_id,omitempty"`
	ServerInfo          *FRPSServerInfo  `json:"server_info,omitempty"`
	Clients             []FRPSClientInfo `json:"clients"`
	Tunnels             []TunnelItem     `json:"tunnels"`
	DefaultDomainSuffix string           `json:"default_domain_suffix"`
	PublicHost          string           `json:"public_host"`
	UpdatedAt           int64            `json:"updated_at"`
}

type ProxyInput struct {
	Name           string   `json:"name"`
	Type           string   `json:"type"`
	LocalIP        string   `json:"local_ip"`
	LocalPort      int      `json:"local_port"`
	RemotePort     int      `json:"remote_port,omitempty"`
	CustomDomains  []string `json:"custom_domains,omitempty"`
	BandwidthLimit string   `json:"bandwidth_limit,omitempty"`
	SyncServiceID  string   `json:"sync_service_id,omitempty"`
}

type TrafficResponse struct {
	Name       string  `json:"name"`
	TrafficIn  []int64 `json:"traffic_in"`
	TrafficOut []int64 `json:"traffic_out"`
}

type SnapshotInfo struct {
	Filename   string `json:"filename"`
	CreatedAt  string `json:"created_at"`
	ProxyCount int    `json:"proxy_count"`
	SizeBytes  int64  `json:"size_bytes"`
}

type RestoreResult struct {
	Restored int      `json:"restored"`
	Skipped  int      `json:"skipped"`
	Failed   []string `json:"failed"`
}

type TestResult struct {
	FRPCOk      bool   `json:"frpc_ok"`
	FRPCMessage string `json:"frpc_message"`
	FRPCCount   int    `json:"frpc_count"`
	FRPSOk      bool   `json:"frps_ok"`
	FRPSMessage string `json:"frps_message"`
	FRPSVersion string `json:"frps_version,omitempty"`
}
