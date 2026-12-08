package probe

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"xm-hub/internal/db"
	"xm-hub/internal/model"
	"xm-hub/internal/protocol"
)

// Sink receives probe results for live caching and WebSocket broadcast.
type Sink interface {
	UpdateProbeResult(res protocol.ProbeResult)
}

// Prober checks service HTTP/TCP availability concurrently.
type Prober struct {
	store      *db.Store
	sink       Sink
	interval   time.Duration
	httpClient *http.Client
	lastPrune  time.Time
	alertMu    sync.RWMutex
	alertHook  func(svc model.Service, res protocol.ProbeResult)
}

func (p *Prober) SetAlertHook(fn func(svc model.Service, res protocol.ProbeResult)) {
	p.alertMu.Lock()
	p.alertHook = fn
	p.alertMu.Unlock()
}

func NewProber(store *db.Store, sink Sink, intervalSec int) *Prober {
	if intervalSec < 5 {
		intervalSec = 30
	}
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // Allow self-signed local NAS certificates
	}
	return &Prober{
		store:    store,
		sink:     sink,
		interval: time.Duration(intervalSec) * time.Second,
		httpClient: &http.Client{
			Timeout:   5 * time.Second,
			Transport: tr,
		},
	}
}

func (p *Prober) Start(ctx context.Context) {
	// Run an initial sweep quickly after startup
	go func() {
		p.Sweep(ctx)
		ticker := time.NewTicker(p.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				p.Sweep(ctx)
			}
		}
	}()
}

func (p *Prober) Sweep(ctx context.Context) {
	services, err := p.store.ListServices(ctx)
	if err != nil {
		return
	}

	var toCheck []model.Service
	for _, svc := range services {
		if svc.ProbeType == "http" || svc.ProbeType == "tcp" {
			toCheck = append(toCheck, svc)
		}
	}
	if len(toCheck) == 0 {
		return
	}

	const workers = 16
	jobs := make(chan model.Service, len(toCheck))
	var wg sync.WaitGroup
	nWorkers := workers
	if len(toCheck) < nWorkers {
		nWorkers = len(toCheck)
	}

	for i := 0; i < nWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for svc := range jobs {
				if ctx.Err() != nil {
					return
				}
				res := p.CheckService(ctx, svc)
				p.recordResult(ctx, svc, res)
			}
		}()
	}

	for _, svc := range toCheck {
		jobs <- svc
	}
	close(jobs)
	wg.Wait()

	if p.store != nil && time.Since(p.lastPrune) >= time.Hour {
		p.lastPrune = time.Now()
		_ = p.store.PruneOldProbeSamples(ctx, time.Now().Add(-24*time.Hour).Unix())
	}
}

func (p *Prober) ProbeServiceAsync(svc model.Service) {
	if svc.ProbeType != "http" && svc.ProbeType != "tcp" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		res := p.CheckService(ctx, svc)
		p.recordResult(ctx, svc, res)
	}()
}

func (p *Prober) recordResult(ctx context.Context, svc model.Service, res protocol.ProbeResult) {
	p.sink.UpdateProbeResult(res)
	if p.store != nil {
		_ = p.store.InsertProbeSample(ctx, model.ServiceProbeSample{
			ServiceID:    svc.ID,
			Up:           res.Up,
			LatencyMs:    res.LatencyMs,
			StatusCode:   res.StatusCode,
			CertDaysLeft: res.CertDaysLeft,
			TSUnix:       res.CheckedAt,
		})
	}
	p.alertMu.RLock()
	hook := p.alertHook
	p.alertMu.RUnlock()
	if hook != nil {
		hook(svc, res)
	}
}

