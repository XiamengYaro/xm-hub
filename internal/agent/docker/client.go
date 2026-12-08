package docker

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"xm-hub/internal/protocol"
)

// Client is a lightweight Docker Engine REST API client over Unix socket, Named Pipe, or TCP.
type Client struct {
	baseURL  string
	http     *http.Client
	readonly bool
	selfID   string
}

// NewClient constructs a Docker client; if dockerHost is empty, OS-specific auto-detection is used.
func NewClient(dockerHost string, readonly bool) *Client {
	baseURL, hc := buildHTTPClient(dockerHost)
	return &Client{
		baseURL:  baseURL,
		http:     hc,
		readonly: readonly,
		selfID:   detectSelfContainerID(),
	}
}

func (c *Client) Readonly() bool {
	return c.readonly
}

// Ping checks whether the Docker daemon is reachable.
func (c *Client) Ping(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/_ping", nil)
	if err != nil {
		return false
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 300
}

type rawContainer struct {
	ID      string            `json:"Id"`
	Names   []string          `json:"Names"`
	Image   string            `json:"Image"`
	State   string            `json:"State"`
	Status  string            `json:"Status"`
	Created int64             `json:"Created"`
	Ports   []rawPort         `json:"Ports"`
	Labels  map[string]string `json:"Labels"`
}

type rawPort struct {
	IP          string `json:"IP"`
	PrivatePort uint16 `json:"PrivatePort"`
	PublicPort  uint16 `json:"PublicPort"`
	Type        string `json:"Type"`
}

type rawContainerInspect struct {
	ID     string `json:"Id"`
	Config struct {
		Labels map[string]string `json:"Labels"`
	} `json:"Config"`
}

// ListContainers returns all containers (running and stopped) with xm.* metadata parsed.
func (c *Client) ListContainers(ctx context.Context) ([]protocol.ContainerInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/containers/json?all=1", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("docker list containers status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var raw []rawContainer
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}

	out := make([]protocol.ContainerInfo, 0, len(raw))
	for _, rc := range raw {
		name := rc.ID
		if len(rc.Names) > 0 {
			name = strings.TrimPrefix(rc.Names[0], "/")
		}
		shortID := rc.ID
		if len(shortID) > 12 {
			shortID = shortID[:12]
		}

		ports := make([]protocol.PortMapping, 0, len(rc.Ports))
		for _, p := range rc.Ports {
			ports = append(ports, protocol.PortMapping{
				IP:          p.IP,
				PrivatePort: p.PrivatePort,
				PublicPort:  p.PublicPort,
				Type:        p.Type,
			})
		}

		xmMeta := parseXMLabels(rc.Labels)
		protected := c.isSelf(rc.ID) || (xmMeta != nil && xmMeta.Protected)

		out = append(out, protocol.ContainerInfo{
			ID:        rc.ID,
			ShortID:   shortID,
			Name:      name,
			Image:     rc.Image,
			State:     rc.State,
			Status:    rc.Status,
			Created:   rc.Created,
			Ports:     ports,
			Labels:    rc.Labels,
			Protected: protected,
			XMMeta:    xmMeta,
		})
	}
	return out, nil
}

