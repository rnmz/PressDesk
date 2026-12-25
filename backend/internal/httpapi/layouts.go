package httpapi

import (
	"crypto/rand"
	"io"
	"net/http"
	"pressdesk/internal/admin"
	"pressdesk/internal/layouts"
	"pressdesk/internal/media"

	"github.com/go-chi/chi/v5"
)

func (a API) layouts(r chi.Router) {
	s := layouts.Service{Service: a.Service, Store: media.Store{Root: a.StorageRoot}, Renderer: a.Renderer}
	const base = "/api/v1/issues/{id}"
	r.Get(base+"/layout/assets/{attachmentId}", func(w http.ResponseWriter, r *http.Request) {
		q := admin.Request{ID: rand.Text()}
		w.Header().Set("X-Request-ID", q.ID)
		if c, e := r.Cookie("pressdesk"); e == nil {
			q.Token = c.Value
		}
		key, mime, e := s.Asset(r.Context(), q, chi.URLParam(r, "id"), chi.URLParam(r, "attachmentId"))
		if e != nil {
			a.respondError(w, r, q, e)
			return
		}
		f, e := (media.Store{Root: a.StorageRoot}).Open(key)
		if e != nil {
			failureID(w, 404, "NOT_FOUND", q.ID)
			return
		}
		defer f.Close()
		w.Header().Set("Content-Type", mime)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_, _ = io.Copy(w, f)
	})
	r.Get(base+"/layout", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		return s.Read(r.Context(), q, chi.URLParam(r, "id"))
	}))
	r.Put(base+"/layout", command(a, s.Save))
	r.Post(base+"/exports", command(a, s.Export))
	r.Get(base+"/exports/{exportId}/file", func(w http.ResponseWriter, r *http.Request) {
		q := admin.Request{ID: rand.Text()}
		w.Header().Set("X-Request-ID", q.ID)
		if c, e := r.Cookie("pressdesk"); e == nil {
			q.Token = c.Value
		}
		key, e := s.Download(r.Context(), q, chi.URLParam(r, "id"), chi.URLParam(r, "exportId"))
		if e != nil {
			a.respondError(w, r, q, e)
			return
		}
		f, e := (media.Store{Root: a.StorageRoot}).Open(key)
		if e != nil {
			failureID(w, 404, "NOT_FOUND", q.ID)
			return
		}
		defer f.Close()
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", "attachment; filename=issue.pdf")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_, _ = io.Copy(w, f)
	})
}
