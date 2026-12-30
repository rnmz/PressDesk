package httpapi

import (
	"context"
	"github.com/go-chi/chi/v5"
	"net/http"
	"pressdesk/internal/admin"
	"pressdesk/internal/issues"
)

func command[T, R any](a API, fn func(context.Context, admin.Request, string, T) (R, error)) http.HandlerFunc {
	return a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		data, e := body[T](r)
		if e != nil {
			return nil, e
		}
		return fn(r.Context(), q, chi.URLParam(r, "id"), data)
	})
}
func (a API) issues(r chi.Router) {
	s := issues.Service{Service: a.Service}
	const rules = "/api/v1/publications/{id}/schedules"
	const base = "/api/v1/issues"
	r.Get("/api/v1/reports/month", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		v := r.URL.Query()
		return s.MonthReport(r.Context(), q, v.Get("publicationId"), v.Get("month"))
	}))
	r.Put(base+"/{id}/cost", command(a, s.SaveCost))
	r.Get(rules, a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		return s.Schedule(r.Context(), q, chi.URLParam(r, "id"))
	}))
	r.Put(rules, command(a, s.SaveSchedule))
	r.Post(rules+"/generate", command(a, s.Generate))
	r.Get(base, a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		v := r.URL.Query()
		return s.List(r.Context(), q, v.Get("publicationId"), v.Get("from"), v.Get("to"), v.Get("cursor"), v.Get("status"), v.Get("basis"))
	}))
	r.Get(base+"/{id}", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		return s.Detail(r.Context(), q, chi.URLParam(r, "id"))
	}))
	r.Post(base, command(a, s.Save))
	r.Put(base+"/{id}", command(a, s.Save))
	r.Post(base+"/{id}/status", command(a, s.Change))
}
