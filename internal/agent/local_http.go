package agent

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"xm-hub/internal/protocol"
)

const (
	maxLocalHTTPBodyBytes = 2 << 20 // 2 MiB
	defaultLocalHTTPTimeout = 10 * time.Second
	maxLocalHTTPTimeout     = 15 * time.Second
)

// ValidateLoopbackURL verifies that rawURL is http/https pointing strictly to localhost / loopback IPs.
func ValidateLoopbackURL(rawURL string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return nil, fmt.Errorf("invalid url: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return nil, fmt.Errorf("unsupported scheme %q: only http and https are allowed", u.Scheme)
	}
	host := strings.ToLower(strings.TrimSpace(u.Hostname()))
	if host == "" {
		return nil, fmt.Errorf("missing url host")
	}
	if host != "localhost" && host != "127.0.0.1" && host != "::1" {
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			return nil, fmt.Errorf("host %q is not allowed: only loopback targets are permitted", host)
		}
	}
	return u, nil
}

func isAllowedHTTPMethod(method string) (string, bool) {
	m := strings.ToUpper(strings.TrimSpace(method))
	if m == "" {
		m = http.MethodGet
	}
	switch m {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch, http.MethodHead:
		return m, true
	default:
		return "", false
	}
}

// ExecuteLocalHTTP executes a strictly loopback-only HTTP request on behalf of xmhub server.
func ExecuteLocalHTTP(ctx context.Context, req protocol.LocalHTTPReq) protocol.LocalHTTPResp {
	if _, err := ValidateLoopbackURL(req.URL); err != nil {
		return protocol.LocalHTTPResp{Error: err.Error()}
	}

	method, ok := isAllowedHTTPMethod(req.Method)
	if !ok {
		return protocol.LocalHTTPResp{Error: fmt.Sprintf("unsupported HTTP method %q", req.Method)}
	}

	timeout := defaultLocalHTTPTimeout
	if req.TimeoutSec > 0 {
		timeout = time.Duration(req.TimeoutSec) * time.Second
		if timeout > maxLocalHTTPTimeout {
			timeout = maxLocalHTTPTimeout
		}
	}

	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var bodyReader io.Reader
	if len(req.Body) > 0 {
		bodyReader = bytes.NewReader(req.Body)
	}

	httpReq, err := http.NewRequestWithContext(reqCtx, method, req.URL, bodyReader)
	if err != nil {
		return protocol.LocalHTTPResp{Error: err.Error()}
	}
	for k, v := range req.Headers {
		if strings.TrimSpace(k) != "" {
			httpReq.Header.Set(k, v)
		}
	}

	// Pin transport dialer strictly to resolved loopback IPs so DNS/hosts rebinding cannot escape localhost.
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	transport := &http.Transport{
		DialContext: func(dCtx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := net.DefaultResolver.LookupIPAddr(dCtx, host)
			if err != nil {
				return nil, err
			}
			var lastErr error
			tried := 0
			for _, ipAddr := range ips {
				if !ipAddr.IP.IsLoopback() {
					continue
				}
				tried++
				conn, dialErr := dialer.DialContext(dCtx, network, net.JoinHostPort(ipAddr.IP.String(), port))
				if dialErr == nil {
					return conn, nil
				}
				lastErr = dialErr
			}
			if tried == 0 {
				return nil, fmt.Errorf("resolved address for %q is not loopback", host)
			}
			return nil, lastErr
		},
	}
	defer transport.CloseIdleConnections()

	client := &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(nextReq *http.Request, via []*http.Request) error {
			if _, err := ValidateLoopbackURL(nextReq.URL.String()); err != nil {
				return fmt.Errorf("blocked non-loopback redirect: %w", err)
			}
			if len(via) >= 5 {
				return fmt.Errorf("stopped after 5 redirects")
			}
			return nil
		},
	}

	resp, err := client.Do(httpReq)
	if err != nil {
		return protocol.LocalHTTPResp{Error: err.Error()}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxLocalHTTPBodyBytes+1))
	if err != nil {
		return protocol.LocalHTTPResp{Error: err.Error()}
	}
	if len(respBody) > maxLocalHTTPBodyBytes {
		return protocol.LocalHTTPResp{Error: "response body exceeds 2 MiB limit"}
	}

	headers := make(map[string]string)
	for k, vals := range resp.Header {
		if len(vals) > 0 {
			headers[k] = vals[0]
		}
	}

	return protocol.LocalHTTPResp{
		StatusCode: resp.StatusCode,
		Headers:    headers,
		Body:       respBody,
	}
}
