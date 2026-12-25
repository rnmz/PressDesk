package httpapi

import (
	"github.com/go-chi/chi/v5"
	"net/http"
	"pressdesk/internal/admin"
	"pressdesk/internal/payments"
)

func (a API) payments(r chi.Router) {
	s := payments.Service{Service: a.Service}
	r.Get("/api/v1/payments/orders", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		items, next, err := s.Candidates(r.Context(), q, r.URL.Query().Get("q"), r.URL.Query().Get("cursor"))
		return map[string]any{"items": items, "nextCursor": next}, err
	}))
	r.Get("/api/v1/payments/orders/{id}", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		return s.Candidate(r.Context(), q, chi.URLParam(r, "id"))
	}))
	r.Get("/api/v1/payments/orders/{id}/targets", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		items, next, err := s.Targets(r.Context(), q, chi.URLParam(r, "id"), r.URL.Query().Get("currency"), r.URL.Query().Get("cursor"), r.URL.Query().Get("q"))
		return map[string]any{"items": items, "nextCursor": next}, err
	}))
	r.Get("/api/v1/payments", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		v := r.URL.Query()
		return s.List(r.Context(), q, v.Get("orderId"), v.Get("customerId"), v.Get("cursor"))
	}))
	r.Post("/api/v1/payments", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		in, err := body[payments.Receipt](r)
		if err != nil {
			return nil, err
		}
		return s.Receive(r.Context(), q, in)
	}))
	r.Get("/api/v1/payments/{id}", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		return s.Detail(r.Context(), q, chi.URLParam(r, "id"))
	}))
	r.Post("/api/v1/payments/{id}/events", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		in, err := body[payments.Command](r)
		if err != nil {
			return nil, err
		}
		return s.Apply(r.Context(), q, chi.URLParam(r, "id"), in)
	}))
	for _, route := range []struct {
		path     string
		customer bool
	}{
		{"/api/v1/orders/{id}/payment-balance", false},
		{"/api/v1/customers/{id}/payment-balances", true},
	} {
		r.Get(route.path, a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
			return s.Balances(r.Context(), q, chi.URLParam(r, "id"), route.customer)
		}))
	}
}
