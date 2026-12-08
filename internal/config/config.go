package config

import (
	"net"
	"os"
	"strconv"
	"strings"
)

const Version = "1.0.0"

// ServerConfig holds configuration for xmhub server mode.
type ServerConfig struct {
	Port             string
	DataDir          string
	AuthMode         string // "local" | "none"
	LocalHostEnabled bool
	LocalHostName    string
	LocalHostIP      string
	DockerReadonly   bool
	DockerHost       string
	ProbeIntervalSec int
}

// AgentConfig holds configuration for xmhub agent mode.
type AgentConfig struct {
	ServerURL      string
	Token          string
	IntervalSec    int
	DockerReadonly bool
	DockerHost     string
	LHMURL         string
}

// LoadServerConfig reads server configuration from environment variables with sensible defaults.
func LoadServerConfig() ServerConfig {
	hostname, err := os.Hostname()
	if err != nil || strings.TrimSpace(hostname) == "" {
		hostname = "Main-NAS"
	}

	authMode := strings.ToLower(strings.TrimSpace(getEnv("XM_AUTH_MODE", "local")))
	if authMode != "none" {
		authMode = "local"
	}

	localIP := strings.TrimSpace(os.Getenv("XM_LOCAL_HOST_IP"))
	if localIP == "" {
		localIP = DetectPrimaryIPv4()
	}

	dockerHost := strings.TrimSpace(os.Getenv("XM_DOCKER_HOST"))
	if dockerHost == "" {
		dockerHost = strings.TrimSpace(os.Getenv("DOCKER_HOST"))
	}

	probeInterval := getEnvInt("XM_PROBE_INTERVAL_SEC", 30)
	if probeInterval < 5 {
		probeInterval = 5
	}

	return ServerConfig{
		Port:             getEnv("XM_PORT", "8080"),
		DataDir:          getEnv("XM_DATA_DIR", "./data"),
		AuthMode:         authMode,
		LocalHostEnabled: getEnvBool("XM_LOCAL_HOST_ENABLED", true),
		LocalHostName:    getEnv("XM_LOCAL_HOST_NAME", hostname),
		LocalHostIP:      localIP,
		DockerReadonly:   getEnvBool("XM_DOCKER_READONLY", false),
		DockerHost:       dockerHost,
		ProbeIntervalSec: probeInterval,
	}
}

// LoadAgentConfig reads agent configuration from environment variables.
func LoadAgentConfig() AgentConfig {
	dockerHost := strings.TrimSpace(os.Getenv("XM_DOCKER_HOST"))
	if dockerHost == "" {
		dockerHost = strings.TrimSpace(os.Getenv("DOCKER_HOST"))
	}

	interval := getEnvInt("XM_INTERVAL_SEC", 2)
	if interval < 1 {
		interval = 1
	}

	return AgentConfig{
		ServerURL:      strings.TrimSpace(os.Getenv("XM_SERVER_URL")),
		Token:          strings.TrimSpace(os.Getenv("XM_AGENT_TOKEN")),
		IntervalSec:    interval,
		DockerReadonly: getEnvBool("XM_DOCKER_READONLY", false),
		DockerHost:     dockerHost,
		LHMURL:         strings.TrimSpace(os.Getenv("XM_LHM_URL")),
	}
}

// DetectPrimaryIPv4 inspects active network interfaces and returns the first private/non-loopback IPv4.
func DetectPrimaryIPv4() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return "127.0.0.1"
	}

	var fallback string
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		name := strings.ToLower(iface.Name)
		if strings.HasPrefix(name, "docker") || strings.HasPrefix(name, "br-") || strings.HasPrefix(name, "veth") {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipNet.IP.To4()
			if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
				continue
			}
			if ip.IsPrivate() {
				return ip.String()
			}
			if fallback == "" {
				fallback = ip.String()
			}
		}
	}
	if fallback != "" {
		return fallback
	}
	return "127.0.0.1"
}

func getEnv(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func getEnvBool(key string, def bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	parsed, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return parsed
}

func getEnvInt(key string, def int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	parsed, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return parsed
}
