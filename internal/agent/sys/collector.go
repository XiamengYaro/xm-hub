package sys

import (
	"context"
	"math"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
	psnet "github.com/shirou/gopsutil/v4/net"

	"xm-hub/internal/config"
	"xm-hub/internal/protocol"
)

// Collector gathers host metadata and live hardware metrics cross-platform.
type Collector struct {
	agentVersion string
	lanIP        string
	lhmURL       string

	mu        sync.Mutex
	prevRx    uint64
	prevTx    uint64
	prevNetTS time.Time
	hasPrev   bool
}

func NewCollector(agentVersion, lanIP, lhmURL string) *Collector {
	c := &Collector{
		agentVersion: agentVersion,
		lanIP:        lanIP,
		lhmURL:       lhmURL,
	}
	// Prime CPU percent and net counters
	_, _ = cpu.Percent(0, false)
	if rx, tx, ok := readNetBytes(context.Background()); ok {
		c.prevRx = rx
		c.prevTx = tx
		c.prevNetTS = time.Now()
		c.hasPrev = true
	}
	return c
}

func (c *Collector) CollectMeta(ctx context.Context) protocol.HostMeta {
	hostname, _ := os.Hostname()
	if strings.TrimSpace(hostname) == "" {
		hostname = "unknown-host"
	}

	meta := protocol.HostMeta{
		OS:           runtime.GOOS,
		Arch:         runtime.GOARCH,
		Hostname:     hostname,
		CPUCores:     runtime.NumCPU(),
		AgentVersion: c.agentVersion,
		LanIP:        c.lanIP,
	}
	if meta.LanIP == "" {
		meta.LanIP = config.DetectPrimaryIPv4()
	}

	if info, err := host.InfoWithContext(ctx); err == nil && info != nil {
		if info.Hostname != "" {
			meta.Hostname = info.Hostname
		}
		meta.Platform = info.Platform
		meta.PlatformVersion = info.PlatformVersion
	}

	if cpus, err := cpu.InfoWithContext(ctx); err == nil && len(cpus) > 0 {
		meta.CPUModel = strings.TrimSpace(cpus[0].ModelName)
		if cores, err := cpu.CountsWithContext(ctx, true); err == nil && cores > 0 {
			meta.CPUCores = cores
		}
	}

	return meta
}

func (c *Collector) CollectMetrics(ctx context.Context) protocol.HostMetrics {
	now := time.Now()
	m := protocol.HostMetrics{
		CPUCores: runtime.NumCPU(),
		TS:       now.Unix(),
	}

	if pcts, err := cpu.PercentWithContext(ctx, 0, false); err == nil && len(pcts) > 0 {
		m.CPUPct = round2(clampPct(pcts[0]))
	}
	if cores, err := cpu.CountsWithContext(ctx, true); err == nil && cores > 0 {
		m.CPUCores = cores
	}
	if avg, err := load.AvgWithContext(ctx); err == nil && avg != nil {
		m.Load1 = round2(avg.Load1)
	}
	if vm, err := mem.VirtualMemoryWithContext(ctx); err == nil && vm != nil {
		m.MemUsed = vm.Used
		m.MemTotal = vm.Total
		m.MemPct = round2(clampPct(vm.UsedPercent))
	}
	if up, err := host.UptimeWithContext(ctx); err == nil {
		m.UptimeSec = up
	}

	disks := collectDisks(ctx)
	m.Disks = disks
	var totalDiskUsed, totalDiskCap uint64
	for _, d := range disks {
		totalDiskUsed += d.UsedBytes
		totalDiskCap += d.TotalBytes
	}
	if totalDiskCap > 0 {
		m.DiskPct = round2(float64(totalDiskUsed) / float64(totalDiskCap) * 100.0)
	}

	if rx, tx, ok := readNetBytes(ctx); ok {
		c.mu.Lock()
		if c.hasPrev {
			dt := now.Sub(c.prevNetTS).Seconds()
			if dt > 0.1 {
				if rx >= c.prevRx {
					m.NetRxBps = uint64(float64(rx-c.prevRx) / dt)
				}
				if tx >= c.prevTx {
					m.NetTxBps = uint64(float64(tx-c.prevTx) / dt)
				}
			}
		}
		c.prevRx = rx
		c.prevTx = tx
		c.prevNetTS = now
		c.hasPrev = true
		c.mu.Unlock()
	}

	m.TempC = collectTemp(ctx, c.lhmURL)
	return m
}

func readNetBytes(ctx context.Context) (uint64, uint64, bool) {
	counters, err := psnet.IOCountersWithContext(ctx, true)
	if err != nil {
		return 0, 0, false
	}
	var rx, tx uint64
	for _, nic := range counters {
		if isIgnoredNetInterface(nic.Name) {
			continue
		}
		rx += nic.BytesRecv
		tx += nic.BytesSent
	}
	return rx, tx, true
}

func isIgnoredNetInterface(name string) bool {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "" || n == "lo" || n == "lo0" || strings.HasPrefix(n, "loopback") {
		return true
	}
	for _, prefix := range []string{"veth", "docker", "br-"} {
		if strings.HasPrefix(n, prefix) {
			return true
		}
	}
	return false
}

func clampPct(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
