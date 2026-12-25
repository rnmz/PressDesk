package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"net/http"
	"strings"
	"time"
)

func Router(check func(context.Context) error, api ...API) http.Handler {
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			next.ServeHTTP(w, req)
		})
	})
	r.Use(newAuthLimiter().middleware)
	ok := func(w http.ResponseWriter, _ *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}
	r.Get("/api/v1/health", ok)
	r.Get("/api/v1/ready", func(w http.ResponseWriter, req *http.Request) {
		ctx, cancel := context.WithTimeout(req.Context(), 2*time.Second)
		defer cancel()
		if check(ctx) != nil {
			failure(w, 503, "DATABASE_UNAVAILABLE")
			return
		}
		ok(w, req)
	})
	for _, a := range api {
		a.mount(r)
	}
	r.NotFound(func(w http.ResponseWriter, _ *http.Request) { failure(w, 404, "NOT_FOUND") })
	r.MethodNotAllowed(func(w http.ResponseWriter, req *http.Request) {
		if allow := allowedMethods(r, req.URL.Path); allow != "" {
			w.Header().Set("Allow", allow)
		}
		failure(w, 405, "METHOD_NOT_ALLOWED")
	})
	return r
}

func allowedMethods(r *chi.Mux, path string) string {
	var allowed []string
	for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		if r.Match(chi.NewRouteContext(), method, path) {
			allowed = append(allowed, method)
		}
	}
	return strings.Join(allowed, ", ")
}
func failure(w http.ResponseWriter, status int, code string) {
	failureID(w, status, code, rand.Text())
}
func failureID(w http.ResponseWriter, status int, code, id string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": code, "message": http.StatusText(status), "requestId": id}})
}
