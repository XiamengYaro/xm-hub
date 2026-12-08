package server_test

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"xm-hub/internal/agent"
	"xm-hub/internal/auth"
	"xm-hub/internal/config"
	"xm-hub/internal/db"
	"xm-hub/internal/model"
	"xm-hub/internal/protocol"
	"xm-hub/internal/server"
	"xm-hub/internal/server/handlers"
	"xm-hub/internal/server/probe"
)

func startTestDockerSocket(t *testing.T) string {
	t.Helper()
	sockDir, err := os.MkdirTemp("/tmp", "xmh*")
	if err != nil {
		t.Fatalf("mkdirtemp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(sockDir) })
	sock := filepath.Join(sockDir, "d.sock")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatalf("listen unix: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	mux := http.NewServeMux()
	mux.HandleFunc("/_ping", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("OK"))
	})
	mux.HandleFunc("/containers/json", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"Id":"cont-1","Names":["/navidrome"],"Image":"deluan/navidrome","State":"running","Status":"Up 1h","Created":1700000000,"Ports":[],"Labels":{}}]`))
	})
	mux.HandleFunc("/containers/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/json") {
			_, _ = w.Write([]byte(`{"Id":"cont-1","Config":{"Labels":{}}}`))
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })
	return sock
}

func TestEndToEndAgentAndFrontendWebSocket(t *testing.T) {
	sqlDB, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	defer sqlDB.Close()

	store := db.NewStore(sqlDB)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	rawToken, err := auth.GenerateToken()
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	host, err := store.CreateHost(ctx, model.Host{
		Name:      "remote-mac",
		Type:      "agent",
		LanIP:     "192.168.1.99",
		TokenHash: auth.HashToken(rawToken),
	})
	if err != nil {
		t.Fatalf("CreateHost: %v", err)
	}

	hub := server.NewHub(store)
	prober := probe.NewProber(store, hub, 30)
	deps := &handlers.Deps{
		Store:    store,
		Hub:      hub,
		Prober:   prober,
		Limiter:  auth.NewRateLimiter(10, time.Minute),
		AuthMode: "none",
		Version:  "test",
	}

	ts := httptest.NewServer(server.NewRouter(deps))
	defer ts.Close()

	// Subscribe frontend WS client
	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/api/ws"
	clientWS, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial client ws: %v", err)
	}
	defer clientWS.Close()

	sockPath := startTestDockerSocket(t)
	runner := agent.NewRunner(config.AgentConfig{
		ServerURL:   ts.URL,
		Token:       rawToken,
		IntervalSec: 1,
		DockerHost:  "unix://" + sockPath,
	}, "test-agent")

	agentErrCh := make(chan error, 1)
	go func() {
		agentErrCh <- runner.Run(ctx)
	}()

	var gotStatus, gotMetrics, gotContainers bool
	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) && !(gotStatus && gotMetrics && gotContainers) {
		_ = clientWS.SetReadDeadline(time.Now().Add(3 * time.Second))
		_, raw, err := clientWS.ReadMessage()
		if err != nil {
			t.Fatalf("read client ws: %v", err)
		}
		var msg protocol.Message
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}
		switch msg.Type {
		case protocol.EventHostStatus:
			var ev protocol.HostStatusEvent
			if json.Unmarshal(msg.Payload, &ev) == nil && ev.HostID == host.ID && ev.Status == "online" {
				gotStatus = true
			}
		case protocol.EventHostMetrics:
			var m protocol.HostMetrics
			if json.Unmarshal(msg.Payload, &m) == nil && m.HostID == host.ID {
				gotMetrics = true
			}
		case protocol.EventHostContainers:
			var s protocol.DockerSnapshot
			if json.Unmarshal(msg.Payload, &s) == nil && s.HostID == host.ID && len(s.Containers) == 1 {
				gotContainers = true
			}
		}
	}

	if !gotStatus || !gotMetrics || !gotContainers {
		t.Fatalf("missing expected WS events: status=%v metrics=%v containers=%v", gotStatus, gotMetrics, gotContainers)
	}

	// Execute remote Docker restart command end-to-end
	res, err := hub.ExecuteDockerCommand(ctx, host.ID, "cont-1", "restart")
	if err != nil || !res.OK {
		t.Fatalf("ExecuteDockerCommand failed: res=%+v err=%v", res, err)
	}

	// Execute loopback HTTP request via remote Agent WebSocket tunnel end-to-end
	localTarget := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/serverinfo" {
			_, _ = w.Write([]byte(`{"version":"0.71.0"}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer localTarget.Close()

	httpRes, err := hub.ExecuteLocalHTTP(ctx, host.ID, protocol.LocalHTTPReq{
		Method: "GET",
		URL:    localTarget.URL + "/api/serverinfo",
	})
	if err != nil || httpRes.Error != "" || httpRes.StatusCode != 200 || !strings.Contains(string(httpRes.Body), `"0.71.0"`) {
		t.Fatalf("ExecuteLocalHTTP failed: res=%+v err=%v", httpRes, err)
	}

	// SSRF guard must reject non-loopback target over remote Agent too
	blockedRes, err := hub.ExecuteLocalHTTP(ctx, host.ID, protocol.LocalHTTPReq{
		Method: "GET",
		URL:    "http://169.254.169.254/latest/meta-data/",
	})
	if err != nil || blockedRes.Error == "" {
		t.Fatalf("expected SSRF block error over remote Agent, got res=%+v err=%v", blockedRes, err)
	}

	cancel()
	<-agentErrCh
}
