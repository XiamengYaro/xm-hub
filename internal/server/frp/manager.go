package frp

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"xm-hub/internal/db"
	"xm-hub/internal/model"
	"xm-hub/internal/protocol"
)

const (
	settingKeyFRP    = "frp_config"
	snapshotDirName  = "frp-snapshots"
	maxSnapshotsKeep = 30
	maxRespBytes     = 2 << 20
)

var (
	ErrProtected  = errors.New("proxy is protected")
	ErrValidation = errors.New("validation failed")
	ErrNotFound   = errors.New("proxy or snapshot not found")

	proxyNameRe = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,64}$`)
	domainRe    = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]*[a-zA-Z0-9])?)+$`)
)

// HubProxy abstracts Hub.ExecuteLocalHTTP so tests and Server remain cleanly decoupled.
type HubProxy interface {
	ExecuteLocalHTTP(ctx context.Context, hostID string, req protocol.LocalHTTPReq) (protocol.LocalHTTPResp, error)
}

type Manager struct {
	dataDir    string
	serverPort string
	store      *db.Store
	hub        HubProxy
	box        *secretBox
	httpClient *http.Client
	snapMu     sync.Mutex
}

func NewManager(dataDir, serverPort string, store *db.Store, hub HubProxy) *Manager {
	return &Manager{
		dataDir:    dataDir,
		serverPort: strings.TrimSpace(serverPort),
		store:      store,
		hub:        hub,
		box:        newSecretBox(dataDir),
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

// envDefaultConfig reads optional bootstrap FRP configuration from XM_FRP* environment variables.
func envDefaultConfig() FRPConfig {
	frpcURL := strings.TrimSpace(os.Getenv("XM_FRPC_URL"))
	frpsURL := strings.TrimSpace(os.Getenv("XM_FRPS_URL"))
	frpcHost := strings.TrimSpace(os.Getenv("XM_FRPC_HOST_ID"))
	if frpcHost == "" {
		frpcHost = "local"
	}
	frpsHost := strings.TrimSpace(os.Getenv("XM_FRPS_HOST_ID"))
	if frpsHost == "" {
		frpsHost = "local"
	}

	var protected []string
	if raw := strings.TrimSpace(os.Getenv("XM_FRP_PROTECTED")); raw != "" {
		for _, part := range strings.Split(raw, ",") {
			if s := strings.TrimSpace(part); s != "" {
				protected = append(protected, s)
			}
		}
	}

	cfg := FRPConfig{
		Enabled: frpcURL != "" || frpsURL != "",
		FRPC: FRPEndpointConfig{
			Enabled:  frpcURL != "",
			HostID:   frpcHost,
			URL:      frpcURL,
			Username: strings.TrimSpace(os.Getenv("XM_FRPC_USER")),
			Password: os.Getenv("XM_FRPC_PASS"),
		},
		FRPS: FRPEndpointConfig{
			Enabled:  frpsURL != "",
			HostID:   frpsHost,
			URL:      frpsURL,
			Username: strings.TrimSpace(os.Getenv("XM_FRPS_USER")),
			Password: os.Getenv("XM_FRPS_PASS"),
		},
		ProtectedProxies:    protected,
		DefaultDomainSuffix: strings.TrimSpace(os.Getenv("XM_FRP_DOMAIN_SUFFIX")),
		PublicHost:          strings.TrimSpace(os.Getenv("XM_FRP_PUBLIC_HOST")),
	}
	return normalizeConfigDefaults(cfg)
}

func normalizeConfigDefaults(cfg FRPConfig) FRPConfig {
	if cfg.FRPC.HostID == "" {
		cfg.FRPC.HostID = "local"
	}
	if cfg.FRPS.HostID == "" {
		cfg.FRPS.HostID = "local"
	}
	cfg.FRPC.URL = strings.TrimRight(strings.TrimSpace(cfg.FRPC.URL), "/")
	cfg.FRPS.URL = strings.TrimRight(strings.TrimSpace(cfg.FRPS.URL), "/")
	cfg.FRPC.Username = strings.TrimSpace(cfg.FRPC.Username)
	cfg.FRPS.Username = strings.TrimSpace(cfg.FRPS.Username)
	cfg.DefaultDomainSuffix = strings.TrimPrefix(strings.TrimSpace(cfg.DefaultDomainSuffix), ".")
	cfg.PublicHost = strings.TrimSpace(cfg.PublicHost)
	if cfg.ProtectedProxies == nil {
		cfg.ProtectedProxies = []string{}
	}
	return cfg
}

func (m *Manager) loadConfig(ctx context.Context) (FRPConfig, error) {
	raw, err := m.store.GetSetting(ctx, settingKeyFRP)
	if errors.Is(err, db.ErrNotFound) {
		return envDefaultConfig(), nil
	}
	if err != nil {
		return FRPConfig{}, err
	}

	var cfg FRPConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return FRPConfig{}, fmt.Errorf("parse frp_config: %w", err)
	}
	cfg.FRPC.Password, err = m.box.DecryptSecret(cfg.FRPC.Password)
	if err != nil {
		return FRPConfig{}, err
	}
	cfg.FRPS.Password, err = m.box.DecryptSecret(cfg.FRPS.Password)
	if err != nil {
		return FRPConfig{}, err
	}
	return normalizeConfigDefaults(cfg), nil
}

func (m *Manager) GetPublicConfig(ctx context.Context) (PublicFRPConfig, error) {
	cfg, err := m.loadConfig(ctx)
	if err != nil {
		return PublicFRPConfig{}, err
	}
	return toPublicConfig(cfg), nil
}

func toPublicConfig(cfg FRPConfig) PublicFRPConfig {
	return PublicFRPConfig{
		Enabled: cfg.Enabled,
		FRPC: PublicFRPEndpointConfig{
			Enabled:     cfg.FRPC.Enabled,
			HostID:      cfg.FRPC.HostID,
			URL:         cfg.FRPC.URL,
			Username:    cfg.FRPC.Username,
			HasPassword: cfg.FRPC.Password != "",
		},
		FRPS: PublicFRPEndpointConfig{
			Enabled:     cfg.FRPS.Enabled,
			HostID:      cfg.FRPS.HostID,
			URL:         cfg.FRPS.URL,
			Username:    cfg.FRPS.Username,
			HasPassword: cfg.FRPS.Password != "",
		},
		ProtectedProxies:    cfg.ProtectedProxies,
		DefaultDomainSuffix: cfg.DefaultDomainSuffix,
		PublicHost:          cfg.PublicHost,
	}
}

func (m *Manager) SaveConfig(ctx context.Context, upd FRPConfigUpdate) (PublicFRPConfig, error) {
	existing, err := m.loadConfig(ctx)
	if err != nil {
		existing = envDefaultConfig()
	}

	next := FRPConfig{
		Enabled: upd.Enabled,
		FRPC: FRPEndpointConfig{
			Enabled:  upd.FRPC.Enabled,
			HostID:   upd.FRPC.HostID,
			URL:      upd.FRPC.URL,
			Username: upd.FRPC.Username,
			Password: resolveUpdatedPassword(upd.FRPC.Password, upd.FRPC.ClearPassword, existing.FRPC.Password),
		},
		FRPS: FRPEndpointConfig{
			Enabled:  upd.FRPS.Enabled,
			HostID:   upd.FRPS.HostID,
			URL:      upd.FRPS.URL,
			Username: upd.FRPS.Username,
			Password: resolveUpdatedPassword(upd.FRPS.Password, upd.FRPS.ClearPassword, existing.FRPS.Password),
		},
		ProtectedProxies:    cleanStringSlice(upd.ProtectedProxies),
		DefaultDomainSuffix: upd.DefaultDomainSuffix,
		PublicHost:          upd.PublicHost,
	}
	next = normalizeConfigDefaults(next)

	// Store encrypted copy in SQLite
	stored := next
	stored.FRPC.Password, err = m.box.EncryptSecret(next.FRPC.Password)
	if err != nil {
		return PublicFRPConfig{}, err
	}
	stored.FRPS.Password, err = m.box.EncryptSecret(next.FRPS.Password)
	if err != nil {
		return PublicFRPConfig{}, err
	}

	b, err := json.Marshal(stored)
	if err != nil {
		return PublicFRPConfig{}, err
	}
	if err := m.store.SetSetting(ctx, settingKeyFRP, b); err != nil {
		return PublicFRPConfig{}, err
	}
	return toPublicConfig(next), nil
}

func resolveUpdatedPassword(incoming string, clearFlag bool, previous string) string {
	if clearFlag {
		return ""
	}
	if incoming != "" {
		return incoming
	}
	return previous
}

func cleanStringSlice(in []string) []string {
	seen := make(map[string]bool)
	out := make([]string, 0, len(in))
	for _, s := range in {
		v := strings.TrimSpace(s)
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

func (m *Manager) mergeConfigForTest(ctx context.Context, upd FRPConfigUpdate) FRPConfig {
	existing, err := m.loadConfig(ctx)
	if err != nil {
		existing = envDefaultConfig()
	}
	return normalizeConfigDefaults(FRPConfig{
		Enabled: upd.Enabled,
		FRPC: FRPEndpointConfig{
			Enabled:  upd.FRPC.Enabled,
			HostID:   upd.FRPC.HostID,
			URL:      upd.FRPC.URL,
			Username: upd.FRPC.Username,
			Password: resolveUpdatedPassword(upd.FRPC.Password, upd.FRPC.ClearPassword, existing.FRPC.Password),
		},
		FRPS: FRPEndpointConfig{
			Enabled:  upd.FRPS.Enabled,
			HostID:   upd.FRPS.HostID,
			URL:      upd.FRPS.URL,
			Username: upd.FRPS.Username,
			Password: resolveUpdatedPassword(upd.FRPS.Password, upd.FRPS.ClearPassword, existing.FRPS.Password),
		},
		ProtectedProxies:    cleanStringSlice(upd.ProtectedProxies),
		DefaultDomainSuffix: upd.DefaultDomainSuffix,
		PublicHost:          upd.PublicHost,
	})
}

func (m *Manager) doRequest(ctx context.Context, ep FRPEndpointConfig, method, reqPath string, body []byte) (int, []byte, error) {
	if !ep.Enabled || strings.TrimSpace(ep.URL) == "" {
		return 0, nil, fmt.Errorf("endpoint is not configured")
	}
	targetURL := strings.TrimRight(ep.URL, "/") + reqPath
	headers := make(map[string]string)
	if ep.Username != "" || ep.Password != "" {
		token := base64.StdEncoding.EncodeToString([]byte(ep.Username + ":" + ep.Password))
		headers["Authorization"] = "Basic " + token
	}
	if len(body) > 0 {
		headers["Content-Type"] = "application/json"
	}

	hostID := strings.TrimSpace(ep.HostID)
	if hostID != "" && hostID != "local" {
		if m.hub == nil {
			return 0, nil, errors.New("remote hub proxy unavailable")
		}
		resp, err := m.hub.ExecuteLocalHTTP(ctx, hostID, protocol.LocalHTTPReq{
			Method:     method,
			URL:        targetURL,
			Headers:    headers,
			Body:       body,
			TimeoutSec: 10,
		})
		if err != nil {
			return 0, nil, err
		}
		if resp.Error != "" {
			return resp.StatusCode, resp.Body, errors.New(resp.Error)
		}
		return resp.StatusCode, resp.Body, nil
	}

	var reader io.Reader
	if len(body) > 0 {
		reader = bytes.NewReader(body)
	}
	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(reqCtx, method, targetURL, reader)
	if err != nil {
		return 0, nil, err
	}
	for k, v := range headers {
		httpReq.Header.Set(k, v)
	}

	resp, err := m.httpClient.Do(httpReq)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxRespBytes+1))
	if err != nil {
		return resp.StatusCode, nil, err
	}
	if len(respBody) > maxRespBytes {
		return resp.StatusCode, nil, errors.New("frp response exceeds 2 MiB limit")
	}
	return resp.StatusCode, respBody, nil
}

func extractAPIError(status int, body []byte) string {
	var parsed map[string]any
	if json.Unmarshal(body, &parsed) == nil {
		for _, k := range []string{"Msg", "msg", "error", "message"} {
			if s, ok := parsed[k].(string); ok && strings.TrimSpace(s) != "" {
				return s
			}
		}
	}
	trimmed := strings.TrimSpace(string(body))
	if trimmed != "" && len(trimmed) < 200 {
		return fmt.Sprintf("HTTP %d: %s", status, trimmed)
	}
	return fmt.Sprintf("HTTP %d", status)
}

func (m *Manager) isProtected(cfg FRPConfig, name string, localPort int) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	if strings.HasPrefix(lower, "xmhub-") || strings.HasPrefix(lower, "xm-hub") {
		return true
	}
	for _, p := range cfg.ProtectedProxies {
		if strings.EqualFold(strings.TrimSpace(p), lower) {
			return true
		}
	}
	if m.serverPort != "" && localPort > 0 && strconv.Itoa(localPort) == m.serverPort {
		return true
	}
	return false
}

