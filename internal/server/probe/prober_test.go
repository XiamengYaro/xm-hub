package probe

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"xm-hub/internal/model"
	"xm-hub/internal/protocol"
)

type noopSink struct{}

func (noopSink) UpdateProbeResult(protocol.ProbeResult) {}

func TestHTTPAndTCPProbes(t *testing.T) {
	prober := NewProber(nil, noopSink{}, 30)
	ctx := context.Background()

	// HTTP 200 OK
	okSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer okSrv.Close()

	res := prober.CheckService(ctx, model.Service{
		ID:        "svc-ok",
		ProbeType: "http",
		ProbeTarget: okSrv.URL,
	})
	if !res.Up || res.StatusCode != 200 {
		t.Fatalf("expected HTTP probe up, got %+v", res)
	}

	// HTTP 405 on HEAD falls back to GET
	headRejectSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer headRejectSrv.Close()

	res = prober.CheckService(ctx, model.Service{
		ID:          "svc-fallback",
		ProbeType:   "http",
		InternalURL: headRejectSrv.URL,
	})
	if !res.Up || res.StatusCode != 200 {
		t.Fatalf("expected GET fallback probe up, got %+v", res)
	}

	// HTTP 500 -> down
	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer errSrv.Close()

	res = prober.CheckService(ctx, model.Service{
		ID:          "svc-500",
		ProbeType:   "http",
		ProbeTarget: errSrv.URL,
	})
	if res.Up {
		t.Fatalf("expected 500 response to report down, got %+v", res)
	}

	// TCP probe
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("tcp listen: %v", err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()

	res = prober.CheckService(ctx, model.Service{
		ID:          "svc-tcp",
		ProbeType:   "tcp",
		ProbeTarget: "http://" + ln.Addr().String(),
	})
	if !res.Up {
		t.Fatalf("expected TCP probe up, got %+v", res)
	}

	// HTTPS TLS cert expiry extraction
	tlsSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer tlsSrv.Close()

	tlsRes := prober.CheckService(ctx, model.Service{
		ID:          "svc-tls",
		ProbeType:   "http",
		ProbeTarget: tlsSrv.URL,
	})
	if !tlsRes.Up || tlsRes.CertDaysLeft == nil {
		t.Fatalf("expected HTTPS cert_days_left to be populated, got %+v", tlsRes)
	}
}
