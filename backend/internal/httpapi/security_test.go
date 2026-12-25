package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSecurityHeaders(t *testing.T) {
	handler := SecurityHeaders(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	for key, want := range map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "no-referrer",
	} {
		if got := rec.Header().Get(key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
	csp := rec.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "script-src 'self'") || !strings.Contains(csp, "frame-ancestors 'none'") {
		t.Fatal("missing content security policy directives", csp)
	}
}

func TestAuthLimiter(t *testing.T) {
	limiter := newAuthLimiter()
	now := time.Now()
	for i := 0; i < 30; i++ {
		if !limiter.allow("peer", now) {
			t.Fatalf("request %d rejected", i)
		}
	}
	if limiter.allow("peer", now) || !limiter.allow("other", now) {
		t.Fatal("expected per-peer limit")
	}
	if !limiter.allow("peer", now.Add(2*time.Second)) {
		t.Fatal("expected token refill")
	}
}

func TestAuthThrottleUsesPeerNotForwardedHeader(t *testing.T) {
	handler := newAuthLimiter().middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	for i := 0; i <= 30; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
		req.RemoteAddr = "192.0.2.1:1234"
		req.Header.Set("X-Forwarded-For", strings.Repeat("x", i+1))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if i == 30 && (rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "") {
			t.Fatal("expected throttling", rec.Code)
		}
	}
}