// --- Raw frpc & frps JSON schemas ---

type frpcStatusEntry struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	Status     string `json:"status"`
	Err        string `json:"err"`
	LocalAddr  string `json:"local_addr"`
	Plugin     string `json:"plugin"`
	RemoteAddr string `json:"remote_addr"`
	Source     string `json:"source"`
}

type frpcStoreListResp struct {
	Proxies []json.RawMessage `json:"proxies"`
}

type frpcStoreEnvelope struct {
	Name      string          `json:"name"`
	Type      string          `json:"type"`
	Transport json.RawMessage `json:"transport,omitempty"`
	HTTP      json.RawMessage `json:"http,omitempty"`
	HTTPS     json.RawMessage `json:"https,omitempty"`
	TCP       json.RawMessage `json:"tcp,omitempty"`
	UDP       json.RawMessage `json:"udp,omitempty"`
	STCP      json.RawMessage `json:"stcp,omitempty"`
	XTCP      json.RawMessage `json:"xtcp,omitempty"`
}

type frpcStoreTypedConf struct {
	Name          string   `json:"name"`
	Type          string   `json:"type"`
	LocalIP       string   `json:"localIP"`
	LocalPort     int      `json:"localPort"`
	RemotePort    int      `json:"remotePort"`
	CustomDomains []string `json:"customDomains"`
	Subdomain     string   `json:"subdomain"`
	Transport     struct {
		BandwidthLimit string `json:"bandwidthLimit"`
	} `json:"transport"`
}

