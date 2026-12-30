package httpapi

import (
	"context"
	"crypto/rand"
	"errors"
	"github.com/go-chi/chi/v5"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"pressdesk/internal/admin"
	"pressdesk/internal/commerce"
	"pressdesk/internal/media"
	"strconv"
)

func filters(r *http.Request) commerce.Filter {
	v := r.URL.Query()
	return commerce.Filter{Search: v.Get("q"), Cursor: v.Get("cursor"), Kind: v.Get("kind"), State: v.Get("state"), Date: v.Get("date"), Available: v.Get("available"), Currency: v.Get("currency")}
}
func catalogCommand[T, R any](a API, fn func(context.Context, admin.Request, string, string, T) (R, error)) http.HandlerFunc {
	return a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		data, e := body[T](r)
		if e != nil {
			return nil, e
		}
		return fn(r.Context(), q, chi.URLParam(r, "publicationId"), chi.URLParam(r, "id"), data)
	})
}
func (a API) commerce(r chi.Router) {
	s := commerce.Service{Service: a.Service}
	o := commerce.Orders{Service: a.Service}
	const customers = "/api/v1/customers"
	const blocks = "/api/v1/publications/{publicationId}/block-types"
	const tariffs = blocks + "/{id}/tariffs"
	r.Get(customers, a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		return s.Customers(r.Context(), q, filters(r))
	}))
	r.Get(customers+"/{id}", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		return s.Customer(r.Context(), q, chi.URLParam(r, "id"))
	}))
	r.Post(customers, command(a, s.SaveCustomer))
	r.Put(customers+"/{id}", command(a, s.SaveCustomer))
	r.Get(blocks, a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		return s.Blocks(r.Context(), q, chi.URLParam(r, "publicationId"), "", filters(r))
	}))
	r.Get(blocks+"/{id}", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		p, e := s.Blocks(r.Context(), q, chi.URLParam(r, "publicationId"), chi.URLParam(r, "id"), commerce.Filter{Date: r.URL.Query().Get("date")})
		if e != nil {
			return nil, e
		}
		if len(p.Items) == 0 {
			return nil, admin.Missing
		}
		return p.Items[0], nil
	}))
	r.Post(blocks, catalogCommand(a, s.SaveBlock))
	r.Put(blocks+"/{id}", catalogCommand(a, s.SaveBlock))
	r.Get(tariffs, a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		return s.History(r.Context(), q, chi.URLParam(r, "publicationId"), chi.URLParam(r, "id"), filters(r))
	}))
	r.Post(tariffs, catalogCommand(a, s.Price))
	r.Get("/api/v1/orders", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		v := r.URL.Query()
		return o.List(r.Context(), q, v.Get("q"), v.Get("cursor"), v.Get("customerId"), v.Get("status"), v.Get("issueId"))
	}))
	r.Get("/api/v1/orders/{id}", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		return o.Detail(r.Context(), q, chi.URLParam(r, "id"))
	}))
	r.Post("/api/v1/orders", command(a, o.Save))
	r.Put("/api/v1/orders/{id}", command(a, o.Save))
	r.Get("/api/v1/orders/{id}/ads/{adId}/attachments", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		return o.Attachments(r.Context(), q, chi.URLParam(r, "id"), chi.URLParam(r, "adId"))
	}))
	r.Post("/api/v1/orders/{id}/ads/{adId}/attachments", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		if e := o.CanAttach(r.Context(), q, chi.URLParam(r, "id"), chi.URLParam(r, "adId")); e != nil {
			return nil, e
		}
		name := r.URL.Query().Get("filename")
		if name == "" {
			return nil, admin.Invalid
		}
		stored, e := (media.Store{Root: a.StorageRoot, Limit: a.UploadLimit}).Put(r.Body, name)
		if e != nil {
			if errors.Is(e, media.ErrInvalid) {
				return nil, admin.Invalid
			}
			return nil, e
		}
		result, e := o.AddAttachment(r.Context(), q, chi.URLParam(r, "id"), chi.URLParam(r, "adId"), stored)
		if e != nil {
			_ = (media.Store{Root: a.StorageRoot}).Remove(stored.Key)
			return nil, e
		}
		return result, nil
	}))
	r.Get("/api/v1/orders/{id}/ads/{adId}/attachments/{attachmentId}/file", func(w http.ResponseWriter, r *http.Request) {
		q := admin.Request{ID: rand.Text()}
		w.Header().Set("X-Request-ID", q.ID)
		if c, e := r.Cookie("pressdesk"); e == nil {
			q.Token = c.Value
		}
		file, e := o.Attachment(r.Context(), q, chi.URLParam(r, "id"), chi.URLParam(r, "adId"), chi.URLParam(r, "attachmentId"))
		if e != nil {
			a.respondError(w, r, q, e)
			return
		}
		f, e := (media.Store{Root: a.StorageRoot}).Open(file.Key)
		if e != nil {
			slog.Error("attachment file missing", "requestId", q.ID)
			failureID(w, 404, "NOT_FOUND", q.ID)
			return
		}
		defer f.Close()
		w.Header().Set("Content-Type", file.ContentType)
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": file.FileName}))
		w.Header().Set("Content-Length", strconv.FormatInt(file.Size, 10))
		_, _ = io.Copy(w, f)
	})
	r.Post("/api/v1/orders/{id}/status", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		data, e := body[commerce.OrderTransition](r)
		if e != nil {
			return nil, e
		}
		return o.Transition(r.Context(), q, chi.URLParam(r, "id"), data)
	}))
	r.Post("/api/v1/orders/{id}/appearances/{appearanceId}/status", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		data, e := body[commerce.AppearanceTransition](r)
		if e != nil {
			return nil, e
		}
		return o.Appearance(r.Context(), q, chi.URLParam(r, "id"), chi.URLParam(r, "appearanceId"), data)
	}))
}
