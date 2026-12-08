package server

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"xm-hub/internal/agent"
	"xm-hub/internal/db"
	"xm-hub/internal/model"
	"xm-hub/internal/protocol"
)

type wsClient struct {
	conn *websocket.Conn
	send chan []byte
}

type agentConn struct {
	hostID  string
	conn    *websocket.Conn
	writeMu sync.Mutex
}

func (a *agentConn) writeJSON(v any) error {
	a.writeMu.Lock()
	defer a.writeMu.Unlock()
	_ = a.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	return a.conn.WriteJSON(v)
}

// Hub coordinates frontend WebSocket subscribers, remote agent sessions, local bridge, and live telemetry caches.
type Hub struct {
	store *db.Store

	mu             sync.RWMutex
	clients        map[*wsClient]struct{}
	agents         map[string]*agentConn
	localExecutors map[string]func(ctx context.Context, cmd protocol.CommandExec) protocol.CommandResult
	localDocker    map[string]agent.LocalDockerCaller

	liveMetrics    map[string]protocol.HostMetrics
	liveContainers map[string]protocol.DockerSnapshot
	liveProbes     map[string]protocol.ProbeResult
	pendingCmds    map[string]chan protocol.CommandResult
	pendingHTTP    map[string]chan protocol.LocalHTTPResp
	pendingLogs    map[string]chan protocol.DockerLogsResp
	pendingStats   map[string]chan protocol.DockerStatsResp
}

func NewHub(store *db.Store) *Hub {
	return &Hub{
		store:          store,
		clients:        make(map[*wsClient]struct{}),
		agents:         make(map[string]*agentConn),
		localExecutors: make(map[string]func(ctx context.Context, cmd protocol.CommandExec) protocol.CommandResult),
		localDocker:    make(map[string]agent.LocalDockerCaller),
		liveMetrics:    make(map[string]protocol.HostMetrics),
		liveContainers: make(map[string]protocol.DockerSnapshot),
		liveProbes:     make(map[string]protocol.ProbeResult),
		pendingCmds:    make(map[string]chan protocol.CommandResult),
		pendingHTTP:    make(map[string]chan protocol.LocalHTTPResp),
		pendingLogs:    make(map[string]chan protocol.DockerLogsResp),
		pendingStats:   make(map[string]chan protocol.DockerStatsResp),
	}
}

// StartBackgroundLoops starts periodic metric sampling into SQLite and 24h retention pruning.
func (h *Hub) StartBackgroundLoops(ctx context.Context) {
	go func() {
		sampleTicker := time.NewTicker(60 * time.Second)
		pruneTicker := time.NewTicker(1 * time.Hour)
		defer sampleTicker.Stop()
		defer pruneTicker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-sampleTicker.C:
				h.flushMetricSamples(ctx)
			case <-pruneTicker.C:
				cutoff := time.Now().Add(-24 * time.Hour).Unix()
				if err := h.store.PruneOldMetricSamples(ctx, cutoff); err != nil {
					log.Printf("[hub] prune old samples error: %v", err)
				}
				_ = h.store.DeleteExpiredSessions(ctx)
			}
		}
	}()
}

func (h *Hub) flushMetricSamples(ctx context.Context) {
	h.mu.RLock()
	snapshot := make(map[string]protocol.HostMetrics, len(h.liveMetrics))
	for id, m := range h.liveMetrics {
		// Only sample hosts that are currently online
		_, hasAgent := h.agents[id]
		_, hasLocal := h.localExecutors[id]
		if hasAgent || hasLocal {
			snapshot[id] = m
		}
	}
	h.mu.RUnlock()

	nowUnix := time.Now().Unix()
	for hostID, m := range snapshot {
		var temp float64
		if m.TempC != nil {
			temp = *m.TempC
		}
		if err := h.store.InsertMetricSample(ctx, model.HostMetricSample{
			HostID:   hostID,
			CPUPct:   m.CPUPct,
			MemPct:   m.MemPct,
			DiskPct:  m.DiskPct,
			NetRxBps: m.NetRxBps,
			NetTxBps: m.NetTxBps,
			TempC:    temp,
			TSUnix:   nowUnix,
		}); err != nil {
			log.Printf("[hub] insert metric sample for %s failed: %v", hostID, err)
		}
	}
}

