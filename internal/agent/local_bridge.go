package agent

import (
	"context"
	"time"

	"xm-hub/internal/agent/docker"
	"xm-hub/internal/agent/sys"
	"xm-hub/internal/config"
	"xm-hub/internal/protocol"
)

// LocalDockerCaller exposes read-only Docker diagnostics on the local host.
type LocalDockerCaller interface {
	Logs(ctx context.Context, containerID string, tail int) (string, error)
	Stats(ctx context.Context) ([]protocol.ContainerStat, error)
}

// LocalSink receives telemetry and Docker snapshots directly inside xmhub server.
type LocalSink interface {
	UpdateLocalStatus(hostID string, status string, dockerEnabled, dockerReadonly bool, meta protocol.HostMeta)
	IngestMetrics(hostID string, m protocol.HostMetrics)
	IngestContainers(hostID string, snap protocol.DockerSnapshot)
	RegisterLocalExecutor(hostID string, exec func(ctx context.Context, cmd protocol.CommandExec) protocol.CommandResult)
	RegisterLocalDocker(hostID string, caller LocalDockerCaller)
}

// LocalBridge collects hardware metrics and Docker state for the local host without WebSocket overhead.
type LocalBridge struct {
	hostID string
	cfg    config.ServerConfig
	sink   LocalSink
	sysCol *sys.Collector
	docker *docker.Client
}

func NewLocalBridge(cfg config.ServerConfig, version string, sink LocalSink) *LocalBridge {
	return &LocalBridge{
		hostID: "local",
		cfg:    cfg,
		sink:   sink,
		sysCol: sys.NewCollector(version, cfg.LocalHostIP, ""),
		docker: docker.NewClient(cfg.DockerHost, cfg.DockerReadonly),
	}
}

func (b *LocalBridge) Start(ctx context.Context) {
	b.sink.RegisterLocalDocker(b.hostID, b.docker)
	b.sink.RegisterLocalExecutor(b.hostID, func(execCtx context.Context, cmd protocol.CommandExec) protocol.CommandResult {
		err := b.docker.Action(execCtx, cmd.ContainerID, cmd.Action)
		res := protocol.CommandResult{
			OK:          err == nil,
			ContainerID: cmd.ContainerID,
			Action:      cmd.Action,
		}
		if err != nil {
			res.Error = err.Error()
		} else {
			b.pushDocker(execCtx)
		}
		return res
	})

	meta := b.sysCol.CollectMeta(ctx)
	dockerUp := b.docker.Ping(ctx)
	b.sink.UpdateLocalStatus(b.hostID, "online", dockerUp, b.docker.Readonly(), meta)
	b.sink.IngestMetrics(b.hostID, b.sysCol.CollectMetrics(ctx))
	b.pushDocker(ctx)

	go b.docker.WatchEvents(ctx, func() {
		b.pushDocker(ctx)
	})

	go func() {
		metricTicker := time.NewTicker(2 * time.Second)
		dockerTicker := time.NewTicker(15 * time.Second)
		defer metricTicker.Stop()
		defer dockerTicker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-metricTicker.C:
				b.sink.IngestMetrics(b.hostID, b.sysCol.CollectMetrics(ctx))
			case <-dockerTicker.C:
				b.pushDocker(ctx)
			}
		}
	}()
}

func (b *LocalBridge) pushDocker(ctx context.Context) {
	up := b.docker.Ping(ctx)
	snap := protocol.DockerSnapshot{
		HostID:         b.hostID,
		DockerEnabled:  up,
		DockerReadonly: b.docker.Readonly(),
		Containers:     []protocol.ContainerInfo{},
	}
	if up {
		if list, err := b.docker.ListContainers(ctx); err == nil {
			snap.Containers = list
		}
	}
	b.sink.IngestContainers(b.hostID, snap)
}
