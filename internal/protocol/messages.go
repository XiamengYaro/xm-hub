package protocol

import "encoding/json"

// WebSocket message types between Server <-> Agent and Server -> Frontend.
const (
	MsgAgentHello     = "agent.hello"
	MsgHelloAck       = "agent.hello_ack"
	MsgMetricReport   = "metric.report"
	MsgDockerSnapshot = "docker.snapshot"
	MsgCommandExec    = "command.exec"
	MsgCommandResult  = "command.result"
	MsgDockerLogsReq  = "docker.logs.req"
	MsgDockerLogsResp = "docker.logs.resp"
	MsgDockerStatsReq  = "docker.stats.req"
	MsgDockerStatsResp = "docker.stats.resp"
	MsgLocalHTTPReq   = "local_http.req"
	MsgLocalHTTPResp  = "local_http.resp"
	MsgPing           = "ping"
	MsgPong           = "pong"

	EventHostStatus     = "host.status"
	EventHostMetrics    = "host.metrics"
	EventHostContainers = "host.containers"
	EventServiceProbe   = "service.probe"
)

// Message is the unified WebSocket envelope.
type Message struct {
	Type    string          `json:"type"`
	ReqID   string          `json:"req_id,omitempty"`
	TS      int64           `json:"ts"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

func NewMessage(msgType, reqID string, ts int64, payload any) (Message, error) {
	var raw json.RawMessage
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return Message{}, err
		}
		raw = b
	}
	return Message{
		Type:    msgType,
		ReqID:   reqID,
		TS:      ts,
		Payload: raw,
	}, nil
}

type HostMeta struct {
	OS              string `json:"os"`
	Platform        string `json:"platform"`
	PlatformVersion string `json:"platform_version"`
	Arch            string `json:"arch"`
	Hostname        string `json:"hostname"`
	CPUModel        string `json:"cpu_model"`
	CPUCores        int    `json:"cpu_cores"`
	AgentVersion    string `json:"agent_version"`
	LanIP           string `json:"lan_ip,omitempty"`
}

type DiskMetric struct {
	Mount      string  `json:"mount"`
	Device     string  `json:"device"`
	FSType     string  `json:"fstype"`
	UsedBytes  uint64  `json:"used_bytes"`
	TotalBytes uint64  `json:"total_bytes"`
	UsedPct    float64 `json:"used_pct"`
}

type HostMetrics struct {
	HostID    string       `json:"host_id,omitempty"`
	CPUPct    float64      `json:"cpu_pct"`
	CPUCores  int          `json:"cpu_cores"`
	Load1     float64      `json:"load1"`
	MemUsed   uint64       `json:"mem_used"`
	MemTotal  uint64       `json:"mem_total"`
	MemPct    float64      `json:"mem_pct"`
	DiskPct   float64      `json:"disk_pct"`
	Disks     []DiskMetric `json:"disks"`
	NetRxBps  uint64       `json:"net_rx_bps"`
	NetTxBps  uint64       `json:"net_tx_bps"`
	UptimeSec uint64       `json:"uptime_sec"`
	TempC     *float64     `json:"temp_c,omitempty"`
	TS        int64        `json:"ts"`
}

type PortMapping struct {
	IP          string `json:"ip,omitempty"`
	PrivatePort uint16 `json:"private_port"`
	PublicPort  uint16 `json:"public_port,omitempty"`
	Type        string `json:"type"`
}

type XMDockerMeta struct {
	Enable      bool   `json:"enable"`
	Name        string `json:"name,omitempty"`
	Group       string `json:"group,omitempty"`
	Icon        string `json:"icon,omitempty"`
	URLInternal string `json:"url_internal,omitempty"`
	URLExternal string `json:"url_external,omitempty"`
	Protected   bool   `json:"protected,omitempty"`
}

type ContainerInfo struct {
	ID               string            `json:"id"`
	ShortID          string            `json:"short_id"`
	Name             string            `json:"name"`
	Image            string            `json:"image"`
	State            string            `json:"state"`
	Status           string            `json:"status"`
	Created          int64             `json:"created"`
	Ports            []PortMapping     `json:"ports"`
	Labels           map[string]string `json:"labels,omitempty"`
	Protected        bool              `json:"protected"`
	XMMeta           *XMDockerMeta     `json:"xm_meta,omitempty"`
	AdoptedServiceID string            `json:"adopted_service_id,omitempty"`
}

type AgentHello struct {
	Meta           HostMeta `json:"meta"`
	DockerEnabled  bool     `json:"docker_enabled"`
	DockerReadonly bool     `json:"docker_readonly"`
}

type HelloAck struct {
	HostID      string `json:"host_id"`
	IntervalSec int    `json:"interval_sec"`
}

type DockerSnapshot struct {
	HostID         string          `json:"host_id,omitempty"`
	DockerEnabled  bool            `json:"docker_enabled"`
	DockerReadonly bool            `json:"docker_readonly"`
	Containers     []ContainerInfo `json:"containers"`
}

type CommandExec struct {
	Action      string `json:"action"` // start | stop | restart
	ContainerID string `json:"container_id"`
}

type CommandResult struct {
	OK          bool   `json:"ok"`
	Error       string `json:"error,omitempty"`
	ContainerID string `json:"container_id"`
	Action      string `json:"action"`
}

type HostStatusEvent struct {
	HostID         string    `json:"host_id"`
	Status         string    `json:"status"` // online | offline
	LastSeenAt     int64     `json:"last_seen_at"`
	DockerEnabled  bool      `json:"docker_enabled"`
	DockerReadonly bool      `json:"docker_readonly"`
	Meta           *HostMeta `json:"meta,omitempty"`
}

type ProbeResult struct {
	ServiceID    string `json:"service_id"`
	Up           bool   `json:"up"`
	LatencyMs    int64  `json:"latency_ms"`
	StatusCode   int    `json:"status_code,omitempty"`
	CertDaysLeft *int   `json:"cert_days_left,omitempty"`
	CertNotAfter string `json:"cert_not_after,omitempty"`
	CheckedAt    int64  `json:"checked_at"`
	Error        string `json:"error,omitempty"`
}

// LocalHTTPReq instructs an Agent (or local bridge) to perform a strictly loopback-only HTTP request.
type LocalHTTPReq struct {
	Method     string            `json:"method"`
	URL        string            `json:"url"`
	Headers    map[string]string `json:"headers,omitempty"`
	Body       []byte            `json:"body,omitempty"`
	TimeoutSec int               `json:"timeout_sec,omitempty"`
}

// LocalHTTPResp returns the result of a loopback-only HTTP call executed by an Agent.
type LocalHTTPResp struct {
	StatusCode int               `json:"status_code"`
	Headers    map[string]string `json:"headers,omitempty"`
	Body       []byte            `json:"body,omitempty"`
	Error      string            `json:"error,omitempty"`
}

type DockerLogsReq struct {
	ContainerID string `json:"container_id"`
	Tail        int    `json:"tail"`
}

type DockerLogsResp struct {
	ContainerID string `json:"container_id"`
	Logs        string `json:"logs"`
	Error       string `json:"error,omitempty"`
}

type ContainerStat struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	CPUPct   float64 `json:"cpu_pct"`
	MemUsed  uint64  `json:"mem_used"`
	MemLimit uint64  `json:"mem_limit"`
	MemPct   float64 `json:"mem_pct"`
	NetRx    uint64  `json:"net_rx"`
	NetTx    uint64  `json:"net_tx"`
}

type DockerStatsResp struct {
	Stats []ContainerStat `json:"stats"`
	Error string          `json:"error,omitempty"`
}