type frpsServerInfoRaw struct {
	Version           string         `json:"version"`
	BindPort          int            `json:"bindPort"`
	VhostHTTPPort     int            `json:"vhostHTTPPort"`
	VhostHTTPSPort    int            `json:"vhostHTTPSPort"`
	TotalTrafficIn    int64          `json:"totalTrafficIn"`
	TotalTrafficOut   int64          `json:"totalTrafficOut"`
	CurConns          int64          `json:"curConns"`
	ClientCounts      int64          `json:"clientCounts"`
	MaxPoolCount      int            `json:"maxPoolCount"`
	MaxPortsPerClient int            `json:"maxPortsPerClient"`
	ProxyTypeCount    map[string]int `json:"proxyTypeCount"`
}

type frpsClientRaw struct {
	Key              string `json:"key"`
	User             string `json:"user"`
	ClientID         string `json:"clientID"`
	RunID            string `json:"runID"`
	Version          string `json:"version"`
	WireProtocol     string `json:"wireProtocol"`
	Hostname         string `json:"hostname"`
	ClientIP         string `json:"clientIP"`
	FirstConnectedAt int64  `json:"firstConnectedAt"`
	LastConnectedAt  int64  `json:"lastConnectedAt"`
	Online           bool   `json:"online"`
}

type frpsProxiesListRaw struct {
	Proxies []frpsProxyEntryRaw `json:"proxies"`
}

type frpsProxyEntryRaw struct {
	Name            string `json:"name"`
	ClientID        string `json:"clientID"`
	TodayTrafficIn  int64  `json:"todayTrafficIn"`
	TodayTrafficOut int64  `json:"todayTrafficOut"`
	CurConns        int64  `json:"curConns"`
	LastStartTime   string `json:"lastStartTime"`
	LastCloseTime   string `json:"lastCloseTime"`
	Status          string `json:"status"`
	Conf            *struct {
		Type              string   `json:"type"`
		LocalIP           string   `json:"localIP"`
		LocalPort         int      `json:"localPort"`
		RemotePort        int      `json:"remotePort"`
		CustomDomains     []string `json:"customDomains"`
		Subdomain         string   `json:"subdomain"`
		HostHeaderRewrite string   `json:"hostHeaderRewrite"`
		Transport         *struct {
			BandwidthLimit     string `json:"bandwidthLimit"`
			BandwidthLimitMode string `json:"bandwidthLimitMode"`
		} `json:"transport"`
		LoadBalancer *struct {
			Group string `json:"group"`
		} `json:"loadBalancer"`
		HealthCheck *struct {
			Type            string `json:"type"`
			IntervalSeconds int    `json:"intervalSeconds"`
		} `json:"healthCheck"`
	} `json:"conf"`
}

func (m *Manager) fetchFRPCStatus(ctx context.Context, ep FRPEndpointConfig) ([]frpcStatusEntry, error) {
	status, body, err := m.doRequest(ctx, ep, http.MethodGet, "/api/status", nil)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, errors.New(extractAPIError(status, body))
	}
	var grouped map[string][]frpcStatusEntry
	if err := json.Unmarshal(body, &grouped); err != nil {
		return nil, fmt.Errorf("parse frpc status: %w", err)
	}
	var out []frpcStatusEntry
	for typeKey, list := range grouped {
		for _, item := range list {
			if item.Type == "" {
				item.Type = typeKey
			}
			out = append(out, item)
		}
	}
	return out, nil
}

func (m *Manager) fetchFRPCStore(ctx context.Context, ep FRPEndpointConfig) ([]json.RawMessage, map[string]frpcStoreTypedConf, error) {
	status, body, err := m.doRequest(ctx, ep, http.MethodGet, "/api/store/proxies", nil)
	if err != nil {
		return nil, nil, err
	}
	if status >= 400 {
		return nil, nil, errors.New(extractAPIError(status, body))
	}
	var resp frpcStoreListResp
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, nil, fmt.Errorf("parse frpc store proxies: %w", err)
	}
	parsed := make(map[string]frpcStoreTypedConf, len(resp.Proxies))
	for _, raw := range resp.Proxies {
		var env frpcStoreEnvelope
		if json.Unmarshal(raw, &env) != nil || env.Name == "" {
			continue
		}
		var nested json.RawMessage
		switch strings.ToLower(env.Type) {
		case "http":
			nested = env.HTTP
		case "https":
			nested = env.HTTPS
		case "tcp":
			nested = env.TCP
		case "udp":
			nested = env.UDP
		case "stcp":
			nested = env.STCP
		case "xtcp":
			nested = env.XTCP
		}
		var detail frpcStoreTypedConf
		if len(nested) > 0 {
			_ = json.Unmarshal(nested, &detail)
		} else {
			// Flat fallback in case another frpc version uses flat objects
			_ = json.Unmarshal(raw, &detail)
		}
		if detail.Name == "" {
			detail.Name = env.Name
		}
		if detail.Type == "" {
			detail.Type = env.Type
		}
		if detail.LocalIP == "" {
			detail.LocalIP = "127.0.0.1"
		}
		parsed[env.Name] = detail
	}
	return resp.Proxies, parsed, nil
}

