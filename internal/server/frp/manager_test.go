package frp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"xm-hub/internal/db"
	"xm-hub/internal/model"
	"xm-hub/internal/protocol"
)

type mockHubProxy struct {
	mu      sync.Mutex
	handler http.Handler
	lastReq protocol.LocalHTTPReq
	calls   int
}

func (m *mockHubProxy) ExecuteLocalHTTP(_ context.Context, _ string, req protocol.LocalHTTPReq) (protocol.LocalHTTPResp, error) {
	m.mu.Lock()
	m.calls++
	m.lastReq = req
	m.mu.Unlock()
	rec := httptest.NewRecorder()
	httpReq, err := http.NewRequest(req.Method, req.URL, strings.NewReader(string(req.Body)))
	if err != nil {
		return protocol.LocalHTTPResp{Error: err.Error()}, nil
	}
	for k, v := range req.Headers {
		httpReq.Header.Set(k, v)
	}
	m.handler.ServeHTTP(rec, httpReq)
	return protocol.LocalHTTPResp{
		StatusCode: rec.Code,
		Body:       rec.Body.Bytes(),
	}, nil
}

func TestCryptoBoxRoundTrip(t *testing.T) {
	dir := t.TempDir()
	box := newSecretBox(dir)

	enc, err := box.EncryptSecret("super-secret-pass")
	if err != nil {
		t.Fatalf("EncryptSecret: %v", err)
	}
	if !strings.HasPrefix(enc, secretPrefix) || strings.Contains(enc, "super-secret-pass") {
		t.Fatalf("unexpected ciphertext: %q", enc)
	}

	// Re-open box from persisted .frp_key
	box2 := newSecretBox(dir)
	dec, err := box2.DecryptSecret(enc)
	if err != nil {
		t.Fatalf("DecryptSecret: %v", err)
	}
	if dec != "super-secret-pass" {
		t.Fatalf("got %q, want super-secret-pass", dec)
	}

	// Empty & legacy plaintext pass-through
	if v, _ := box2.DecryptSecret("legacy-plain"); v != "legacy-plain" {
		t.Fatalf("expected legacy plaintext passthrough, got %q", v)
	}
	if v, _ := box2.EncryptSecret(""); v != "" {
		t.Fatalf("expected empty secret to remain empty, got %q", v)
	}
}

