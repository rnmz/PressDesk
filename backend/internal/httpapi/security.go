package httpapi

import (
	"net"
	"net/http"
	"sync"
	"time"
)

// SecurityHeaders protects both the API and the application shell.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; worker-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'; object-src 'none'")
		next.ServeHTTP(w, r)
	})
}

type authBucket struct {
	tokens float64
	last   time.Time
}

type authLimiter struct {
	mu      sync.Mutex
	buckets map[string]authBucket
}

func newAuthLimiter() *authLimiter {
	return &authLimiter{buckets: make(map[string]authBucket)}
}

func (l *authLimiter) allow(peer string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	const capacity = 30
	const maxPeers = 4096
	b, exists := l.buckets[peer]
	if !exists {
		if len(l.buckets) >= maxPeers {
			for key, entry := range l.buckets {
				if now.Sub(entry.last) > 10*time.Minute {
					delete(l.buckets, key)
				}
			}
			if len(l.buckets) >= maxPeers {
				return false
			}
		}
		b = authBucket{tokens: capacity, last: now}
	}
	elapsed := now.Sub(b.last).Seconds()
	if elapsed > 0 {
		b.tokens = min(float64(capacity), b.tokens+elapsed/2)
	}
	b.last = now
	allowed := b.tokens >= 1
	if allowed {
		b.tokens--
	}
	l.buckets[peer] = b
	return allowed
}

func (l *authLimiter) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && (r.URL.Path == "/api/v1/auth/login" ||
			r.URL.Path == "/api/v1/auth/setup" || r.URL.Path == "/api/v1/auth/password") {
			peer, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				peer = r.RemoteAddr
			}
			if !l.allow(peer, time.Now()) {
				w.Header().Set("Retry-After", "2")
				failure(w, http.StatusTooManyRequests, "RATE_LIMITED")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
