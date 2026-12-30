package httpapi

import (
	"crypto/rand"
	"io"
	"net/http"
	"pressdesk/internal/admin"
	"pressdesk/internal/layouts"
	"pressdesk/internal/media"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func (a API) layouts(r chi.Router) {
	s := layouts.Service{Service: a.Service, Store: media.Store{Root: a.StorageRoot}, Renderer: a.Renderer}
	const base = "/api/v1/issues/{id}"
	const design = "/api/v1/publications/{id}/design"
	r.Put(design, command(a, s.SaveDesign))
	r.Get(design, a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		version := 0
		if value := r.URL.Query().Get("version"); value != "" {
			v, e := strconv.Atoi(value)
			if e != nil || v < 0 {
				return nil, admin.Invalid
			}
			version = v
		}
		return s.Design(r.Context(), q, chi.URLParam(r, "id"), version)
	}))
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
	r.Put(base+"/layout/draft", command(a, s.Autosave))
	for _, path := range []string{"/layout/draft", "/layout/history", "/layout/history/{version}"} {
		r.Get(base+path, a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
			version := chi.URLParam(r, "version")
			if path == "/layout/draft" {
				version = "draft"
			}
			return s.History(r.Context(), q, chi.URLParam(r, "id"), version)
		}))
	}
	r.Put(base+"/layout", command(a, s.Save))
	r.Post(base+"/layout/proof", a.handle(func(w http.ResponseWriter, r *http.Request, q admin.Request) (any, error) {
		in, err := body[layouts.ProofInput](r)
		if err != nil {
			return nil, err
		}
		pdf, err := s.Proof(r.Context(), q, chi.URLParam(r, "id"), in)
		return proofPDF(pdf), err
	}))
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

type proofPDF []byte
