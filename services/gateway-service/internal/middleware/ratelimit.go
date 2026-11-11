// Package middleware berisi HTTP middleware untuk keamanan, rate limiting,
// autentikasi JWT, dan propagasi trace pada API Gateway OmniFlow.
package middleware

import (
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	commondto "github.com/Ericko9/OmniFlow/packages/common-dto"
)

type bucket struct {
	tokens     float64
	lastRefill time.Time
}

// TokenBucketLimiter menerapkan algoritma Token Bucket per IP client / Tenant ID.
type TokenBucketLimiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	rps     float64
	burst   float64
}

// NewTokenBucketLimiter membuat instance rate limiter baru dengan kuota RPS dan kapasitas burst.
func NewTokenBucketLimiter(rps float64, burst int) *TokenBucketLimiter {
	if rps <= 0 {
		rps = 50.0
	}
	if burst <= 0 {
		burst = 100
	}
	return &TokenBucketLimiter{
		buckets: make(map[string]*bucket),
		rps:     rps,
		burst:   float64(burst),
	}
}

// Allow memeriksa apakah clientKey memiliki minimal 1 token tersedia dan mengembalikan sisa token.
func (l *TokenBucketLimiter) Allow(clientKey string) (bool, int) {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()

	b, exists := l.buckets[clientKey]
	if !exists {
		l.buckets[clientKey] = &bucket{
			tokens:     l.burst - 1,
			lastRefill: now,
		}
		return true, int(l.burst - 1)
	}

	elapsed := now.Sub(b.lastRefill).Seconds()
	if elapsed > 0 {
		b.tokens = math.Min(l.burst, b.tokens+(elapsed*l.rps))
		b.lastRefill = now
	}

	if b.tokens < 1.0 {
		return false, 0
	}

	b.tokens -= 1.0
	return true, int(math.Floor(b.tokens))
}

// CleanupStale menghapus bucket client yang tidak aktif melebihi durasi ttl.
func (l *TokenBucketLimiter) CleanupStale(ttl time.Duration) int {
	cutoff := time.Now().Add(-ttl)
	l.mu.Lock()
	defer l.mu.Unlock()

	removed := 0
	for k, b := range l.buckets {
		if b.lastRefill.Before(cutoff) {
			delete(l.buckets, k)
			removed++
		}
	}
	return removed
}

// Middleware membungkus http.Handler dengan proteksi rate limit Token Bucket.
func (l *TokenBucketLimiter) Middleware(next http.Handler) http.Handler {
	limitStr := strconv.Itoa(int(l.burst))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Jangan batasi endpoint healthcheck internal Kubernetes/Docker
		if r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
			next.ServeHTTP(w, r)
			return
		}

		clientKey := extractClientKey(r)
		allowed, remaining := l.Allow(clientKey)

		w.Header().Set("X-RateLimit-Limit", limitStr)
		w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))

		if !allowed {
			w.Header().Set("Retry-After", "1")
			errResp := commondto.NewErrorResponse(
				commondto.ErrCodeRateLimited,
				"Batas frekuensi permintaan (rate limit) terlampaui, silakan coba beberapa saat lagi",
				map[string]any{
					"client_key": clientKey,
					"limit_rps":  l.rps,
					"burst":      int(l.burst),
				},
				r.Header.Get("X-Request-ID"),
			)
			_ = commondto.WriteJSON(w, http.StatusTooManyRequests, errResp)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func extractClientKey(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		if ip := strings.TrimSpace(parts[0]); ip != "" {
			return ip
		}
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil && host != "" {
		return host
	}
	if r.RemoteAddr != "" {
		return r.RemoteAddr
	}
	return "unknown-client"
}