func (m *Manager) fetchFRPSOverview(ctx context.Context, ep FRPEndpointConfig) (*FRPSServerInfo, []FRPSClientInfo, map[string]frpsProxyEntryRaw, error) {
	status, body, err := m.doRequest(ctx, ep, http.MethodGet, "/api/serverinfo", nil)
	if err != nil {
		return nil, nil, nil, err
	}
	if status >= 400 {
		return nil, nil, nil, errors.New(extractAPIError(status, body))
	}
	var rawInfo frpsServerInfoRaw
	if err := json.Unmarshal(body, &rawInfo); err != nil {
		return nil, nil, nil, fmt.Errorf("parse frps serverinfo: %w", err)
	}
	info := &FRPSServerInfo{
		Version:           rawInfo.Version,
		BindPort:          rawInfo.BindPort,
		VhostHTTPPort:     rawInfo.VhostHTTPPort,
		VhostHTTPSPort:    rawInfo.VhostHTTPSPort,
		TotalTrafficIn:    rawInfo.TotalTrafficIn,
		TotalTrafficOut:   rawInfo.TotalTrafficOut,
		CurConns:          rawInfo.CurConns,
		ClientCounts:      rawInfo.ClientCounts,
		MaxPoolCount:      rawInfo.MaxPoolCount,
		MaxPortsPerClient: rawInfo.MaxPortsPerClient,
		ProxyTypeCount:    rawInfo.ProxyTypeCount,
	}
	if info.ProxyTypeCount == nil {
		info.ProxyTypeCount = map[string]int{}
	}

	byName := make(map[string]frpsProxyEntryRaw)
	var clients []FRPSClientInfo
	proxyTypes := []string{"http", "https", "tcp", "udp", "stcp"}
	var mu sync.Mutex
	var wg sync.WaitGroup

	// Fetch connected clients (/api/clients in frps v0.60+)
	wg.Add(1)
	go func() {
		defer wg.Done()
		st, b, reqErr := m.doRequest(ctx, ep, http.MethodGet, "/api/clients", nil)
		if reqErr != nil || st >= 400 {
			return
		}
		var rawClients []frpsClientRaw
		if json.Unmarshal(b, &rawClients) != nil {
			return
		}
		parsed := make([]FRPSClientInfo, 0, len(rawClients))
		for _, rc := range rawClients {
			cid := rc.ClientID
			if cid == "" {
				cid = rc.Key
			}
			parsed = append(parsed, FRPSClientInfo{
				ClientID:         cid,
				RunID:            rc.RunID,
				User:             rc.User,
				Hostname:         rc.Hostname,
				ClientIP:         rc.ClientIP,
				Version:          rc.Version,
				WireProtocol:     rc.WireProtocol,
				Online:           rc.Online,
				FirstConnectedAt: rc.FirstConnectedAt,
				LastConnectedAt:  rc.LastConnectedAt,
			})
		}
		mu.Lock()
		clients = parsed
		mu.Unlock()
	}()

	for _, pt := range proxyTypes {
		if count, ok := info.ProxyTypeCount[pt]; ok && count == 0 {
			continue
		}
		wg.Add(1)
		go func(proxyType string) {
			defer wg.Done()
			st, b, reqErr := m.doRequest(ctx, ep, http.MethodGet, "/api/proxy/"+proxyType, nil)
			if reqErr != nil || st >= 400 {
				return
			}
			var list frpsProxiesListRaw
			if json.Unmarshal(b, &list) != nil {
				return
			}
			mu.Lock()
			for _, item := range list.Proxies {
				if item.Conf != nil && item.Conf.Type == "" {
					item.Conf.Type = proxyType
				}
				byName[item.Name] = item
			}
			mu.Unlock()
		}(pt)
	}
	wg.Wait()

	for _, item := range byName {
		info.TodayTrafficIn += item.TodayTrafficIn
		info.TodayTrafficOut += item.TodayTrafficOut
	}

	return info, clients, byName, nil
}

