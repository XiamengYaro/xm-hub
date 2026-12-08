//go:build windows

package docker

import (
	"context"
	"net"
	"net/http"
	"strings"

	"github.com/Microsoft/go-winio"
)

func buildHTTPClient(dockerHost string) (baseURL string, httpClient *http.Client) {
	host := strings.TrimSpace(dockerHost)
	if host == "" {
		host = "npipe:////./pipe/docker_engine"
	}

	if strings.HasPrefix(host, "http://") || strings.HasPrefix(host, "https://") {
		return strings.TrimRight(host, "/"), &http.Client{}
	}
	if strings.HasPrefix(host, "tcp://") {
		return "http://" + strings.TrimRight(strings.TrimPrefix(host, "tcp://"), "/"), &http.Client{}
	}

	pipePath := strings.TrimPrefix(host, "npipe://")
	// Normalize npipe:////./pipe/docker_engine -> \\.\pipe\docker_engine
	pipePath = strings.ReplaceAll(pipePath, "/", `\`)
	if !strings.HasPrefix(pipePath, `\\`) {
		pipePath = `\\.\pipe\docker_engine`
	}

	tr := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return winio.DialPipeContext(ctx, pipePath)
		},
	}
	return "http://docker", &http.Client{Transport: tr}
}
