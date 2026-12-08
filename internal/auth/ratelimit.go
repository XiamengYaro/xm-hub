package auth

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// RateLimiter tracks sliding-window attempts per client IP.
type RateLimiter struct {
	mu      sync.Mutex
	max     int
	window  time.Duration
	buckets map[string][]time.Time
	nowFunc func() time.Time
}

func NewRateLimiter(maxAttempts int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{
		max:     maxAttempts,
		window:  window,
		buckets: make(map[string][]time.Time),
		nowFunc: time.Now,
	}
	return rl
}

// Allow checks and records an attempt for key (e.g. client IP). Returns false when rate limited.
func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := rl.nowFunc()
	cutoff := now.Add(-rl.window)

	// Opportunistic cleanup when map grows
	if len(rl.buckets) > 256 {
		for k, times := range rl.buckets {
			kept := filterRecent(times, cutoff)
			if len(kept) == 0 {
				delete(rl.buckets, k)
			} else {
				rl.buckets[k] = kept
			}
		}
	}

	recent := filterRecent(rl.buckets[key], cutoff)
	if len(recent) >= rl.max {
		rl.buckets[key] = recent
		return false
	}
	rl.buckets[key] = append(recent, now)
	return true
}

func filterRecent(times []time.Time, cutoff time.Time) []time.Time {
	var out []time.Time
	for _, t := range times {
		if t.After(cutoff) {
			out = append(out, t)
		}
	}
	return out
}

// ClientIP extracts best-effort client IP from HTTP request.
func ClientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		if first, _, ok := strings.Cut(xff, ","); ok {
			return strings.TrimSpace(first)
		}
		return xff
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return xri
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}