func (m *Manager) GetOverview(ctx context.Context) (OverviewResponse, error) {
	cfg, err := m.loadConfig(ctx)
	if err != nil {
		return OverviewResponse{}, err
	}

	out := OverviewResponse{
		Configured:          cfg.Enabled && (cfg.FRPC.Enabled || cfg.FRPS.Enabled),
		FRPCHostID:          cfg.FRPC.HostID,
		FRPSHostID:          cfg.FRPS.HostID,
		Clients:             []FRPSClientInfo{},
		Tunnels:             []TunnelItem{},
		DefaultDomainSuffix: cfg.DefaultDomainSuffix,
		PublicHost:          cfg.PublicHost,
		UpdatedAt:           time.Now().Unix(),
	}

	var (
		frpcStatuses []frpcStatusEntry
		frpcStoreMap map[string]frpcStoreTypedConf
		frpsInfo     *FRPSServerInfo
		frpsClients  []FRPSClientInfo
		frpsProxies  map[string]frpsProxyEntryRaw
		frpcErr      error
		frpsErr      error
	)

	var wg sync.WaitGroup
	if cfg.Enabled && cfg.FRPC.Enabled && cfg.FRPC.URL != "" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s, err := m.fetchFRPCStatus(ctx, cfg.FRPC)
			if err != nil {
				frpcErr = err
				return
			}
			frpcStatuses = s
			_, storeMap, storeErr := m.fetchFRPCStore(ctx, cfg.FRPC)
			if storeErr == nil {
				frpcStoreMap = storeMap
			}
		}()
	} else {
		frpcErr = errors.New("frpc 未配置")
	}

	if cfg.Enabled && cfg.FRPS.Enabled && cfg.FRPS.URL != "" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			info, clients, proxies, err := m.fetchFRPSOverview(ctx, cfg.FRPS)
			if err != nil {
				frpsErr = err
				return
			}
			frpsInfo = info
			frpsClients = clients
			frpsProxies = proxies
		}()
	} else {
		frpsErr = errors.New("frps 未配置")
	}
	wg.Wait()

	if frpcErr == nil {
		out.FRPCOk = true
	} else {
		out.FRPCError = frpcErr.Error()
	}
	if frpsErr == nil {
		out.FRPSOk = true
		out.ServerInfo = frpsInfo
		if frpsClients != nil {
			sort.Slice(frpsClients, func(i, j int) bool {
				if frpsClients[i].Online != frpsClients[j].Online {
					return frpsClients[i].Online
				}
				return frpsClients[i].Hostname < frpsClients[j].Hostname
			})
			out.Clients = frpsClients
		}
	} else {
		out.FRPSError = frpsErr.Error()
	}

	clientByID := make(map[string]FRPSClientInfo, len(frpsClients))
	for _, c := range frpsClients {
		if c.ClientID != "" {
			clientByID[c.ClientID] = c
		}
	}

	merged := make(map[string]*TunnelItem)

	// 1. Ingest frpc status entries
	for _, st := range frpcStatuses {
		ip, port := parseHostPort(st.LocalAddr)
		item := &TunnelItem{
			Name:       st.Name,
			Type:       strings.ToLower(st.Type),
			Source:     st.Source,
			Editable:   st.Source == "store",
			Status:     st.Status,
			Err:        st.Err,
			LocalIP:    ip,
			LocalPort:  port,
			Plugin:     st.Plugin,
			RemoteAddr: st.RemoteAddr,
		}
		if item.Type == "tcp" || item.Type == "udp" {
			_, rport := parseHostPort(st.RemoteAddr)
			item.RemotePort = rport
		}
		merged[st.Name] = item
	}

	// 2. Enrich with authoritative frpc store config (domains, bandwidth, remotePort, omitted localIP)
	for name, conf := range frpcStoreMap {
		item, ok := merged[name]
		if !ok {
			item = &TunnelItem{
				Name:     name,
				Type:     strings.ToLower(conf.Type),
				Source:   "store",
				Editable: true,
				Status:   "configured",
			}
			merged[name] = item
		}
		item.Source = "store"
		item.Editable = true
		if conf.LocalIP != "" {
			item.LocalIP = conf.LocalIP
		}
		if conf.LocalPort > 0 {
			item.LocalPort = conf.LocalPort
		}
		if conf.RemotePort > 0 {
			item.RemotePort = conf.RemotePort
		}
		if len(conf.CustomDomains) > 0 {
			item.CustomDomains = conf.CustomDomains
		}
		if conf.Subdomain != "" {
			item.Subdomain = conf.Subdomain
		}
		if conf.Transport.BandwidthLimit != "" {
			item.BandwidthLimit = conf.Transport.BandwidthLimit
		}
	}

	// 3. Merge frps server-side metrics, traffic, connections, and server-only proxies
	for name, fp := range frpsProxies {
		item, ok := merged[name]
		if !ok {
			item = &TunnelItem{
				Name:   name,
				Source: "frps",
				Status: fp.Status,
			}
			if fp.Conf != nil {
				item.Type = strings.ToLower(fp.Conf.Type)
				item.LocalIP = fp.Conf.LocalIP
				item.LocalPort = fp.Conf.LocalPort
				item.RemotePort = fp.Conf.RemotePort
				item.CustomDomains = fp.Conf.CustomDomains
				item.Subdomain = fp.Conf.Subdomain
				item.HostHeaderRewrite = fp.Conf.HostHeaderRewrite
				if fp.Conf.Transport != nil {
					item.BandwidthLimit = fp.Conf.Transport.BandwidthLimit
					item.BandwidthLimitMode = fp.Conf.Transport.BandwidthLimitMode
				}
				if fp.Conf.LoadBalancer != nil {
					item.LoadBalancerGroup = fp.Conf.LoadBalancer.Group
				}
				if fp.Conf.HealthCheck != nil {
					item.HealthCheckType = fp.Conf.HealthCheck.Type
				}
			}
			merged[name] = item
		} else {
			if fp.Conf != nil {
				if item.Type == "" {
					item.Type = strings.ToLower(fp.Conf.Type)
				}
				if len(item.CustomDomains) == 0 && len(fp.Conf.CustomDomains) > 0 {
					item.CustomDomains = fp.Conf.CustomDomains
				}
				if item.RemotePort == 0 && fp.Conf.RemotePort > 0 {
					item.RemotePort = fp.Conf.RemotePort
				}
				if item.HostHeaderRewrite == "" {
					item.HostHeaderRewrite = fp.Conf.HostHeaderRewrite
				}
				if fp.Conf.Transport != nil {
					if item.BandwidthLimit == "" {
						item.BandwidthLimit = fp.Conf.Transport.BandwidthLimit
					}
					item.BandwidthLimitMode = fp.Conf.Transport.BandwidthLimitMode
				}
				if fp.Conf.LoadBalancer != nil {
					item.LoadBalancerGroup = fp.Conf.LoadBalancer.Group
				}
				if fp.Conf.HealthCheck != nil {
					item.HealthCheckType = fp.Conf.HealthCheck.Type
				}
			}
			if item.Status == "" || (item.Status == "configured" && fp.Status != "") {
				item.Status = fp.Status
			}
		}
		item.ClientID = fp.ClientID
		if cInfo, found := clientByID[fp.ClientID]; found {
			item.ClientHostname = cInfo.Hostname
			item.ClientIP = cInfo.ClientIP
		}
		item.TodayTrafficIn = fp.TodayTrafficIn
		item.TodayTrafficOut = fp.TodayTrafficOut
		item.CurConns = fp.CurConns
		item.LastStartTime = fp.LastStartTime
		item.LastCloseTime = fp.LastCloseTime
	}

	// 4. Match against XM-Hub service cards & enforce protection markers
	services, _ := m.store.ListServices(ctx)
	tunnels := make([]TunnelItem, 0, len(merged))
	for _, item := range merged {
		if item.LocalIP == "" {
			item.LocalIP = "127.0.0.1"
		}
		item.Protected = m.isProtected(cfg, item.Name, item.LocalPort)
		if (item.Type == "tcp" || item.Type == "udp") && item.RemotePort > 0 && cfg.PublicHost != "" {
			if item.RemoteAddr == "" || !strings.Contains(item.RemoteAddr, ":") {
				item.RemoteAddr = net.JoinHostPort(cfg.PublicHost, strconv.Itoa(item.RemotePort))
			}
		} else if item.RemoteAddr == "" && len(item.CustomDomains) > 0 {
			item.RemoteAddr = item.CustomDomains[0]
		}
		if svc := matchTunnelToService(*item, services); svc != nil {
			item.MatchedServiceID = svc.ID
			item.MatchedServiceName = svc.Name
		}
		tunnels = append(tunnels, *item)
	}

	sort.Slice(tunnels, func(i, j int) bool {
		if tunnels[i].Protected != tunnels[j].Protected {
			return tunnels[i].Protected
		}
		return strings.ToLower(tunnels[i].Name) < strings.ToLower(tunnels[j].Name)
	})

	out.Tunnels = tunnels
	return out, nil
}

