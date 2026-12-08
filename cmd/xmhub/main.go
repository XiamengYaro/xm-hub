package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"xm-hub/internal/agent"
	"xm-hub/internal/auth"
	"xm-hub/internal/config"
	"xm-hub/internal/db"
	"xm-hub/internal/server"
	"xm-hub/internal/server/assets"
	"xm-hub/internal/server/backup"
	"xm-hub/internal/server/frp"
	"xm-hub/internal/server/handlers"
	"xm-hub/internal/server/notify"
	"xm-hub/internal/server/probe"
	"xm-hub/internal/server/weather"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	subcmd := os.Args[1]
	switch subcmd {
	case "server":
		if err := runServer(os.Args[2:]); err != nil {
			log.Fatalf("[xmhub server] %v", err)
		}
	case "agent":
		if err := runAgent(os.Args[2:]); err != nil {
			log.Fatalf("[xmhub agent] %v", err)
		}
	case "version", "-v", "--version":
		fmt.Printf("xmhub %s (%s/%s)\n", config.Version, runtime.GOOS, runtime.GOARCH)
	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`XM-Hub — Modern NAS Service & Multi-Host Management Platform

Usage:
  xmhub server [--port 8080] [--data-dir ./data] [--auth-mode local|none]
  xmhub agent [run|install|start|stop|restart|uninstall] [--server ws://host:8080] [--token <token>]
  xmhub version`)
}

func runServer(args []string) error {
	cfg := config.LoadServerConfig()

	fs := flag.NewFlagSet("server", flag.ContinueOnError)
	fs.StringVar(&cfg.Port, "port", cfg.Port, "HTTP listen port")
	fs.StringVar(&cfg.DataDir, "data-dir", cfg.DataDir, "Data directory for SQLite and assets")
	fs.StringVar(&cfg.AuthMode, "auth-mode", cfg.AuthMode, "Authentication mode: local or none")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if cfg.AuthMode != "none" {
		cfg.AuthMode = "local"
	}

	sqlDB, err := db.Open(cfg.DataDir)
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	store := db.NewStore(sqlDB)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if cfg.LocalHostEnabled {
		if err := store.UpsertLocalHost(ctx, cfg.LocalHostName, cfg.LocalHostIP, cfg.DockerReadonly); err != nil {
			return fmt.Errorf("upsert local host: %w", err)
		}
	}
	if err := store.SeedDefaults(ctx, cfg.LocalHostEnabled, cfg.LocalHostName, cfg.LocalHostIP); err != nil {
		return fmt.Errorf("seed defaults: %w", err)
	}

	hub := server.NewHub(store)
	hub.StartBackgroundLoops(ctx)

	frpMgr := frp.NewManager(cfg.DataDir, cfg.Port, store, hub)
	alerts := notify.NewEngine(cfg.DataDir, store, hub, frpMgr)
	alerts.Start(ctx)

	prober := probe.NewProber(store, hub, cfg.ProbeIntervalSec)
	prober.SetAlertHook(alerts.EvaluateServiceProbe)
	prober.Start(ctx)

	if cfg.LocalHostEnabled {
		bridge := agent.NewLocalBridge(cfg, config.Version, hub)
		bridge.Start(ctx)
	}

	deps := &handlers.Deps{
		Store:    store,
		Hub:      hub,
		Prober:   prober,
		Assets:   assets.NewManager(cfg.DataDir, store),
		Backup:   backup.NewManager(cfg.DataDir, store, config.Version),
		FRP:      frpMgr,
		Weather:  weather.NewService(),
		Alerts:   alerts,
		Limiter:  auth.NewRateLimiter(10, 5*time.Minute),
		AuthMode: cfg.AuthMode,
		Version:  config.Version,
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           server.NewRouter(deps),
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("[xmhub] server listening on http://0.0.0.0:%s (data=%s, auth=%s, local_host=%v)",
			cfg.Port, cfg.DataDir, cfg.AuthMode, cfg.LocalHostEnabled)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		log.Println("[xmhub] shutting down server...")
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(shutCtx)
	}
}

func runAgent(args []string) error {
	cfg := config.LoadAgentConfig()

	action := "run"
	flagArgs := args
	if len(args) > 0 {
		switch args[0] {
		case "run", "install", "uninstall", "start", "stop", "restart":
			action = args[0]
			flagArgs = args[1:]
		}
	}

	fs := flag.NewFlagSet("agent", flag.ContinueOnError)
	fs.StringVar(&cfg.ServerURL, "server", cfg.ServerURL, "XM-Hub server URL (ws://... or http://...)")
	fs.StringVar(&cfg.Token, "token", cfg.Token, "Host authentication token")
	fs.IntVar(&cfg.IntervalSec, "interval", cfg.IntervalSec, "Telemetry push interval in seconds")
	fs.BoolVar(&cfg.DockerReadonly, "readonly", cfg.DockerReadonly, "Disallow Docker container start/stop/restart")
	fs.StringVar(&cfg.DockerHost, "docker-host", cfg.DockerHost, "Custom Docker daemon endpoint")
	fs.StringVar(&cfg.LHMURL, "lhm-url", cfg.LHMURL, "Optional Windows LibreHardwareMonitor JSON URL")
	if err := fs.Parse(flagArgs); err != nil {
		return err
	}

	if action == "run" {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		runner := agent.NewRunner(cfg, config.Version)
		err := runner.Run(ctx)
		if errors.Is(err, context.Canceled) {
			return nil
		}
		return err
	}

	if action == "install" && (cfg.ServerURL == "" || cfg.Token == "") {
		return errors.New("--server and --token are required when installing agent service")
	}
	if err := agent.ManageService(action, cfg, config.Version); err != nil {
		return err
	}
	fmt.Printf("xmhub-agent service action '%s' completed.\n", action)
	return nil
}
