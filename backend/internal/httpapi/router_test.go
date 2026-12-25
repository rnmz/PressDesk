package httpapi

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestChecks(t *testing.T) {
	for _, tc := range []struct {
		path   string
		down   bool
		status int
		want   string
	}{
		{"health", true, 200, "ok"}, {"ready", false, 200, "ok"}, {"ready", true, 503, "DATABASE_UNAVAILABLE"}, {"unknown", false, 404, "NOT_FOUND"},
	} {
		r := Router(func(ctx context.Context) error {
			if _, ok := ctx.Deadline(); !ok {
				t.Error("no timeout")
			}
			if tc.down {
				return errors.New("private")
			}
			return nil
		})
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/"+tc.path, nil))
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.want) || strings.Contains(w.Body.String(), "private") {
			t.Fatal(w)
		}
	}
}

func TestMethodNotAllowedAdvertisesAllowedMethods(t *testing.T) {
	r := Router(func(context.Context) error { return nil }, API{})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/auth/logout", nil))
	if w.Code != 405 || w.Header().Get("Allow") != "POST" || !strings.Contains(w.Body.String(), "METHOD_NOT_ALLOWED") {
		t.Fatalf("unexpected response: %d Allow=%q %s", w.Code, w.Header().Get("Allow"), w.Body.String())
	}
}

func TestBodyLimits(t *testing.T) {
	for _, tc := range []struct {
		method, path, pattern, mediaType string
		upload                           int64
		want                             int64
	}{
		{"POST", "/api/v1/orders", "/api/v1/orders", "application/json", 0, largeBodyLimit},
		{"PUT", "/api/v1/orders/abc", "/api/v1/orders/{id}", "application/json", 0, largeBodyLimit},
		{"POST", "/api/v1/orders/abc/status", "/api/v1/orders/{id}/status", "application/json", 0, jsonBodyLimit},
		{"PUT", "/api/v1/issues/abc/layout", "/api/v1/issues/{id}/layout", "application/json", 0, largeBodyLimit},
		{"POST", "/api/v1/orders/a/ads/b/attachments", "/api/v1/orders/{id}/ads/{adId}/attachments", "application/octet-stream", 4096, 4096},
		{"POST", "/api/v1/orders/a/ads/b/attachments", "/api/v1/orders/{id}/ads/{adId}/attachments", "application/octet-stream", 0, 20 << 20},
	} {
		if got := bodyLimit(tc.method, tc.path, tc.pattern, tc.mediaType, tc.upload); got != tc.want {
			t.Errorf("%s %s: got %d, want %d", tc.method, tc.path, got, tc.want)
		}
	}
}
