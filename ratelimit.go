package main

import (
	"log"
	"net/http"
	"sync"
	"time"
)

// rateLimiter implements per-IP sliding window rate limiting.
type rateLimiter struct {
	mu       sync.Mutex
	requests map[string]*windowEntry
	limit    int           // max requests per window
	window   time.Duration // sliding window duration (default 1min)
}

type windowEntry struct {
	count    int
	windowStart time.Time
}

var globalRateLimiter = &rateLimiter{
	requests: make(map[string]*windowEntry),
	limit:    30,
	window:   time.Minute,
}

// setLimit configures the rate limit (max requests per minute).
func (rl *rateLimiter) setLimit(n int) {
	if n > 0 {
		rl.mu.Lock()
		rl.limit = n
		rl.mu.Unlock()
	}
}

// allow checks whether a request from the given IP is within the rate limit.
// Returns true if the request is allowed.
func (rl *rateLimiter) allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	entry, exists := rl.requests[ip]

	if !exists || now.Sub(entry.windowStart) > rl.window {
		// Start a new window
		rl.requests[ip] = &windowEntry{
			count:       1,
			windowStart: now,
		}
		return true
	}

	if entry.count >= rl.limit {
		return false
	}

	entry.count++
	return true
}

// cleanup removes entries that haven't been touched in 2x the window duration.
func (rl *rateLimiter) cleanup() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	cutoff := time.Now().Add(-2 * rl.window)
	for ip, entry := range rl.requests {
		if entry.windowStart.Before(cutoff) {
			delete(rl.requests, ip)
		}
	}
}

// startCleanup runs the cleanup loop in the background.
func (rl *rateLimiter) startCleanup() {
	go func() {
		t := time.NewTicker(5 * time.Minute)
		defer t.Stop()
		for range t.C {
			rl.cleanup()
		}
	}()
}

// rateLimitMiddleware wraps a handler with per-IP rate limiting.
func rateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract client IP: respect X-Forwarded-For (Traefik/Cloudflare) and X-Real-IP
		ip := r.RemoteAddr
		if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
			// Take the first IP in the chain
			if idx := stringsIndex(fwd, ","); idx >= 0 {
				ip = fwd[:idx]
			} else {
				ip = fwd
			}
		} else if real := r.Header.Get("X-Real-IP"); real != "" {
			ip = real
		}

		// Strip port from RemoteAddr (format "ip:port")
		if idx := stringsLastIndex(ip, ":"); idx >= 0 {
			ip = ip[:idx]
		}

		if !globalRateLimiter.allow(ip) {
			w.Header().Set("Retry-After", "60")
			jsonErr(w, 429, "rate limit exceeded — try again in 60 seconds")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// stringsIndex is a small helper to avoid importing strings in this file.
func stringsIndex(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

// stringsLastIndex returns the index of the last instance of substr in s.
func stringsLastIndex(s, substr string) int {
	for i := len(s) - len(substr); i >= 0; i-- {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func init() {
	log.Printf("rate-limit: 30 requests/min per IP (configurable via --rate-limit flag)")
	globalRateLimiter.startCleanup()
}