func parseHostPort(addr string) (string, int) {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return "", 0
	}
	host, portStr, err := net.SplitHostPort(addr)
	if err == nil {
		port, _ := strconv.Atoi(portStr)
		return host, port
	}
	if idx := strings.LastIndex(addr, ":"); idx > 0 {
		if port, convErr := strconv.Atoi(addr[idx+1:]); convErr == nil {
			return addr[:idx], port
		}
	}
	return addr, 0
}

func matchTunnelToService(t TunnelItem, services []model.Service) *model.Service {
	// Prefer domain match via external_url first
	for i := range services {
		svc := &services[i]
		if svc.WidgetType != "service" {
			continue
		}
		if extHost := extractURLHost(svc.ExternalURL); extHost != "" {
			for _, d := range t.CustomDomains {
				if strings.EqualFold(strings.TrimSpace(d), extHost) {
					return svc
				}
			}
		}
	}
	// Fallback: match by internal_url port
	if t.LocalPort > 0 {
		for i := range services {
			svc := &services[i]
			if svc.WidgetType != "service" {
				continue
			}
			if port := extractURLPort(svc.InternalURL); port > 0 && port == t.LocalPort {
				return svc
			}
		}
	}
	return nil
}

func extractURLHost(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	return u.Hostname()
}

func extractURLPort(raw string) int {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return 0
	}
	if p := u.Port(); p != "" {
		port, _ := strconv.Atoi(p)
		return port
	}
	switch strings.ToLower(u.Scheme) {
	case "http":
		return 80
	case "https":
		return 443
	}
	return 0
}

func validateAndBuildStorePayload(in ProxyInput) (ProxyInput, []byte, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Type = strings.ToLower(strings.TrimSpace(in.Type))
	in.LocalIP = strings.TrimSpace(in.LocalIP)
	if in.LocalIP == "" {
		in.LocalIP = "127.0.0.1"
	}
	in.BandwidthLimit = strings.TrimSpace(in.BandwidthLimit)

	if !proxyNameRe.MatchString(in.Name) {
		return in, nil, fmt.Errorf("%w: 隧道名称只允许字母、数字、点、下划线和短横线（1-64字符）", ErrValidation)
	}
	if strings.ContainsAny(in.LocalIP, " /\\@?#") {
		return in, nil, fmt.Errorf("%w: 内网 IP 格式无效", ErrValidation)
	}
	if in.LocalPort < 1 || in.LocalPort > 65535 {
		return in, nil, fmt.Errorf("%w: 内网端口必须在 1-65535 之间", ErrValidation)
	}

	switch in.Type {
	case "tcp", "udp":
		if in.RemotePort < 1 || in.RemotePort > 65535 {
			return in, nil, fmt.Errorf("%w: 公网映射端口必须在 1-65535 之间", ErrValidation)
		}
		inner := map[string]any{
			"name":       in.Name,
			"type":       in.Type,
			"localIP":    in.LocalIP,
			"localPort":  in.LocalPort,
			"remotePort": in.RemotePort,
		}
		if in.BandwidthLimit != "" {
			inner["transport"] = map[string]string{"bandwidthLimit": in.BandwidthLimit}
		}
		payload := map[string]any{
			"name":  in.Name,
			"type":  in.Type,
			in.Type: inner,
		}
		b, err := json.Marshal(payload)
		return in, b, err

	case "http", "https":
		var domains []string
		seen := make(map[string]bool)
		for _, d := range in.CustomDomains {
			clean := strings.ToLower(strings.TrimSpace(d))
			clean = strings.TrimPrefix(clean, "http://")
			clean = strings.TrimPrefix(clean, "https://")
			clean = strings.TrimSuffix(clean, "/")
			if clean == "" {
				continue
			}
			if !domainRe.MatchString(clean) && clean != "localhost" {
				return in, nil, fmt.Errorf("%w: 域名 %q 格式无效", ErrValidation, clean)
			}
			if !seen[clean] {
				seen[clean] = true
				domains = append(domains, clean)
			}
		}
		if len(domains) == 0 {
			return in, nil, fmt.Errorf("%w: HTTP/HTTPS 隧道至少需要填写一个自定义域名", ErrValidation)
		}
		in.CustomDomains = domains

		inner := map[string]any{
			"name":          in.Name,
			"type":          in.Type,
			"localIP":       in.LocalIP,
			"localPort":     in.LocalPort,
			"customDomains": domains,
		}
		if in.BandwidthLimit != "" {
			inner["transport"] = map[string]string{"bandwidthLimit": in.BandwidthLimit}
		}
		payload := map[string]any{
			"name":  in.Name,
			"type":  in.Type,
			in.Type: inner,
		}
		b, err := json.Marshal(payload)
		return in, b, err

	default:
		return in, nil, fmt.Errorf("%w: 隧道协议仅支持 http、https、tcp、udp", ErrValidation)
	}
}

func (m *Manager) CreateProxy(ctx context.Context, in ProxyInput) error {
	cfg, err := m.loadConfig(ctx)
	if err != nil {
		return err
	}
	cleanIn, payload, err := validateAndBuildStorePayload(in)
	if err != nil {
		return err
	}

	if _, snapErr := m.CreateSnapshot(ctx); snapErr != nil {
		log.Printf("[frp] pre-create snapshot warning: %v", snapErr)
	}

	status, body, err := m.doRequest(ctx, cfg.FRPC, http.MethodPost, "/api/store/proxies", payload)
	if err != nil {
		return err
	}
	if status >= 400 {
		return errors.New(extractAPIError(status, body))
	}

	m.maybeSyncServiceURL(ctx, cfg, cleanIn)
	return nil
}

