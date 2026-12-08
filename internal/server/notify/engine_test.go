package notify

import (
	"context"
	"encoding/json"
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

func TestAlertEngineCooldownRecoveryAndFeishuSign(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	sqlDB, err := db.Open(dataDir)
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	defer sqlDB.Close()
	store := db.NewStore(sqlDB)

	var mu sync.Mutex
	var received []map[string]any
	feishuSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var m map[string]any
		_ = json.Unmarshal(raw, &m)
		mu.Lock()
		received = append(received, m)
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer feishuSrv.Close()

	eng := NewEngine(dataDir, store, nil, nil)
	var upd AlertConfigUpdate
	upd.Enabled = true
	upd.CooldownMinutes = 30
	upd.ServiceFailCount = 2
	upd.CertWarnDays = 14
	upd.Channels.Feishu.Enabled = true
	upd.Channels.Feishu.WebhookURL = feishuSrv.URL
	upd.Channels.Feishu.Secret = "sec-key"

	pub, err := eng.SaveConfig(ctx, upd)
	if err != nil || !pub.Channels.Feishu.HasWebhookURL || !pub.Channels.Feishu.HasSecret {
		t.Fatalf("SaveConfig failed: %+v err=%v", pub, err)
	}

	svc := model.Service{ID: "svc-1", Name: "Gitea", ExternalURL: "https://git.example.com"}

	// First failure: below threshold (2), no alert yet
	eng.EvaluateServiceProbe(svc, protocol.ProbeResult{ServiceID: svc.ID, Up: false, Error: "timeout"})
	mu.Lock()
	if len(received) != 0 {
		t.Fatalf("expected 0 alerts on 1st fail, got %d", len(received))
	}
	mu.Unlock()

	// Second failure: hits threshold -> alert sent with Feishu sign
	eng.EvaluateServiceProbe(svc, protocol.ProbeResult{ServiceID: svc.ID, Up: false, Error: "timeout"})
	// Third failure: within cooldown -> suppressed!
	eng.EvaluateServiceProbe(svc, protocol.ProbeResult{ServiceID: svc.ID, Up: false, Error: "timeout"})

	mu.Lock()
	if len(received) != 1 {
		t.Fatalf("expected exactly 1 alert (cooldown suppressed 3rd), got %d", len(received))
	}
	if _, hasSign := received[0]["sign"]; !hasSign {
		t.Fatalf("expected Feishu HMAC sign in payload: %+v", received[0])
	}
	mu.Unlock()

	// Recovery -> sends recovery notification
	eng.EvaluateServiceProbe(svc, protocol.ProbeResult{ServiceID: svc.ID, Up: true, LatencyMs: 12})
	mu.Lock()
	if len(received) != 2 {
		t.Fatalf("expected recovery alert, got total %d", len(received))
	}
	rawStr, _ := json.Marshal(received[1])
	if !strings.Contains(string(rawStr), "恢复") {
		t.Fatalf("expected recovery message, got %s", string(rawStr))
	}
	mu.Unlock()

	events, err := store.ListAlertEvents(ctx, 10)
	if err != nil || len(events) != 2 {
		t.Fatalf("expected 2 persisted alert events, got %+v err=%v", events, err)
	}
}