// Action performs start, stop, or restart on a container while enforcing readonly and protection rules.
func (c *Client) Action(ctx context.Context, containerID, action string) error {
	if c.readonly {
		return errors.New("docker is configured in readonly mode")
	}
	switch action {
	case "start", "stop", "restart":
	default:
		return fmt.Errorf("unsupported docker action: %s", action)
	}

	if action == "stop" || action == "restart" {
		if c.isSelf(containerID) {
			return errors.New("cannot stop or restart protected xm-hub container")
		}
		if protected, err := c.inspectProtected(ctx, containerID); err == nil && protected {
			return errors.New("container is protected by xm.protected=true")
		}
	}

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	endpoint := fmt.Sprintf("%s/containers/%s/%s", c.baseURL, url.PathEscape(containerID), action)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, nil)
	if err != nil {
		return err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotModified {
		return nil
	}
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("docker %s failed (%d): %s", action, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

// WatchEvents subscribes to Docker container events and calls onChange (debounced) until ctx is canceled.
func (c *Client) WatchEvents(ctx context.Context, onChange func()) {
	filter := url.QueryEscape(`{"type":["container"]}`)
	streamURL := c.baseURL + "/events?filters=" + filter

	var mu sync.Mutex
	var timer *time.Timer
	trigger := func() {
		mu.Lock()
		defer mu.Unlock()
		if timer != nil {
			timer.Stop()
		}
		timer = time.AfterFunc(300*time.Millisecond, func() {
			if ctx.Err() == nil {
				onChange()
			}
		})
	}

	for {
		if ctx.Err() != nil {
			return
		}
		if !c.Ping(ctx) {
			select {
			case <-ctx.Done():
				return
			case <-time.After(10 * time.Second):
				continue
			}
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, streamURL, nil)
		if err != nil {
			return
		}
		resp, err := c.http.Do(req)
		if err != nil {
			select {
			case <-ctx.Done():
				return
			case <-time.After(5 * time.Second):
				continue
			}
		}

		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			if len(strings.TrimSpace(scanner.Text())) > 0 {
				trigger()
			}
		}
		_ = resp.Body.Close()

		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
}

func (c *Client) inspectProtected(ctx context.Context, containerID string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	endpoint := fmt.Sprintf("%s/containers/%s/json", c.baseURL, url.PathEscape(containerID))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return false, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return false, fmt.Errorf("inspect status %d", resp.StatusCode)
	}
	var info rawContainerInspect
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return false, err
	}
	if c.isSelf(info.ID) {
		return true, nil
	}
	return strings.EqualFold(info.Config.Labels["xm.protected"], "true"), nil
}

func (c *Client) isSelf(containerID string) bool {
	if c.selfID == "" || containerID == "" {
		return false
	}
	return strings.HasPrefix(containerID, c.selfID) || strings.HasPrefix(c.selfID, containerID)
}

func parseXMLabels(labels map[string]string) *protocol.XMDockerMeta {
	if len(labels) == 0 {
		return nil
	}
	var found bool
	meta := &protocol.XMDockerMeta{}
	for k := range labels {
		if strings.HasPrefix(k, "xm.") {
			found = true
			break
		}
	}
	if !found {
		return nil
	}
	meta.Enable = strings.EqualFold(labels["xm.enable"], "true")
	meta.Name = labels["xm.name"]
	meta.Group = labels["xm.group"]
	meta.Icon = labels["xm.icon"]
	meta.URLInternal = labels["xm.url.internal"]
	meta.URLExternal = labels["xm.url.external"]
	meta.Protected = strings.EqualFold(labels["xm.protected"], "true")
	return meta
}