func (m *Manager) UpdateProxy(ctx context.Context, name string, in ProxyInput) error {
	name = strings.TrimSpace(name)
	if !proxyNameRe.MatchString(name) {
		return fmt.Errorf("%w: 无效的隧道名称", ErrValidation)
	}
	in.Name = name

	cfg, err := m.loadConfig(ctx)
	if err != nil {
		return err
	}

	_, storeMap, err := m.fetchFRPCStore(ctx, cfg.FRPC)
	if err != nil {
		return err
	}
	existing, exists := storeMap[name]
	if !exists {
		return fmt.Errorf("%w: 仅支持修改由 store 动态托管的隧道 %q", ErrNotFound, name)
	}

	cleanIn, payload, err := validateAndBuildStorePayload(in)
	if err != nil {
		return err
	}

	if m.isProtected(cfg, name, existing.LocalPort) && cleanIn.LocalPort != existing.LocalPort {
		return fmt.Errorf("%w: 受保护的核心管理隧道不允许修改内网端口", ErrProtected)
	}

	if _, snapErr := m.CreateSnapshot(ctx); snapErr != nil {
		log.Printf("[frp] pre-update snapshot warning: %v", snapErr)
	}

	status, body, err := m.doRequest(ctx, cfg.FRPC, http.MethodPut, "/api/store/proxies/"+url.PathEscape(name), payload)
	if err != nil {
		return err
	}
	if status >= 400 {
		return errors.New(extractAPIError(status, body))
	}

	m.maybeSyncServiceURL(ctx, cfg, cleanIn)
	return nil
}

func (m *Manager) DeleteProxy(ctx context.Context, name string) error {
	name = strings.TrimSpace(name)
	if !proxyNameRe.MatchString(name) {
		return fmt.Errorf("%w: 无效的隧道名称", ErrValidation)
	}
	cfg, err := m.loadConfig(ctx)
	if err != nil {
		return err
	}

	// Inspect store and status before deleting so port-based protection works reliably
	localPort := 0
	if _, storeMap, err := m.fetchFRPCStore(ctx, cfg.FRPC); err == nil {
		if conf, ok := storeMap[name]; ok {
			localPort = conf.LocalPort
		}
	}
	if localPort == 0 {
		if statuses, err := m.fetchFRPCStatus(ctx, cfg.FRPC); err == nil {
			for _, st := range statuses {
				if st.Name == name {
					_, localPort = parseHostPort(st.LocalAddr)
					break
				}
			}
		}
	}

	if m.isProtected(cfg, name, localPort) {
		return fmt.Errorf("%w: 隧道 %q 为受保护的 XM-Hub 核心管理通道，禁止删除", ErrProtected, name)
	}

	if _, snapErr := m.CreateSnapshot(ctx); snapErr != nil {
		log.Printf("[frp] pre-delete snapshot warning: %v", snapErr)
	}

	status, body, err := m.doRequest(ctx, cfg.FRPC, http.MethodDelete, "/api/store/proxies/"+url.PathEscape(name), nil)
	if err != nil {
		return err
	}
	if status == http.StatusNotFound {
		return fmt.Errorf("%w: %s", ErrNotFound, extractAPIError(status, body))
	}
	if status >= 400 {
		return errors.New(extractAPIError(status, body))
	}
	return nil
}

func (m *Manager) maybeSyncServiceURL(ctx context.Context, cfg FRPConfig, in ProxyInput) {
	svcID := strings.TrimSpace(in.SyncServiceID)
	if svcID == "" {
		return
	}
	svc, err := m.store.GetService(ctx, svcID)
	if err != nil {
		log.Printf("[frp] sync service %q lookup failed: %v", svcID, err)
		return
	}

	var extURL string
	switch in.Type {
	case "http", "https":
		if len(in.CustomDomains) > 0 {
			extURL = "https://" + in.CustomDomains[0]
		}
	case "tcp":
		if cfg.PublicHost != "" && in.RemotePort > 0 {
			extURL = fmt.Sprintf("http://%s:%d", cfg.PublicHost, in.RemotePort)
		}
	}
	if extURL == "" || svc.ExternalURL == extURL {
		return
	}

	svc.ExternalURL = extURL
	if _, err := m.store.UpdateService(ctx, svc); err != nil {
		log.Printf("[frp] sync service %q external_url error: %v", svcID, err)
	}
}

func (m *Manager) GetTraffic(ctx context.Context, name string) (TrafficResponse, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return TrafficResponse{}, fmt.Errorf("%w: 缺少隧道名称", ErrValidation)
	}
	cfg, err := m.loadConfig(ctx)
	if err != nil {
		return TrafficResponse{}, err
	}
	status, body, err := m.doRequest(ctx, cfg.FRPS, http.MethodGet, "/api/traffic/"+url.PathEscape(name), nil)
	if err != nil {
		return TrafficResponse{}, err
	}
	if status == http.StatusNotFound {
		return TrafficResponse{}, fmt.Errorf("%w: %s", ErrNotFound, extractAPIError(status, body))
	}
	if status >= 400 {
		return TrafficResponse{}, errors.New(extractAPIError(status, body))
	}
	var rawResp struct {
		Name       string  `json:"name"`
		TrafficIn  []int64 `json:"trafficIn"`
		TrafficOut []int64 `json:"trafficOut"`
	}
	if err := json.Unmarshal(body, &rawResp); err != nil {
		return TrafficResponse{}, fmt.Errorf("parse traffic: %w", err)
	}
	resp := TrafficResponse{
		Name:       rawResp.Name,
		TrafficIn:  rawResp.TrafficIn,
		TrafficOut: rawResp.TrafficOut,
	}
	if resp.Name == "" {
		resp.Name = name
	}
	if resp.TrafficIn == nil {
		resp.TrafficIn = []int64{}
	}
	if resp.TrafficOut == nil {
		resp.TrafficOut = []int64{}
	}
	return resp, nil
}

func (m *Manager) ClearOffline(ctx context.Context) error {
	cfg, err := m.loadConfig(ctx)
	if err != nil {
		return err
	}
	status, body, err := m.doRequest(ctx, cfg.FRPS, http.MethodDelete, "/api/proxies?status=offline", nil)
	if err != nil {
		return err
	}
	if status >= 400 {
		return errors.New(extractAPIError(status, body))
	}
	return nil
}

