package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"xm-hub/internal/agent/docker"
	"xm-hub/internal/agent/sys"
	"xm-hub/internal/config"
	"xm-hub/internal/protocol"
)

// Runner maintains the reverse WebSocket connection to xmhub server and streams telemetry/Docker state.
type Runner struct {
	cfg     config.AgentConfig
	version string
	sysCol  *sys.Collector
	docker  *docker.Client
}

func NewRunner(cfg config.AgentConfig, version string) *Runner {
	if cfg.IntervalSec < 1 {
		cfg.IntervalSec = 2
	}
	return &Runner{
		cfg:     cfg,
		version: version,
		sysCol:  sys.NewCollector(version, "", cfg.LHMURL),
		docker:  docker.NewClient(cfg.DockerHost, cfg.DockerReadonly),
	}
}

// Run blocks until ctx is canceled, reconnecting with exponential backoff on disconnect.
func (r *Runner) Run(ctx context.Context) error {
	if strings.TrimSpace(r.cfg.ServerURL) == "" {
		return errors.New("XM_SERVER_URL / --server is required")
	}
	if strings.TrimSpace(r.cfg.Token) == "" {
		return errors.New("XM_AGENT_TOKEN / --token is required")
	}

	wsURL, err := normalizeWSURL(r.cfg.ServerURL)
	if err != nil {
		return fmt.Errorf("invalid server URL %q: %w", r.cfg.ServerURL, err)
	}

	backoff := time.Second
	const maxBackoff = 30 * time.Second

	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		start := time.Now()
		err := r.connectAndServe(ctx, wsURL)
		if ctx.Err() != nil {
			return ctx.Err()
		}

		if time.Since(start) > 5*time.Second {
			backoff = time.Second
		}
		log.Printf("[agent] disconnected (%v), reconnecting in %s", err, backoff)

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
		}
		backoff *= 2
		if backoff > maxBackoff {
			backoff = maxBackoff
		}
	}
}

