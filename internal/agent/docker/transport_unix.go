//go:build !windows

package docker

import (
	"context"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func resolveDefaultDockerHost() string {
	if runtime.GOOS == "darwin" {
		home, _ := os.UserHomeDir()
		candidates := []string{}
		if home != "" {
			candidates = append(candidates,
				filepath.Join(home, ".orbstack", "run", "docker.sock"),
				filepath.Join(home, ".docker", "run", "docker.sock"),
				filepath.Join(home, ".colima", "default", "docker.sock"),
			)
		}
		candidates = append(candidates, "/var/run/docker.sock")
		for _, p := range candidates {
			if info, err := os.Stat(p); err == nil && info.Mode()&os.ModeSocket != 0 {
				return "unix://" + p
			}
		}
		return "unix:///var/run/docker.sock"
	}
	return "unix:///var/run/docker.sock"
}

func buildHTTPClient(dockerHost string) (baseURL string, httpClient *http.Client) {
	host := strings.TrimSpace(dockerHost)
	if host == "" {
		host = resolveDefaultDockerHost()
	}

	if strings.HasPrefix(host, "http://") || strings.HasPrefix(host, "https://") {
		return strings.TrimRight(host, "/"), &http.Client{}
	}
	if strings.HasPrefix(host, "tcp://") {
		return "http://" + strings.TrimRight(strings.TrimPrefix(host, "tcp://"), "/"), &http.Client{}
	}

	sockPath := host
	if strings.HasPrefix(sockPath, "unix://") {
		sockPath = strings.TrimPrefix(sockPath, "unix://")
	}
	tr := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", sockPath)
		},
	}
	return "http://docker", &http.Client{Transport: tr}
}