func (p *Prober) CheckService(ctx context.Context, svc model.Service) protocol.ProbeResult {
	target := strings.TrimSpace(svc.ProbeTarget)
	if target == "" {
		target = strings.TrimSpace(svc.InternalURL)
	}
	if target == "" {
		target = strings.TrimSpace(svc.ExternalURL)
	}

	now := time.Now().Unix()
	if target == "" {
		return protocol.ProbeResult{
			ServiceID: svc.ID,
			Up:        false,
			CheckedAt: now,
			Error:     "missing probe target",
		}
	}

	switch svc.ProbeType {
	case "http":
		res := p.checkHTTP(ctx, svc.ID, target, now)
		if res.CertDaysLeft == nil && strings.HasPrefix(strings.ToLower(strings.TrimSpace(svc.ExternalURL)), "https://") {
			if exp := p.checkTLSCert(ctx, svc.ExternalURL); exp != nil {
				days := int(time.Until(*exp).Hours() / 24)
				res.CertDaysLeft = &days
				res.CertNotAfter = exp.UTC().Format(time.RFC3339)
			}
		}
		return res
	case "tcp":
		return p.checkTCP(ctx, svc.ID, target, now)
	default:
		return protocol.ProbeResult{ServiceID: svc.ID, CheckedAt: now}
	}
}

func (p *Prober) checkHTTP(ctx context.Context, serviceID, target string, checkedAt int64) protocol.ProbeResult {
	if !strings.HasPrefix(target, "http://") && !strings.HasPrefix(target, "https://") {
		target = "http://" + target
	}

	start := time.Now()
	statusCode, certExp, err := p.doHTTP(ctx, http.MethodHead, target)
	if err != nil || statusCode == http.StatusMethodNotAllowed || statusCode == http.StatusNotImplemented || statusCode == http.StatusBadRequest {
		statusCode, certExp, err = p.doHTTP(ctx, http.MethodGet, target)
	}
	latency := time.Since(start).Milliseconds()

	res := protocol.ProbeResult{
		ServiceID:  serviceID,
		LatencyMs:  latency,
		StatusCode: statusCode,
		CheckedAt:  checkedAt,
	}
	if certExp != nil {
		days := int(time.Until(*certExp).Hours() / 24)
		res.CertDaysLeft = &days
		res.CertNotAfter = certExp.UTC().Format(time.RFC3339)
	}
	if err != nil {
		res.Up = false
		res.Error = err.Error()
		return res
	}
	res.Up = statusCode > 0 && statusCode < 500
	return res
}

func (p *Prober) doHTTP(ctx context.Context, method, target string) (int, *time.Time, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, method, target, nil)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("User-Agent", "XM-Hub-Prober/1.0")
	resp, err := p.httpClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	var certExp *time.Time
	if resp.TLS != nil && len(resp.TLS.PeerCertificates) > 0 {
		exp := resp.TLS.PeerCertificates[0].NotAfter
		certExp = &exp
	}
	_ = resp.Body.Close()
	return resp.StatusCode, certExp, nil
}

func (p *Prober) checkTLSCert(ctx context.Context, rawURL string) *time.Time {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Host == "" {
		return nil
	}
	addr := u.Host
	if !strings.Contains(addr, ":") {
		addr = net.JoinHostPort(addr, "443")
	}
	d := &net.Dialer{Timeout: 4 * time.Second}
	conn, err := tls.DialWithDialer(d, "tcp", addr, &tls.Config{
		ServerName:         u.Hostname(),
		InsecureSkipVerify: true,
	})
	if err != nil {
		return nil
	}
	defer conn.Close()
	certs := conn.ConnectionState().PeerCertificates
	if len(certs) == 0 {
		return nil
	}
	exp := certs[0].NotAfter
	return &exp
}

func (p *Prober) checkTCP(ctx context.Context, serviceID, target string, checkedAt int64) protocol.ProbeResult {
	addr := normalizeTCPAddr(target)
	start := time.Now()
	d := net.Dialer{Timeout: 5 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", addr)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		return protocol.ProbeResult{
			ServiceID: serviceID,
			Up:        false,
			LatencyMs: latency,
			CheckedAt: checkedAt,
			Error:     err.Error(),
		}
	}
	_ = conn.Close()
	return protocol.ProbeResult{
		ServiceID: serviceID,
		Up:        true,
		LatencyMs: latency,
		CheckedAt: checkedAt,
	}
}

func normalizeTCPAddr(target string) string {
	if strings.Contains(target, "://") {
		if u, err := url.Parse(target); err == nil && u.Host != "" {
			if strings.Contains(u.Host, ":") {
				return u.Host
			}
			if u.Scheme == "https" {
				return net.JoinHostPort(u.Host, "443")
			}
			return net.JoinHostPort(u.Host, "80")
		}
	}
	return target
}
