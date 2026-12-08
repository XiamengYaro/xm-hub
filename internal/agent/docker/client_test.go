package docker

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func startMockDockerUnixServer(t *testing.T) (string, *[]string) {
	t.Helper()
	sockDir, err := os.MkdirTemp("/tmp", "xmd*")
	if err != nil {
		t.Fatalf("mkdirtemp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(sockDir) })
	sockPath := filepath.Join(sockDir, "d.sock")
	ln, err := net.Listen("unix", sockPath)
	if err != nil {
		t.Fatalf("listen unix: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	var mu sync.Mutex
	var actions []string

	mux := http.NewServeMux()
	mux.HandleFunc("/_ping", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("OK"))
	})
	mux.HandleFunc("/containers/json", func(w http.ResponseWriter, r *http.Request) {
		list := []rawContainer{
			{
				ID:      "cont-jellyfin-123456",
				Names:   []string{"/jellyfin"},
				Image:   "jellyfin/jellyfin:latest",
				State:   "running",
				Status:  "Up 2 hours",
				Created: 1700000000,
				Ports:   []rawPort{{IP: "0.0.0.0", PrivatePort: 8096, PublicPort: 8096, Type: "tcp"}},
				Labels: map[string]string{
					"xm.enable":       "true",
					"xm.name":         "Jellyfin",
					"xm.url.internal": "http://192.168.1.10:8096",
				},
			},
			{
				ID:     "cont-xmhub-999999",
				Names:  []string{"/xm-hub"},
				Image:  "xm-hub:latest",
				State:  "running",
				Status: "Up 1 day",
				Labels: map[string]string{
					"xm.protected": "true",
				},
			},
		}
		_ = json.NewEncoder(w).Encode(list)
	})
	mux.HandleFunc("/containers/", func(w http.ResponseWriter, r *http.Request) {
		trimmed := strings.TrimPrefix(r.URL.Path, "/containers/")
		parts := strings.Split(trimmed, "/")
		if len(parts) == 2 && parts[1] == "json" && r.Method == http.MethodGet {
			var info rawContainerInspect
			info.ID = parts[0]
			if parts[0] == "cont-xmhub-999999" {
				info.Config.Labels = map[string]string{"xm.protected": "true"}
			}
			_ = json.NewEncoder(w).Encode(info)
			return
		}
		if len(parts) == 2 && parts[1] == "logs" && r.Method == http.MethodGet {
			var buf bytes.Buffer
			writeFrame := func(stream byte, msg string) {
				hdr := make([]byte, 8)
				hdr[0] = stream
				binary.BigEndian.PutUint32(hdr[4:8], uint32(len(msg)))
				buf.Write(hdr)
				buf.WriteString(msg)
			}
			writeFrame(1, "2026-12-08T12:00:00Z stdout hello\n")
			writeFrame(2, "2026-12-08T12:00:01Z stderr warn\n")
			_, _ = w.Write(buf.Bytes())
			return
		}
		if len(parts) == 2 && parts[1] == "stats" && r.Method == http.MethodGet {
			resp := map[string]any{
				"cpu_stats": map[string]any{
					"cpu_usage":        map[string]any{"total_usage": 250000000},
					"system_cpu_usage": 1000000000,
					"online_cpus":      2,
				},
				"precpu_stats": map[string]any{
					"cpu_usage":        map[string]any{"total_usage": 200000000},
					"system_cpu_usage": 800000000,
				},
				"memory_stats": map[string]any{
					"usage": 104857600,
					"limit": 1073741824,
					"stats": map[string]any{"cache": 4857600},
				},
				"networks": map[string]any{
					"eth0": map[string]any{"rx_bytes": 1024, "tx_bytes": 2048},
				},
				"pids_stats": map[string]any{"current": 12},
			}
			_ = json.NewEncoder(w).Encode(resp)
			return
		}
		if len(parts) == 2 && r.Method == http.MethodPost {
			mu.Lock()
			actions = append(actions, parts[0]+":"+parts[1])
			mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	})

	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(func() { _ = srv.Close() })

	return sockPath, &actions
}

func TestDockerClientOverUnixSocket(t *testing.T) {
	sockPath, actions := startMockDockerUnixServer(t)
	ctx := context.Background()

	// Missing socket degrades gracefully
	missing := NewClient("unix://"+filepath.Join(t.TempDir(), "nope.sock"), false)
	if missing.Ping(ctx) {
		t.Fatal("expected Ping false for missing socket")
	}

	client := NewClient("unix://"+sockPath, false)
	if !client.Ping(ctx) {
		t.Fatal("expected Ping true")
	}

	containers, err := client.ListContainers(ctx)
	if err != nil {
		t.Fatalf("ListContainers: %v", err)
	}
	if len(containers) != 2 {
		t.Fatalf("expected 2 containers, got %d", len(containers))
	}
	if containers[0].Name != "jellyfin" || containers[0].XMMeta == nil || containers[0].XMMeta.Name != "Jellyfin" {
		t.Fatalf("unexpected jellyfin metadata: %+v", containers[0])
	}
	if !containers[1].Protected {
		t.Fatal("expected xm.protected=true container to be marked protected")
	}

	// Protected container cannot be stopped or restarted
	if err := client.Action(ctx, "cont-xmhub-999999", "stop"); err == nil {
		t.Fatal("expected protected container stop to fail")
	}
	if err := client.Action(ctx, "cont-xmhub-999999", "restart"); err == nil {
		t.Fatal("expected protected container restart to fail")
	}

	// Normal container restart succeeds
	if err := client.Action(ctx, "cont-jellyfin-123456", "restart"); err != nil {
		t.Fatalf("expected restart to succeed, got %v", err)
	}
	if len(*actions) != 1 || (*actions)[0] != "cont-jellyfin-123456:restart" {
		t.Fatalf("unexpected recorded actions: %+v", *actions)
	}

	// Readonly mode denies actions
	roClient := NewClient("unix://"+sockPath, true)
	if err := roClient.Action(ctx, "cont-jellyfin-123456", "start"); err == nil {
		t.Fatal("expected readonly client to reject action")
	}
}

func TestDockerClientLogsAndStats(t *testing.T) {
	sockPath, _ := startMockDockerUnixServer(t)
	ctx := context.Background()
	client := NewClient("unix://"+sockPath, false)

	logs, err := client.Logs(ctx, "cont-jellyfin-123456", 50)
	if err != nil {
		t.Fatalf("Logs: %v", err)
	}
	if !strings.Contains(logs, "stdout hello") || !strings.Contains(logs, "stderr warn") {
		t.Fatalf("unexpected decoded logs: %q", logs)
	}

	stats, err := client.Stats(ctx)
	if err != nil {
		t.Fatalf("Stats: %v", err)
	}
	if len(stats) != 2 {
		t.Fatalf("expected 2 container stats, got %d", len(stats))
	}
	// CPU = (50_000_000 / 200_000_000) * 2 * 100 = 50%
	if stats[0].CPUPct < 49.9 || stats[0].CPUPct > 50.1 {
		t.Fatalf("expected ~50%% CPU, got %v", stats[0].CPUPct)
	}
	if stats[0].MemUsed != 100000000 || stats[0].NetRx != 1024 || stats[0].NetTx != 2048 {
		t.Fatalf("unexpected mem/net: %+v", stats[0])
	}
}
