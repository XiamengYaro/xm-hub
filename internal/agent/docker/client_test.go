package docker

import (
	"context"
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
