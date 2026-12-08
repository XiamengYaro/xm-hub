package agent

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"xm-hub/internal/protocol"
)

func TestExecuteLocalHTTP_SSRFGuards(t *testing.T) {
	ctx := context.Background()

	blockedURLs := []string{
		"http://169.254.169.254/latest/meta-data/",
		"http://10.0.0.6:7400/api/status",
		"http://8.8.8.8/",
		"http://example.com/",
		"file:///etc/passwd",
		"ws://127.0.0.1:8080/",
	}
	for _, u := range blockedURLs {
		res := ExecuteLocalHTTP(ctx, protocol.LocalHTTPReq{
			Method: "GET",
			URL:    u,
		})
		if res.Error == "" {
			t.Fatalf("expected SSRF error for %q, got success status=%d", u, res.StatusCode)
		}
	}

	// Block unsupported method
	badMethod := ExecuteLocalHTTP(ctx, protocol.LocalHTTPReq{
		Method: "TRACE",
		URL:    "http://127.0.0.1:1234/",
	})
	if badMethod.Error == "" {
		t.Fatal("expected unsupported method to fail")
	}

	// Block redirect to non-loopback origin
	redirSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://169.254.169.254/secret", http.StatusFound)
	}))
	defer redirSrv.Close()

	redirRes := ExecuteLocalHTTP(ctx, protocol.LocalHTTPReq{
		Method: "GET",
		URL:    redirSrv.URL,
	})
	if redirRes.Error == "" || !strings.Contains(redirRes.Error, "loopback") {
		t.Fatalf("expected non-loopback redirect error, got %+v", redirRes)
	}
}

func TestExecuteLocalHTTP_GETPostAndBasicAuth(t *testing.T) {
	ctx := context.Background()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wantAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte("Xiameng:secret"))
		if r.Header.Get("Authorization") != wantAuth {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodPost {
			body, _ := io.ReadAll(r.Body)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"echo":` + string(body) + `}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	authHeader := "Basic " + base64.StdEncoding.EncodeToString([]byte("Xiameng:secret"))

	getRes := ExecuteLocalHTTP(ctx, protocol.LocalHTTPReq{
		Method:  "GET",
		URL:     srv.URL + "/api/status",
		Headers: map[string]string{"Authorization": authHeader},
	})
	if getRes.Error != "" || getRes.StatusCode != 200 || string(getRes.Body) != `{"ok":true}` {
		t.Fatalf("GET failed: %+v", getRes)
	}

	postRes := ExecuteLocalHTTP(ctx, protocol.LocalHTTPReq{
		Method: "POST",
		URL:    srv.URL + "/api/store/proxies",
		Headers: map[string]string{
			"Authorization": authHeader,
			"Content-Type":  "application/json",
		},
		Body: []byte(`{"name":"test"}`),
	})
	if postRes.Error != "" || postRes.StatusCode != 201 || !strings.Contains(string(postRes.Body), `"name":"test"`) {
		t.Fatalf("POST failed: %+v", postRes)
	}

	// Test localhost variant
	localURL := strings.Replace(srv.URL, "127.0.0.1", "localhost", 1)
	lhRes := ExecuteLocalHTTP(ctx, protocol.LocalHTTPReq{
		Method:  "GET",
		URL:     localURL,
		Headers: map[string]string{"Authorization": authHeader},
	})
	if lhRes.Error != "" || lhRes.StatusCode != 200 {
		t.Fatalf("localhost GET failed: %+v", lhRes)
	}
}