// Logs fetches recent container logs (stdout+stderr with timestamps) and strips Docker multiplex framing if present.
func (c *Client) Logs(ctx context.Context, containerID string, tail int) (string, error) {
	if tail <= 0 {
		tail = 200
	}
	if tail > 1000 {
		tail = 1000
	}
	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	endpoint := fmt.Sprintf("%s/containers/%s/logs?stdout=1&stderr=1&timestamps=1&tail=%d",
		c.baseURL, url.PathEscape(containerID), tail)
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("docker logs failed (%d): %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	return decodeDockerLogStream(raw), nil
}

func decodeDockerLogStream(raw []byte) string {
	if len(raw) < 8 {
		return string(raw)
	}
	// Check if raw starts with Docker 8-byte multiplex header: [1|2|3, 0, 0, 0, uint32_be_len]
	isMultiplex := func(b []byte) (int, bool) {
		if len(b) < 8 {
			return 0, false
		}
		if (b[0] == 1 || b[0] == 2 || b[0] == 3) && b[1] == 0 && b[2] == 0 && b[3] == 0 {
			sz := int(binary.BigEndian.Uint32(b[4:8]))
			if sz >= 0 && 8+sz <= len(b) {
				return sz, true
			}
		}
		return 0, false
	}

	if _, ok := isMultiplex(raw); !ok {
		return string(raw)
	}

	var out strings.Builder
	pos := 0
	for pos < len(raw) {
		sz, ok := isMultiplex(raw[pos:])
		if !ok {
			out.Write(raw[pos:])
			break
		}
		out.Write(raw[pos+8 : pos+8+sz])
		pos += 8 + sz
	}
	return out.String()
}

type rawDockerStats struct {
	CPUStats struct {
		CPUUsage struct {
			TotalUsage uint64 `json:"total_usage"`
		} `json:"cpu_usage"`
		SystemCPUUsage uint64 `json:"system_cpu_usage"`
		OnlineCPUs     uint32 `json:"online_cpus"`
	} `json:"cpu_stats"`
	PreCPUStats struct {
		CPUUsage struct {
			TotalUsage uint64 `json:"total_usage"`
		} `json:"cpu_usage"`
		SystemCPUUsage uint64 `json:"system_cpu_usage"`
	} `json:"precpu_stats"`
	MemoryStats struct {
		Usage uint64            `json:"usage"`
		Limit uint64            `json:"limit"`
		Stats map[string]uint64 `json:"stats"`
	} `json:"memory_stats"`
	Networks map[string]struct {
		RxBytes uint64 `json:"rx_bytes"`
		TxBytes uint64 `json:"tx_bytes"`
	} `json:"networks"`
}

// Stats collects CPU, memory, and network snapshots for all running containers concurrently.
func (c *Client) Stats(ctx context.Context) ([]protocol.ContainerStat, error) {
	containers, err := c.ListContainers(ctx)
	if err != nil {
		return nil, err
	}
	var running []protocol.ContainerInfo
	for _, ct := range containers {
		if ct.State == "running" {
			running = append(running, ct)
		}
	}
	if len(running) == 0 {
		return []protocol.ContainerStat{}, nil
	}

	workers := 8
	if len(running) < workers {
		workers = len(running)
	}
	jobs := make(chan protocol.ContainerInfo, len(running))
	var mu sync.Mutex
	var out []protocol.ContainerStat
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ct := range jobs {
				if ctx.Err() != nil {
					return
				}
				st, stErr := c.singleContainerStat(ctx, ct)
				if stErr == nil {
					mu.Lock()
					out = append(out, st)
					mu.Unlock()
				}
			}
		}()
	}
	for _, ct := range running {
		jobs <- ct
	}
	close(jobs)
	wg.Wait()

	if out == nil {
		out = []protocol.ContainerStat{}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CPUPct != out[j].CPUPct {
			return out[i].CPUPct > out[j].CPUPct
		}
		return out[i].MemPct > out[j].MemPct
	})
	return out, nil
}

func (c *Client) singleContainerStat(ctx context.Context, ct protocol.ContainerInfo) (protocol.ContainerStat, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	endpoint := fmt.Sprintf("%s/containers/%s/stats?stream=false", c.baseURL, url.PathEscape(ct.ID))
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return protocol.ContainerStat{}, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return protocol.ContainerStat{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return protocol.ContainerStat{}, fmt.Errorf("stats status %d", resp.StatusCode)
	}

	var raw rawDockerStats
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return protocol.ContainerStat{}, err
	}

	var cpuPct float64
	cpuDelta := float64(raw.CPUStats.CPUUsage.TotalUsage - raw.PreCPUStats.CPUUsage.TotalUsage)
	sysDelta := float64(raw.CPUStats.SystemCPUUsage - raw.PreCPUStats.SystemCPUUsage)
	if sysDelta > 0 && cpuDelta > 0 {
		cpus := float64(raw.CPUStats.OnlineCPUs)
		if cpus == 0 {
			cpus = 1
		}
		cpuPct = (cpuDelta / sysDelta) * cpus * 100.0
	}

	cache := raw.MemoryStats.Stats["inactive_file"]
	if cache == 0 {
		cache = raw.MemoryStats.Stats["cache"]
	}
	memUsed := raw.MemoryStats.Usage
	if memUsed > cache {
		memUsed -= cache
	} else {
		memUsed = 0
	}
	var memPct float64
	if raw.MemoryStats.Limit > 0 {
		memPct = float64(memUsed) * 100.0 / float64(raw.MemoryStats.Limit)
	}

	var rx, tx uint64
	for _, n := range raw.Networks {
		rx += n.RxBytes
		tx += n.TxBytes
	}

	return protocol.ContainerStat{
		ID:       ct.ID,
		Name:     ct.Name,
		CPUPct:   cpuPct,
		MemUsed:  memUsed,
		MemLimit: raw.MemoryStats.Limit,
		MemPct:   memPct,
		NetRx:    rx,
		NetTx:    tx,
	}, nil
}
