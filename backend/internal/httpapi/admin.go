package httpapi

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"pressdesk/internal/admin"
	"pressdesk/internal/commerce"
	"pressdesk/internal/issues"
	"pressdesk/internal/layouts"
	"pressdesk/internal/media"
	"pressdesk/internal/payments"
	"strings"
)

type API struct {
	Service     admin.Service
	Secure      bool
	StorageRoot string
	UploadLimit int64
	Renderer    layouts.Renderer
}
type handler func(http.ResponseWriter, *http.Request, admin.Request) (any, error)

const (
	jsonBodyLimit  = 32 << 10
	largeBodyLimit = 4 << 20
)

// bodyLimit returns the request body cap for a write route. Order saves and
// layout documents may legitimately exceed the default JSON limit.
func bodyLimit(method, path, pattern, mediaType string, uploadLimit int64) int64 {
	attachmentUpload := strings.Contains(pattern, "/attachments") && mediaType == "application/octet-stream"
	switch {
	case method == "PUT" && pattern == "/api/v1/publications/{id}/design":
		return 20 << 20
	case attachmentUpload:
		return (media.Store{Limit: uploadLimit}).MaxSize()
	case method == "PUT" && (strings.HasSuffix(path, "/layout") || strings.HasSuffix(path, "/layout/draft")):
		return 32 << 20
	case method == "POST" && pattern == "/api/v1/orders":
		return largeBodyLimit
	case method == "PUT" && pattern == "/api/v1/orders/{id}":
		return largeBodyLimit
	default:
		return jsonBodyLimit
	}
}

func (a API) respondError(w http.ResponseWriter, r *http.Request, q admin.Request, e error) {
	status := map[error]int{admin.Invalid: 400, admin.Denied: 403, admin.Unauthorized: 401, admin.Missing: 404, admin.Conflict: 409, admin.LastAdmin: 409, admin.Busy: 429, commerce.InvalidSize: 400, commerce.InvalidPrice: 400, commerce.Backdated: 400, payments.OrderIneligible: 409, payments.ExceedsBalance: 409}[e]
	if e == commerce.OrderRequestChanged || e == commerce.TariffMissing || e == commerce.BlockUnavailable || e == commerce.FrameMissing || e == issues.LayoutPagesLocked || e == commerce.IntakeClosed || e == commerce.OrderUnconfirmed || e == commerce.OrderUnfinished || e == issues.ActiveBookings || e == payments.ExceedsAvailable || e == payments.TargetExceeded || e == payments.ReleaseExceeded || e == payments.ReversalUnavailable || e == commerce.OrderHasPayments || e == commerce.OrderHasPublished || e == commerce.PlacementIssueLocked || e == issues.NotPrintReady || e == layouts.NotReady || e == layouts.RendererUnavailable {
		status = 409
	}
	if status == 0 {
		slog.Error("request failed", "requestId", q.ID, "route", chi.RouteContext(r.Context()).RoutePattern())
		failureID(w, 500, "INTERNAL_ERROR", q.ID)
		return
	}
	failureID(w, status, e.Error(), q.ID)
}

func (a API) handle(h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := admin.Request{ID: rand.Text()}
		w.Header().Set("X-Request-ID", q.ID)
		if c, e := r.Cookie("pressdesk"); e == nil {
			q.Token = c.Value
		}
		if r.Method != "GET" {
			mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
			pattern := chi.RouteContext(r.Context()).RoutePattern()
			attachmentUpload := strings.Contains(pattern, "/attachments") && mediaType == "application/octet-stream"
			if mediaType != "application/json" && !attachmentUpload || r.Header.Get("X-PressDesk") != "1" || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
				failureID(w, 403, "FORBIDDEN", q.ID)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, bodyLimit(r.Method, r.URL.Path, pattern, mediaType, a.UploadLimit))
		}
		out, e := h(w, r, q)
		if e != nil {
			a.respondError(w, r, q, e)
			return
		}
		if pdf, ok := out.(proofPDF); ok {
			w.Header().Set("Cache-Control", "private, no-store")
			w.Header().Set("Content-Type", "application/pdf")
			w.Header().Set("Content-Disposition", "attachment; filename=proof.pdf")
			_, _ = w.Write(pdf)
			return
		}
		if out == nil {
			out = map[string]string{"status": "ok"}
		}
		json.NewEncoder(w).Encode(out)
	}
}
func body[T any](r *http.Request) (T, error) {
	var value *T
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(&value) != nil || value == nil || !errors.Is(d.Decode(new(any)), io.EOF) {
		var zero T
		return zero, admin.Invalid
	}
	return *value, nil
}
func (a API) cookie(w http.ResponseWriter, token string) {
	age := 28800
	if token == "" {
		age = -1
	}
	http.SetCookie(w, &http.Cookie{Name: "pressdesk", Value: token, Path: "/api/v1", MaxAge: age, Secure: a.Secure, HttpOnly: true, SameSite: http.SameSiteStrictMode})
}
func (a API) mount(r chi.Router) {
	a.issues(r)
	a.layouts(r)
	a.commerce(r)
	a.payments(r)
	s := a.Service
	r.Get("/api/v1/auth/setup", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		empty, e := s.Empty(r.Context())
		return map[string]bool{"required": empty}, e
	}))
	r.Post("/api/v1/auth/setup", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		in, e := body[admin.Setup](r)
		if e != nil {
			return nil, e
		}
		return nil, s.Initialize(r.Context(), q, in)
	}))
	r.Get("/api/v1/auth/me", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		return s.Me(r.Context(), q)
	}))
	r.Post("/api/v1/auth/login", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		in, e := body[admin.Login](r)
		if e != nil {
			return nil, e
		}
		token, e := s.Login(r.Context(), q, in)
		if e == nil {
			a.cookie(w, token)
		}
		return nil, e
	}))
	r.Post("/api/v1/auth/logout", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		if _, e := body[struct{}](r); e != nil {
			return nil, e
		}
		e := s.Logout(r.Context(), q)
		if e == nil {
			a.cookie(w, "")
		}
		return nil, e
	}))
	r.Post("/api/v1/auth/password", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		in, e := body[admin.Password](r)
		if e != nil {
			return nil, e
		}
		e = s.Change(r.Context(), q, in)
		if e == nil {
			a.cookie(w, "")
		}
		return nil, e
	}))
	r.Get("/api/v1/permissions", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		m, e := s.Me(r.Context(), q)
		if e != nil {
			return nil, e
		}
		if !m.Can("roles.manage") {
			return nil, admin.Denied
		}
		return map[string]any{"items": admin.Permissions, "nextCursor": ""}, nil
	}))
	for _, kind := range []string{"users", "roles", "publications", "audit"} {
		r.Get("/api/v1/"+kind, a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
			return s.List(r.Context(), q, kind, r.URL.Query().Get("cursor"), r.URL.Query().Get("q"), r.URL.Query().Get("state"))
		}))
	}
	register[admin.User](r, a, "users")
	register[admin.Role](r, a, "roles")
	register[admin.Publication](r, a, "publications")
}
func register[T any](r chi.Router, a API, kind string) {
	save := a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		in, e := body[T](r)
		if e != nil {
			return nil, e
		}
		id, e := a.Service.Save(r.Context(), q, chi.URLParam(r, "id"), in)
		return map[string]string{"id": id}, e
	})
	r.Post("/api/v1/"+kind, save)
	r.Put("/api/v1/"+kind+"/{id}", save)
}