// --- Frontend WS Client Management ---

func (h *Hub) AddClient(conn *websocket.Conn) *wsClient {
	c := &wsClient{
		conn: conn,
		send: make(chan []byte, 128),
	}
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()

	go h.writePump(c)
	return c
}

func (h *Hub) RemoveClient(c *wsClient) {
	h.mu.Lock()
	if _, ok := h.clients[c]; ok {
		delete(h.clients, c)
		close(c.send)
	}
	h.mu.Unlock()
	_ = c.conn.Close()
}

func (h *Hub) writePump(c *wsClient) {
	ticker := time.NewTicker(25 * time.Second)
	defer func() {
		ticker.Stop()
		h.RemoveClient(c)
	}()
	for {
		select {
		case data, ok := <-c.send:
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (h *Hub) Broadcast(msgType string, payload any) {
	msg, err := protocol.NewMessage(msgType, "", time.Now().Unix(), payload)
	if err != nil {
		return
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	h.mu.RLock()
	clients := make([]*wsClient, 0, len(h.clients))
	for c := range h.clients {
		clients = append(clients, c)
	}
	h.mu.RUnlock()

	for _, c := range clients {
		select {
		case c.send <- data:
		default:
			// Slow consumer: drop client rather than blocking hub
			go h.RemoveClient(c)
		}
	}
}

// --- LocalSink & Remote Agent Ingestion ---

func (h *Hub) RegisterLocalExecutor(hostID string, exec func(ctx context.Context, cmd protocol.CommandExec) protocol.CommandResult) {
	h.mu.Lock()
	h.localExecutors[hostID] = exec
	h.mu.Unlock()
}

func (h *Hub) RegisterLocalDocker(hostID string, caller agent.LocalDockerCaller) {
	h.mu.Lock()
	h.localDocker[hostID] = caller
	h.mu.Unlock()
}

func (h *Hub) UpdateLocalStatus(hostID string, status string, dockerEnabled, dockerReadonly bool, meta protocol.HostMeta) {
	if err := h.store.MarkHostStatus(context.Background(), hostID, status, dockerEnabled, dockerReadonly, &meta); err != nil {
		log.Printf("[hub] mark local status error: %v", err)
	}
	h.Broadcast(protocol.EventHostStatus, protocol.HostStatusEvent{
		HostID:         hostID,
		Status:         status,
		LastSeenAt:     time.Now().Unix(),
		DockerEnabled:  dockerEnabled,
		DockerReadonly: dockerReadonly,
		Meta:           &meta,
	})
}

func (h *Hub) RegisterAgent(hostID string, conn *websocket.Conn, hello protocol.AgentHello) *agentConn {
	ac := &agentConn{hostID: hostID, conn: conn}

	h.mu.Lock()
	old := h.agents[hostID]
	h.agents[hostID] = ac
	h.mu.Unlock()

	if old != nil && old.conn != conn {
		_ = old.conn.Close()
	}

	if err := h.store.MarkHostStatus(context.Background(), hostID, "online", hello.DockerEnabled, hello.DockerReadonly, &hello.Meta); err != nil {
		log.Printf("[hub] mark agent online error: %v", err)
	}

	h.Broadcast(protocol.EventHostStatus, protocol.HostStatusEvent{
		HostID:         hostID,
		Status:         "online",
		LastSeenAt:     time.Now().Unix(),
		DockerEnabled:  hello.DockerEnabled,
		DockerReadonly: hello.DockerReadonly,
		Meta:           &hello.Meta,
	})

	ack, err := protocol.NewMessage(protocol.MsgHelloAck, "", time.Now().Unix(), protocol.HelloAck{
		HostID:      hostID,
		IntervalSec: 2,
	})
	if err == nil {
		_ = ac.writeJSON(ack)
	}

	return ac
}

func (h *Hub) UnregisterAgent(hostID string, ac *agentConn) {
	h.mu.Lock()
	current := h.agents[hostID]
	isCurrent := current == ac
	if isCurrent {
		delete(h.agents, hostID)
	}
	h.mu.Unlock()

	if !isCurrent {
		return
	}

	_ = h.store.MarkHostStatus(context.Background(), hostID, "offline", false, false, nil)
	h.Broadcast(protocol.EventHostStatus, protocol.HostStatusEvent{
		HostID:     hostID,
		Status:     "offline",
		LastSeenAt: time.Now().Unix(),
	})
}

func (h *Hub) IngestMetrics(hostID string, m protocol.HostMetrics) {
	m.HostID = hostID
	if m.TS == 0 {
		m.TS = time.Now().Unix()
	}
	h.mu.Lock()
	h.liveMetrics[hostID] = m
	h.mu.Unlock()

	h.Broadcast(protocol.EventHostMetrics, m)
}

func (h *Hub) IngestContainers(hostID string, snap protocol.DockerSnapshot) {
	snap.HostID = hostID
	if snap.Containers == nil {
		snap.Containers = []protocol.ContainerInfo{}
	}

	h.mu.Lock()
	prev, hadPrev := h.liveContainers[hostID]
	h.liveContainers[hostID] = snap
	h.mu.Unlock()

	if !hadPrev || prev.DockerEnabled != snap.DockerEnabled || prev.DockerReadonly != snap.DockerReadonly {
		_ = h.store.MarkHostStatus(context.Background(), hostID, "online", snap.DockerEnabled, snap.DockerReadonly, nil)
		h.Broadcast(protocol.EventHostStatus, protocol.HostStatusEvent{
			HostID:         hostID,
			Status:         "online",
			LastSeenAt:     time.Now().Unix(),
			DockerEnabled:  snap.DockerEnabled,
			DockerReadonly: snap.DockerReadonly,
		})
	}

	h.Broadcast(protocol.EventHostContainers, snap)
}

func (h *Hub) HandleCommandResult(reqID string, res protocol.CommandResult) {
	if reqID == "" {
		return
	}
	h.mu.Lock()
	ch, ok := h.pendingCmds[reqID]
	if ok {
		delete(h.pendingCmds, reqID)
	}
	h.mu.Unlock()
	if ok {
		ch <- res
		close(ch)
	}
}

// ExecuteDockerCommand routes start/stop/restart either to local bridge or connected remote Agent.
func (h *Hub) ExecuteDockerCommand(ctx context.Context, hostID, containerID, action string) (protocol.CommandResult, error) {
	h.mu.RLock()
	localExec, isLocal := h.localExecutors[hostID]
	ac := h.agents[hostID]
	h.mu.RUnlock()

	cmd := protocol.CommandExec{
		Action:      action,
		ContainerID: containerID,
	}

	if isLocal {
		res := localExec(ctx, cmd)
		return res, nil
	}
	if ac == nil {
		return protocol.CommandResult{}, errors.New("host agent is offline")
	}

	reqID := uuid.NewString()
	ch := make(chan protocol.CommandResult, 1)

	h.mu.Lock()
	h.pendingCmds[reqID] = ch
	h.mu.Unlock()

	defer func() {
		h.mu.Lock()
		delete(h.pendingCmds, reqID)
		h.mu.Unlock()
	}()

	msg, err := protocol.NewMessage(protocol.MsgCommandExec, reqID, time.Now().Unix(), cmd)
	if err != nil {
		return protocol.CommandResult{}, err
	}
	if err := ac.writeJSON(msg); err != nil {
		return protocol.CommandResult{}, err
	}

	waitCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	select {
	case res := <-ch:
		return res, nil
	case <-waitCtx.Done():
		return protocol.CommandResult{}, errors.New("timed out waiting for agent response")
	}
}

func (h *Hub) HandleDockerLogsResp(reqID string, res protocol.DockerLogsResp) {
	if reqID == "" {
		return
	}
	h.mu.Lock()
	ch, ok := h.pendingLogs[reqID]
	if ok {
		delete(h.pendingLogs, reqID)
	}
	h.mu.Unlock()
	if ok {
		ch <- res
		close(ch)
	}
}

// ExecuteDockerLogs fetches recent logs for a container on the local host or an online remote Agent.
func (h *Hub) ExecuteDockerLogs(ctx context.Context, hostID, containerID string, tail int) (protocol.DockerLogsResp, error) {
	h.mu.RLock()
	caller, isLocal := h.localDocker[hostID]
	ac := h.agents[hostID]
	h.mu.RUnlock()

	if isLocal && caller != nil {
		logs, err := caller.Logs(ctx, containerID, tail)
		resp := protocol.DockerLogsResp{ContainerID: containerID, Logs: logs}
		if err != nil {
			resp.Error = err.Error()
		}
		return resp, err
	}
	if ac == nil {
		return protocol.DockerLogsResp{}, errors.New("host agent is offline")
	}

	reqID := uuid.NewString()
	ch := make(chan protocol.DockerLogsResp, 1)
	h.mu.Lock()
	h.pendingLogs[reqID] = ch
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		delete(h.pendingLogs, reqID)
		h.mu.Unlock()
	}()

	msg, err := protocol.NewMessage(protocol.MsgDockerLogsReq, reqID, time.Now().Unix(), protocol.DockerLogsReq{
		ContainerID: containerID,
		Tail:        tail,
	})
	if err != nil {
		return protocol.DockerLogsResp{}, err
	}
	if err := ac.writeJSON(msg); err != nil {
		return protocol.DockerLogsResp{}, err
	}

	waitCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	select {
	case res := <-ch:
		if res.Error != "" {
			return res, errors.New(res.Error)
		}
		return res, nil
	case <-waitCtx.Done():
		return protocol.DockerLogsResp{}, errors.New("timed out waiting for container logs")
	}
}

func (h *Hub) HandleDockerStatsResp(reqID string, res protocol.DockerStatsResp) {
	if reqID == "" {
		return
	}
	h.mu.Lock()
	ch, ok := h.pendingStats[reqID]
	if ok {
		delete(h.pendingStats, reqID)
	}
	h.mu.Unlock()
	if ok {
		ch <- res
		close(ch)
	}
}

// ExecuteDockerStats fetches live CPU/mem/network stats for running containers on a host.
func (h *Hub) ExecuteDockerStats(ctx context.Context, hostID string) (protocol.DockerStatsResp, error) {
	h.mu.RLock()
	caller, isLocal := h.localDocker[hostID]
	ac := h.agents[hostID]
	h.mu.RUnlock()

	if isLocal && caller != nil {
		stats, err := caller.Stats(ctx)
		resp := protocol.DockerStatsResp{Stats: stats}
		if err != nil {
			resp.Error = err.Error()
		}
		return resp, err
	}
	if ac == nil {
		return protocol.DockerStatsResp{}, errors.New("host agent is offline")
	}

	reqID := uuid.NewString()
	ch := make(chan protocol.DockerStatsResp, 1)
	h.mu.Lock()
	h.pendingStats[reqID] = ch
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		delete(h.pendingStats, reqID)
		h.mu.Unlock()
	}()

	msg, err := protocol.NewMessage(protocol.MsgDockerStatsReq, reqID, time.Now().Unix(), struct{}{})
	if err != nil {
		return protocol.DockerStatsResp{}, err
	}
	if err := ac.writeJSON(msg); err != nil {
		return protocol.DockerStatsResp{}, err
	}

	waitCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	select {
	case res := <-ch:
		if res.Error != "" {
			return res, errors.New(res.Error)
		}
		return res, nil
	case <-waitCtx.Done():
		return protocol.DockerStatsResp{}, errors.New("timed out waiting for container stats")
	}
}

func (h *Hub) HandleLocalHTTPResp(reqID string, res protocol.LocalHTTPResp) {
	if reqID == "" {
		return
	}
	h.mu.Lock()
	ch, ok := h.pendingHTTP[reqID]
	if ok {
		delete(h.pendingHTTP, reqID)
	}
	h.mu.Unlock()
	if ok {
		ch <- res
		close(ch)
	}
}

// ExecuteLocalHTTP executes a strictly loopback-only HTTP request locally or through an online remote Agent.
func (h *Hub) ExecuteLocalHTTP(ctx context.Context, hostID string, req protocol.LocalHTTPReq) (protocol.LocalHTTPResp, error) {
	if hostID == "" || hostID == "local" {
		res := agent.ExecuteLocalHTTP(ctx, req)
		return res, nil
	}

	h.mu.RLock()
	ac := h.agents[hostID]
	h.mu.RUnlock()
	if ac == nil {
		return protocol.LocalHTTPResp{}, errors.New("host agent is offline")
	}

	reqID := uuid.NewString()
	ch := make(chan protocol.LocalHTTPResp, 1)

	h.mu.Lock()
	h.pendingHTTP[reqID] = ch
	h.mu.Unlock()

	defer func() {
		h.mu.Lock()
		delete(h.pendingHTTP, reqID)
		h.mu.Unlock()
	}()

	msg, err := protocol.NewMessage(protocol.MsgLocalHTTPReq, reqID, time.Now().Unix(), req)
	if err != nil {
		return protocol.LocalHTTPResp{}, err
	}
	if err := ac.writeJSON(msg); err != nil {
		return protocol.LocalHTTPResp{}, err
	}

	waitCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	select {
	case res := <-ch:
		return res, nil
	case <-waitCtx.Done():
		return protocol.LocalHTTPResp{}, errors.New("timed out waiting for agent HTTP proxy response")
	}
}

// --- Snapshot Read Helpers ---

func (h *Hub) GetLiveMetrics(hostID string) (*protocol.HostMetrics, bool) {
	h.mu.RLock()
	m, ok := h.liveMetrics[hostID]
	h.mu.RUnlock()
	if !ok {
		return nil, false
	}
	cp := m
	return &cp, true
}

func (h *Hub) GetLiveContainers(hostID string) (protocol.DockerSnapshot, bool) {
	h.mu.RLock()
	s, ok := h.liveContainers[hostID]
	h.mu.RUnlock()
	return s, ok
}

func (h *Hub) UpdateProbeResult(res protocol.ProbeResult) {
	h.mu.Lock()
	h.liveProbes[res.ServiceID] = res
	h.mu.Unlock()
	h.Broadcast(protocol.EventServiceProbe, res)
}

func (h *Hub) GetAllProbes() map[string]protocol.ProbeResult {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make(map[string]protocol.ProbeResult, len(h.liveProbes))
	for k, v := range h.liveProbes {
		out[k] = v
	}
	return out
}

func (h *Hub) EnrichHosts(hosts []model.Host) []model.Host {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for i := range hosts {
		if m, ok := h.liveMetrics[hosts[i].ID]; ok {
			cp := m
			hosts[i].Metrics = &cp
		}
		if c, ok := h.liveContainers[hosts[i].ID]; ok {
			hosts[i].ContainersCnt = len(c.Containers)
		}
	}
	return hosts
}

// DisconnectAgent closes any active WebSocket session for hostID (used on token rotation or host deletion).
func (h *Hub) DisconnectAgent(hostID string) {
	h.mu.Lock()
	ac := h.agents[hostID]
	if ac != nil {
		delete(h.agents, hostID)
	}
	h.mu.Unlock()
	if ac != nil {
		_ = ac.conn.Close()
		_ = h.store.MarkHostStatus(context.Background(), hostID, "offline", false, false, nil)
		h.Broadcast(protocol.EventHostStatus, protocol.HostStatusEvent{
			HostID:     hostID,
			Status:     "offline",
			LastSeenAt: time.Now().Unix(),
		})
	}
}

// ServeClientWS registers a frontend WebSocket client and pumps incoming control frames until closed.
func (h *Hub) ServeClientWS(conn *websocket.Conn) {
	client := h.AddClient(conn)
	defer h.RemoveClient(client)

	_ = conn.SetReadDeadline(time.Now().Add(70 * time.Second))
	conn.SetPongHandler(func(string) error {
		_ = conn.SetReadDeadline(time.Now().Add(70 * time.Second))
		return nil
	})

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			return
		}
		_ = conn.SetReadDeadline(time.Now().Add(70 * time.Second))
	}
}