func (m *Manager) TestConnection(ctx context.Context, upd FRPConfigUpdate) TestResult {
	cfg := m.mergeConfigForTest(ctx, upd)
	res := TestResult{}

	if cfg.FRPC.Enabled && cfg.FRPC.URL != "" {
		statuses, err := m.fetchFRPCStatus(ctx, cfg.FRPC)
		if err != nil {
			res.FRPCMessage = err.Error()
		} else {
			res.FRPCOk = true
			res.FRPCCount = len(statuses)
			res.FRPCMessage = fmt.Sprintf("连接成功（当前 %d 条隧道）", len(statuses))
		}
	} else {
		res.FRPCMessage = "未启用"
	}

	if cfg.FRPS.Enabled && cfg.FRPS.URL != "" {
		info, _, _, err := m.fetchFRPSOverview(ctx, cfg.FRPS)
		if err != nil {
			res.FRPSMessage = err.Error()
		} else {
			res.FRPSOk = true
			res.FRPSVersion = info.Version
			res.FRPSMessage = fmt.Sprintf("连接成功（frps v%s）", info.Version)
		}
	} else {
		res.FRPSMessage = "未启用"
	}
	return res
}

// --- Snapshot Backup & Restore ---

func (m *Manager) snapshotDir() string {
	return filepath.Join(m.dataDir, snapshotDirName)
}

func (m *Manager) CreateSnapshot(ctx context.Context) (SnapshotInfo, error) {
	cfg, err := m.loadConfig(ctx)
	if err != nil {
		return SnapshotInfo{}, err
	}
	status, body, err := m.doRequest(ctx, cfg.FRPC, http.MethodGet, "/api/store/proxies", nil)
	if err != nil {
		return SnapshotInfo{}, err
	}
	if status >= 400 {
		return SnapshotInfo{}, errors.New(extractAPIError(status, body))
	}

	var parsed frpcStoreListResp
	if err := json.Unmarshal(body, &parsed); err != nil {
		return SnapshotInfo{}, fmt.Errorf("invalid frpc store json: %w", err)
	}

	m.snapMu.Lock()
	defer m.snapMu.Unlock()

	dir := m.snapshotDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return SnapshotInfo{}, err
	}

	now := time.Now().UTC()
	filename := fmt.Sprintf("frpc-store-%s.json", now.Format("20060102-150405-000"))
	dest := filepath.Join(dir, filename)
	for i := 1; ; i++ {
		if _, statErr := os.Stat(dest); errors.Is(statErr, os.ErrNotExist) {
			break
		}
		filename = fmt.Sprintf("frpc-store-%s-%d.json", now.Format("20060102-150405-000"), i)
		dest = filepath.Join(dir, filename)
	}

	var pretty bytes.Buffer
	if json.Indent(&pretty, body, "", "  ") == nil {
		body = pretty.Bytes()
	}
	if err := os.WriteFile(dest, body, 0o600); err != nil {
		return SnapshotInfo{}, err
	}

	m.pruneSnapshotsLocked(dir)

	return SnapshotInfo{
		Filename:   filename,
		CreatedAt:  now.Format(time.RFC3339),
		ProxyCount: len(parsed.Proxies),
		SizeBytes:  int64(len(body)),
	}, nil
}

func (m *Manager) pruneSnapshotsLocked(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			names = append(names, e.Name())
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(names)))
	for i := maxSnapshotsKeep; i < len(names); i++ {
		_ = os.Remove(filepath.Join(dir, names[i]))
	}
}

func (m *Manager) ListSnapshots(_ context.Context) ([]SnapshotInfo, error) {
	dir := m.snapshotDir()
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return []SnapshotInfo{}, nil
	}
	if err != nil {
		return nil, err
	}

	out := make([]SnapshotInfo, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var parsed frpcStoreListResp
		_ = json.Unmarshal(raw, &parsed)
		out = append(out, SnapshotInfo{
			Filename:   e.Name(),
			CreatedAt:  info.ModTime().UTC().Format(time.RFC3339),
			ProxyCount: len(parsed.Proxies),
			SizeBytes:  info.Size(),
		})
	}

	sort.Slice(out, func(i, j int) bool {
		return out[i].Filename > out[j].Filename
	})
	return out, nil
}

func (m *Manager) RestoreSnapshot(ctx context.Context, filename string) (RestoreResult, error) {
	cleanName := filepath.Base(strings.TrimSpace(filename))
	if cleanName == "" || cleanName != filename || !strings.HasSuffix(cleanName, ".json") || strings.Contains(cleanName, "..") || strings.ContainsAny(cleanName, "/\\") {
		return RestoreResult{}, fmt.Errorf("%w: 非法快照文件名", ErrValidation)
	}

	raw, err := os.ReadFile(filepath.Join(m.snapshotDir(), cleanName))
	if errors.Is(err, os.ErrNotExist) {
		return RestoreResult{}, fmt.Errorf("%w: 快照不存在", ErrNotFound)
	}
	if err != nil {
		return RestoreResult{}, err
	}

	var snap frpcStoreListResp
	if err := json.Unmarshal(raw, &snap); err != nil {
		return RestoreResult{}, fmt.Errorf("快照内容损坏: %w", err)
	}

	cfg, err := m.loadConfig(ctx)
	if err != nil {
		return RestoreResult{}, err
	}

	_, existingMap, err := m.fetchFRPCStore(ctx, cfg.FRPC)
	if err != nil {
		return RestoreResult{}, err
	}

	res := RestoreResult{Failed: []string{}}
	for _, rawProxy := range snap.Proxies {
		var env struct {
			Name string `json:"name"`
		}
		if json.Unmarshal(rawProxy, &env) != nil || env.Name == "" {
			continue
		}
		if _, exists := existingMap[env.Name]; exists {
			res.Skipped++
			continue
		}
		status, body, postErr := m.doRequest(ctx, cfg.FRPC, http.MethodPost, "/api/store/proxies", rawProxy)
		if postErr != nil {
			res.Failed = append(res.Failed, fmt.Sprintf("%s (%v)", env.Name, postErr))
			continue
		}
		if status >= 400 {
			res.Failed = append(res.Failed, fmt.Sprintf("%s (%s)", env.Name, extractAPIError(status, body)))
			continue
		}
		res.Restored++
	}
	return res, nil
}