func TestManagerOverviewCRUDProtectionAndSnapshots(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	sqlDB, err := db.Open(dataDir)
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	defer sqlDB.Close()
	store := db.NewStore(sqlDB)

	ws, _ := store.CreateWorkspace(ctx, model.Workspace{ID: "ws-1", Name: "总览"})
	grp, _ := store.CreateGroup(ctx, model.Group{ID: "grp-1", WorkspaceID: ws.ID, Name: "核心"})
	svcGitea, _ := store.CreateService(ctx, model.Service{
		ID:          "svc-gitea",
		GroupID:     grp.ID,
		Name:        "Gitea 代码托管",
		InternalURL: "http://10.0.0.6:11588",
		ExternalURL: "https://git.xmcraft.cn",
	})
	svcEmby, _ := store.CreateService(ctx, model.Service{
		ID:          "svc-emby",
		GroupID:     grp.ID,
		Name:        "Emby 影音",
		InternalURL: "http://10.0.0.6:7568",
	})

	// Stateful mock frpc
	var frpcMu sync.Mutex
	storeProxies := map[string]map[string]any{
		"xmhub-http": {
			"name": "xmhub-http",
			"type": "http",
			"http": map[string]any{
				"name":          "xmhub-http",
				"type":          "http",
				"localIP":       "127.0.0.1",
				"localPort":     8686,
				"customDomains": []string{"hub.xmcraft.cn"},
			},
		},
		"gitea": {
			"name": "gitea",
			"type": "http",
			"http": map[string]any{
				"name":          "gitea",
				"type":          "http",
				"localIP":       "127.0.0.1",
				"localPort":     11588,
				"customDomains": []string{"git.xmcraft.cn"},
			},
		},
	}

	frpcSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "Xiameng" || pass != "frpc-pass" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		frpcMu.Lock()
		defer frpcMu.Unlock()

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/status":
			var httpList, tcpList []frpcStatusEntry
			for name, p := range storeProxies {
				tpe, _ := p["type"].(string)
				entry := frpcStatusEntry{Name: name, Type: tpe, Status: "running", Source: "store"}
				if tpe == "http" {
					inner, _ := p["http"].(map[string]any)
					lp, _ := inner["localPort"]
					entry.LocalAddr = "127.0.0.1:" + toStr(lp)
					httpList = append(httpList, entry)
				} else {
					inner, _ := p[tpe].(map[string]any)
					lp := inner["localPort"]
					rp := inner["remotePort"]
					entry.LocalAddr = "127.0.0.1:" + toStr(lp)
					entry.RemoteAddr = "203.0.113.10:" + toStr(rp)
					tcpList = append(tcpList, entry)
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"http": httpList, "tcp": tcpList})

		case r.Method == http.MethodGet && r.URL.Path == "/api/store/proxies":
			list := make([]map[string]any, 0, len(storeProxies))
			for _, p := range storeProxies {
				list = append(list, p)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"proxies": list})

		case r.Method == http.MethodPost && r.URL.Path == "/api/store/proxies":
			raw, _ := io.ReadAll(r.Body)
			var obj map[string]any
			_ = json.Unmarshal(raw, &obj)
			name, _ := obj["name"].(string)
			storeProxies[name] = obj
			w.WriteHeader(http.StatusOK)

		case r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/api/store/proxies/"):
			name := strings.TrimPrefix(r.URL.Path, "/api/store/proxies/")
			if _, exists := storeProxies[name]; !exists {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			raw, _ := io.ReadAll(r.Body)
			var obj map[string]any
			_ = json.Unmarshal(raw, &obj)
			storeProxies[name] = obj
			w.WriteHeader(http.StatusOK)

		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/api/store/proxies/"):
			name := strings.TrimPrefix(r.URL.Path, "/api/store/proxies/")
			if _, exists := storeProxies[name]; !exists {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			delete(storeProxies, name)
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer frpcSrv.Close()

	// Mock frps routed through mockHubProxy
	frpsMux := http.NewServeMux()
	frpsMux.HandleFunc("/api/serverinfo", func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "root" || pass != "frps-pass" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"version":"0.71.0","bindPort":15443,"vhostHTTPPort":18080,"totalTrafficIn":1000,"totalTrafficOut":5000,"curConns":3,"clientCounts":1,"proxyTypeCount":{"http":2}}`))
	})
	frpsMux.HandleFunc("/api/clients", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"clientID":"c-nas","hostname":"XM-HomeCenter","clientIP":"198.51.100.2","version":"0.69.1","wireProtocol":"v1","online":true,"firstConnectedAt":1700000000,"lastConnectedAt":1700000100}]`))
	})
	frpsMux.HandleFunc("/api/proxy/http", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"proxies":[{"name":"gitea","clientID":"c-nas","todayTrafficIn":123,"todayTrafficOut":456,"curConns":2,"lastStartTime":"12-07 10:00:00","status":"online"}]}`))
	})
	frpsMux.HandleFunc("/api/traffic/gitea", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"name":"gitea","trafficIn":[10,20],"trafficOut":[30,40]}`))
	})

	hubStub := &mockHubProxy{handler: frpsMux}
	mgr := NewManager(dataDir, "8686", store, hubStub)

	// Save config and ensure password stays masked on GetPublicConfig
	pubCfg, err := mgr.SaveConfig(ctx, FRPConfigUpdate{
		Enabled: true,
		FRPC: FRPEndpointUpdate{
			Enabled:  true,
			HostID:   "local",
			URL:      frpcSrv.URL,
			Username: "Xiameng",
			Password: "frpc-pass",
		},
		FRPS: FRPEndpointUpdate{
			Enabled:  true,
			HostID:   "host-aliyun-exit",
			URL:      "http://127.0.0.1:7500",
			Username: "root",
			Password: "frps-pass",
		},
		DefaultDomainSuffix: "xmcraft.cn",
		PublicHost:          "203.0.113.10",
	})
	if err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}
	if !pubCfg.FRPC.HasPassword || !pubCfg.FRPS.HasPassword {
		t.Fatalf("expected has_password=true on both endpoints: %+v", pubCfg)
	}

	// Re-saving with empty passwords must preserve stored encrypted passwords
	if _, err := mgr.SaveConfig(ctx, FRPConfigUpdate{
		Enabled:             true,
		FRPC:                FRPEndpointUpdate{Enabled: true, HostID: "local", URL: frpcSrv.URL, Username: "Xiameng"},
		FRPS:                FRPEndpointUpdate{Enabled: true, HostID: "host-aliyun-exit", URL: "http://127.0.0.1:7500", Username: "root"},
		DefaultDomainSuffix: "xmcraft.cn",
		PublicHost:          "203.0.113.10",
	}); err != nil {
		t.Fatalf("SaveConfig preserve pass: %v", err)
	}

	// Test overview merge + frps Agent proxy + service matching + protection
	ov, err := mgr.GetOverview(ctx)
	if err != nil {
		t.Fatalf("GetOverview: %v", err)
	}
	if !ov.FRPCOk || !ov.FRPSOk || hubStub.calls == 0 {
		t.Fatalf("expected both frpc & frps ok and routed via hub agent, got %+v calls=%d", ov, hubStub.calls)
	}
	if len(ov.Tunnels) != 2 {
		t.Fatalf("expected 2 tunnels, got %d", len(ov.Tunnels))
	}

	if len(ov.Clients) != 1 || ov.Clients[0].Hostname != "XM-HomeCenter" || ov.ServerInfo == nil || ov.ServerInfo.TodayTrafficOut != 456 {
		t.Fatalf("expected clients and today traffic summary, got clients=%+v server=%+v", ov.Clients, ov.ServerInfo)
	}
	var foundGitea, foundProtected bool
	for _, tn := range ov.Tunnels {
		if tn.Name == "gitea" {
			foundGitea = true
			if tn.MatchedServiceID != svcGitea.ID || tn.TodayTrafficOut != 456 || tn.CurConns != 2 || tn.ClientHostname != "XM-HomeCenter" {
				t.Fatalf("unexpected gitea merged tunnel: %+v", tn)
			}
		}
		if tn.Name == "xmhub-http" {
			foundProtected = true
			if !tn.Protected {
				t.Fatalf("expected xmhub-http to be protected")
			}
		}
	}
	if !foundGitea || !foundProtected {
		t.Fatalf("missing expected tunnels in overview: %+v", ov.Tunnels)
	}

	// Protected deletion must be blocked with ErrProtected
	if err := mgr.DeleteProxy(ctx, "xmhub-http"); !errors.Is(err, ErrProtected) {
		t.Fatalf("expected ErrProtected deleting xmhub-http, got %v", err)
	}

	// Create HTTP tunnel with sync_service_id -> auto-populates external_url on Emby service!
	if err := mgr.CreateProxy(ctx, ProxyInput{
		Name:          "emby",
		Type:          "http",
		LocalIP:       "127.0.0.1",
		LocalPort:     7568,
		CustomDomains: []string{"emby.xmcraft.cn"},
		SyncServiceID: svcEmby.ID,
	}); err != nil {
		t.Fatalf("CreateProxy emby: %v", err)
	}
	updatedEmby, _ := store.GetService(ctx, svcEmby.ID)
	if updatedEmby.ExternalURL != "https://emby.xmcraft.cn" {
		t.Fatalf("expected synced ExternalURL https://emby.xmcraft.cn, got %q", updatedEmby.ExternalURL)
	}

	// Pre-mutation snapshot must have been created automatically
	snaps, err := mgr.ListSnapshots(ctx)
	if err != nil || len(snaps) == 0 {
		t.Fatalf("expected auto snapshot on create, got len=%d err=%v", len(snaps), err)
	}
	// Find latest snapshot (create another explicitly right after emby exists)
	snapAfter, err := mgr.CreateSnapshot(ctx)
	if err != nil || snapAfter.ProxyCount != 3 {
		t.Fatalf("expected 3 proxies in snapshot, got %+v err=%v", snapAfter, err)
	}

	// Update emby port
	if err := mgr.UpdateProxy(ctx, "emby", ProxyInput{
		Type:          "tcp",
		LocalIP:       "127.0.0.1",
		LocalPort:     7568,
		RemotePort:    17568,
		SyncServiceID: svcEmby.ID,
	}); err != nil {
		t.Fatalf("UpdateProxy emby: %v", err)
	}
	updatedEmby2, _ := store.GetService(ctx, svcEmby.ID)
	if updatedEmby2.ExternalURL != "http://203.0.113.10:17568" {
		t.Fatalf("expected synced TCP ExternalURL http://203.0.113.10:17568, got %q", updatedEmby2.ExternalURL)
	}

	// Delete emby, then restore from snapAfter
	if err := mgr.DeleteProxy(ctx, "emby"); err != nil {
		t.Fatalf("DeleteProxy emby: %v", err)
	}
	res, err := mgr.RestoreSnapshot(ctx, snapAfter.Filename)
	if err != nil {
		t.Fatalf("RestoreSnapshot: %v", err)
	}
	if res.Restored != 1 || res.Skipped != 2 || len(res.Failed) != 0 {
		t.Fatalf("unexpected restore result: %+v", res)
	}

	// Path traversal in RestoreSnapshot must be rejected
	if _, err := mgr.RestoreSnapshot(ctx, "../../etc/passwd"); !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation on traversal filename, got %v", err)
	}

	// Traffic query via Agent proxy
	tr, err := mgr.GetTraffic(ctx, "gitea")
	if err != nil || len(tr.TrafficOut) != 2 {
		t.Fatalf("GetTraffic failed: %+v err=%v", tr, err)
	}
}

func toStr(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
