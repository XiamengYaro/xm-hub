package agent

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"sync"

	"github.com/kardianos/service"

	"xm-hub/internal/config"
)

type daemonProgram struct {
	cfg     config.AgentConfig
	version string
	cancel  context.CancelFunc
	wg      sync.WaitGroup
}

func (p *daemonProgram) Start(s service.Service) error {
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel = cancel
	runner := NewRunner(p.cfg, p.version)
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		if err := runner.Run(ctx); err != nil && ctx.Err() == nil {
			log.Printf("[agent-service] stopped with error: %v", err)
		}
	}()
	return nil
}

func (p *daemonProgram) Stop(s service.Service) error {
	if p.cancel != nil {
		p.cancel()
	}
	p.wg.Wait()
	return nil
}

// ManageService handles cross-platform OS service lifecycle (install, uninstall, start, stop, restart, run).
func ManageService(action string, cfg config.AgentConfig, version string) error {
	args := []string{"agent", "run"}
	if cfg.ServerURL != "" {
		args = append(args, "--server", cfg.ServerURL)
	}
	if cfg.Token != "" {
		args = append(args, "--token", cfg.Token)
	}
	if cfg.IntervalSec > 0 {
		args = append(args, "--interval", strconv.Itoa(cfg.IntervalSec))
	}
	if cfg.DockerReadonly {
		args = append(args, "--readonly")
	}
	if cfg.DockerHost != "" {
		args = append(args, "--docker-host", cfg.DockerHost)
	}
	if cfg.LHMURL != "" {
		args = append(args, "--lhm-url", cfg.LHMURL)
	}

	svcCfg := &service.Config{
		Name:        "xmhub-agent",
		DisplayName: "XM-Hub Agent",
		Description: "Lightweight hardware telemetry & Docker agent for XM-Hub.",
		Arguments:   args,
	}

	prg := &daemonProgram{cfg: cfg, version: version}
	s, err := service.New(prg, svcCfg)
	if err != nil {
		return fmt.Errorf("create service wrapper: %w", err)
	}

	if action == "run" {
		return s.Run()
	}
	return service.Control(s, action)
}