// ServeAgentWS processes the agent.hello handshake and reads live telemetry/docker/command frames from a remote Agent.
func (h *Hub) ServeAgentWS(ctx context.Context, hostID string, conn *websocket.Conn) {
	defer conn.Close()
	stopAfter := context.AfterFunc(ctx, func() {
		_ = conn.Close()
	})
	defer stopAfter()

	_ = conn.SetReadDeadline(time.Now().Add(70 * time.Second))
	conn.SetPongHandler(func(string) error {
		_ = conn.SetReadDeadline(time.Now().Add(70 * time.Second))
		return nil
	})

	var ac *agentConn

	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			break
		}
		_ = conn.SetReadDeadline(time.Now().Add(70 * time.Second))

		var msg protocol.Message
		if err := json.Unmarshal(data, &msg); err != nil {
			continue
		}

		switch msg.Type {
		case protocol.MsgAgentHello:
			var hello protocol.AgentHello
			if err := json.Unmarshal(msg.Payload, &hello); err == nil {
				ac = h.RegisterAgent(hostID, conn, hello)
			}
		case protocol.MsgMetricReport:
			if ac == nil {
				ac = h.RegisterAgent(hostID, conn, protocol.AgentHello{})
			}
			var m protocol.HostMetrics
			if err := json.Unmarshal(msg.Payload, &m); err == nil {
				h.IngestMetrics(hostID, m)
			}
		case protocol.MsgDockerSnapshot:
			if ac == nil {
				ac = h.RegisterAgent(hostID, conn, protocol.AgentHello{})
			}
			var snap protocol.DockerSnapshot
			if err := json.Unmarshal(msg.Payload, &snap); err == nil {
				h.IngestContainers(hostID, snap)
			}
		case protocol.MsgCommandResult:
			var res protocol.CommandResult
			if err := json.Unmarshal(msg.Payload, &res); err == nil {
				h.HandleCommandResult(msg.ReqID, res)
			}
		case protocol.MsgLocalHTTPResp:
			var res protocol.LocalHTTPResp
			if err := json.Unmarshal(msg.Payload, &res); err == nil {
				h.HandleLocalHTTPResp(msg.ReqID, res)
			}
		case protocol.MsgDockerLogsResp:
			var res protocol.DockerLogsResp
			if err := json.Unmarshal(msg.Payload, &res); err == nil {
				h.HandleDockerLogsResp(msg.ReqID, res)
			}
		case protocol.MsgDockerStatsResp:
			var res protocol.DockerStatsResp
			if err := json.Unmarshal(msg.Payload, &res); err == nil {
				h.HandleDockerStatsResp(msg.ReqID, res)
			}
		case protocol.MsgPing:
			if ac != nil {
				if pong, err := protocol.NewMessage(protocol.MsgPong, msg.ReqID, time.Now().Unix(), nil); err == nil {
					_ = ac.writeJSON(pong)
				}
			}
		}
	}

	if ac != nil {
		h.UnregisterAgent(hostID, ac)
	}
}