func (r *Runner) connectAndServe(ctx context.Context, wsURL string) error {
	headers := http.Header{}
	headers.Set("Authorization", "Bearer "+r.cfg.Token)
	headers.Set("X-XM-Agent-Version", r.version)

	dialer := websocket.Dialer{
		HandshakeTimeout: 10 * time.Second,
	}
	conn, resp, err := dialer.DialContext(ctx, wsURL, headers)
	if err != nil {
		if resp != nil {
			_ = resp.Body.Close()
			return fmt.Errorf("dial %s failed (HTTP %d): %w", wsURL, resp.StatusCode, err)
		}
		return fmt.Errorf("dial %s failed: %w", wsURL, err)
	}
	defer conn.Close()

	var writeMu sync.Mutex
	sendMsg := func(msgType, reqID string, payload any) error {
		msg, err := protocol.NewMessage(msgType, reqID, time.Now().Unix(), payload)
		if err != nil {
			return err
		}
		writeMu.Lock()
		defer writeMu.Unlock()
		_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		return conn.WriteJSON(msg)
	}

	meta := r.sysCol.CollectMeta(ctx)
	dockerUp := r.docker.Ping(ctx)
	if err := sendMsg(protocol.MsgAgentHello, "", protocol.AgentHello{
		Meta:           meta,
		DockerEnabled:  dockerUp,
		DockerReadonly: r.docker.Readonly(),
	}); err != nil {
		return err
	}

	connCtx, cancelConn := context.WithCancel(ctx)
	defer cancelConn()

	// Unblock conn.ReadMessage immediately when context is canceled.
	stopAfter := context.AfterFunc(connCtx, func() {
		_ = conn.Close()
	})
	defer stopAfter()

	// Helper to send docker snapshot cleanly
	sendDockerSnapshot := func() {
		up := r.docker.Ping(connCtx)
		snap := protocol.DockerSnapshot{
			DockerEnabled:  up,
			DockerReadonly: r.docker.Readonly(),
			Containers:     []protocol.ContainerInfo{},
		}
		if up {
			if list, err := r.docker.ListContainers(connCtx); err == nil {
				snap.Containers = list
			}
		}
		if err := sendMsg(protocol.MsgDockerSnapshot, "", snap); err != nil {
			cancelConn()
		}
	}

	// Send initial metrics and docker snapshot immediately
	if err := sendMsg(protocol.MsgMetricReport, "", r.sysCol.CollectMetrics(connCtx)); err != nil {
		return err
	}
	sendDockerSnapshot()

	// Watch Docker events in background
	go r.docker.WatchEvents(connCtx, sendDockerSnapshot)

	// Periodic metric + docker calibration loop
	interval := time.Duration(r.cfg.IntervalSec) * time.Second
	if interval < time.Second {
		interval = 2 * time.Second
	}
	go func() {
		metricTicker := time.NewTicker(interval)
		dockerTicker := time.NewTicker(15 * time.Second)
		pingTicker := time.NewTicker(25 * time.Second)
		defer metricTicker.Stop()
		defer dockerTicker.Stop()
		defer pingTicker.Stop()

		for {
			select {
			case <-connCtx.Done():
				return
			case <-metricTicker.C:
				m := r.sysCol.CollectMetrics(connCtx)
				if err := sendMsg(protocol.MsgMetricReport, "", m); err != nil {
					cancelConn()
					return
				}
			case <-dockerTicker.C:
				sendDockerSnapshot()
			case <-pingTicker.C:
				if err := sendMsg(protocol.MsgPing, "", nil); err != nil {
					cancelConn()
					return
				}
			}
		}
	}()

	// Read server commands loop
	_ = conn.SetReadDeadline(time.Now().Add(65 * time.Second))
	conn.SetPongHandler(func(string) error {
		_ = conn.SetReadDeadline(time.Now().Add(65 * time.Second))
		return nil
	})

	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return err
		}
		_ = conn.SetReadDeadline(time.Now().Add(65 * time.Second))

		var msg protocol.Message
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}

		switch msg.Type {
		case protocol.MsgHelloAck:
			var ack protocol.HelloAck
			if err := json.Unmarshal(msg.Payload, &ack); err == nil {
				log.Printf("[agent] connected as host %s (interval=%ds)", ack.HostID, ack.IntervalSec)
			}
		case protocol.MsgPing:
			_ = sendMsg(protocol.MsgPong, msg.ReqID, nil)
		case protocol.MsgCommandExec:
			var cmd protocol.CommandExec
			if err := json.Unmarshal(msg.Payload, &cmd); err != nil {
				_ = sendMsg(protocol.MsgCommandResult, msg.ReqID, protocol.CommandResult{
					OK:    false,
					Error: "invalid command payload",
				})
				continue
			}
			go func(reqID string, c protocol.CommandExec) {
				err := r.docker.Action(connCtx, c.ContainerID, c.Action)
				res := protocol.CommandResult{
					OK:          err == nil,
					ContainerID: c.ContainerID,
					Action:      c.Action,
				}
				if err != nil {
					res.Error = err.Error()
				}
				_ = sendMsg(protocol.MsgCommandResult, reqID, res)
				if err == nil {
					sendDockerSnapshot()
				}
			}(msg.ReqID, cmd)
		case protocol.MsgLocalHTTPReq:
			var httpReq protocol.LocalHTTPReq
			if err := json.Unmarshal(msg.Payload, &httpReq); err != nil {
				_ = sendMsg(protocol.MsgLocalHTTPResp, msg.ReqID, protocol.LocalHTTPResp{
					Error: "invalid local_http payload",
				})
				continue
			}
			go func(reqID string, req protocol.LocalHTTPReq) {
				res := ExecuteLocalHTTP(connCtx, req)
				_ = sendMsg(protocol.MsgLocalHTTPResp, reqID, res)
			}(msg.ReqID, httpReq)
		case protocol.MsgDockerLogsReq:
			var logsReq protocol.DockerLogsReq
			if err := json.Unmarshal(msg.Payload, &logsReq); err != nil {
				_ = sendMsg(protocol.MsgDockerLogsResp, msg.ReqID, protocol.DockerLogsResp{
					Error: "invalid docker_logs payload",
				})
				continue
			}
			go func(reqID string, req protocol.DockerLogsReq) {
				logs, err := r.docker.Logs(connCtx, req.ContainerID, req.Tail)
				resp := protocol.DockerLogsResp{ContainerID: req.ContainerID, Logs: logs}
				if err != nil {
					resp.Error = err.Error()
				}
				_ = sendMsg(protocol.MsgDockerLogsResp, reqID, resp)
			}(msg.ReqID, logsReq)
		case protocol.MsgDockerStatsReq:
			go func(reqID string) {
				stats, err := r.docker.Stats(connCtx)
				resp := protocol.DockerStatsResp{Stats: stats}
				if err != nil {
					resp.Error = err.Error()
				}
				_ = sendMsg(protocol.MsgDockerStatsResp, reqID, resp)
			}(msg.ReqID)
		}
	}
}

func normalizeWSURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if !strings.Contains(raw, "://") {
		raw = "ws://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	switch strings.ToLower(u.Scheme) {
	case "http":
		u.Scheme = "ws"
	case "https":
		u.Scheme = "wss"
	case "ws", "wss":
	default:
		return "", fmt.Errorf("unsupported scheme %q", u.Scheme)
	}
	if u.Path == "" || u.Path == "/" {
		u.Path = "/api/agent/ws"
	}
	return u.String(), nil
}
