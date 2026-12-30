package layouts

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"pressdesk/internal/admin"
	"pressdesk/internal/media"
)

type Renderer interface {
	Render(context.Context, []byte, Document) ([]byte, string, error)
}
type Service struct {
	admin.Service
	Store    media.Store
	Renderer Renderer
}

func (s Service) Read(ctx context.Context, q admin.Request, id string) (State, error) {
	var empty State
	m, err := s.Me(ctx, q)
	if err != nil {
		return empty, err
	}
	if !m.Can("issues.manage") && !m.Can("publications.read") && !m.Can("publications.manage") {
		return empty, admin.Denied
	}
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return empty, err
	}
	defer tx.Rollback()
	state, _, _, err := load(ctx, tx, id)
	if err != nil {
		return empty, err
	}
	return state, tx.Commit()
}

func (s Service) Save(ctx context.Context, q admin.Request, id string, in SaveInput) (State, error) {
	var out State
	err := s.Write(ctx, q, "issues.manage", func(tx *sql.Tx, actor string) error {
		if !admin.ValidID(id) {
			return admin.Invalid
		}
		state, _, status, err := load(ctx, tx, id)
		if err != nil {
			return err
		}
		if !state.Editable || state.Version != in.Version {
			return admin.Conflict
		}
		d := in.Document
		base := state.Document
		d.Number = base.Number
		d.Date = base.Date
		if d.DesignVersion < 0 || d.DesignVersion > state.LatestDesign {
			return admin.Invalid
		}
		if d.Width != base.Width || d.Height != base.Height || d.Margin != base.Margin || d.Bleed != base.Bleed || len(d.Pages) != len(base.Pages) {
			return admin.Invalid
		}
		if d.DesignVersion > 0 {
			if d.DesignVersion == base.DesignVersion {
				d.Design = base.Design
			} else {
				design, e := readDesign(ctx, tx, state.PublicationID, d.DesignVersion)
				if e != nil {
					return e
				}
				d.Design = &design
			}
		}
		if err = validate(d); err != nil {
			return err
		}
		manifest, err := resolve(ctx, tx, d, state.Ads)
		if err != nil {
			return err
		}
		if err = reviseFrames(ctx, tx, id, actor, base, d); err != nil {
			return err
		}
		doc, err := json.Marshal(d)
		if err != nil {
			return err
		}
		raw, err := json.Marshal(manifest)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO pressdesk.layouts(issue_id,version,document,resolved,actor) VALUES($1,$2,$3,$4,$5)", id, in.Version+1, doc, raw, actor); err != nil {
			return err
		}
		if in.DraftRevision != nil {
			var rev int
			if err = tx.QueryRowContext(ctx, "SELECT coalesce((SELECT revision FROM pressdesk.layout_drafts WHERE issue_id=$1 AND actor=$2),0)", id, actor).Scan(&rev); err != nil {
				return err
			}
			if rev != *in.DraftRevision {
				return admin.Conflict
			}
			if _, err = tx.ExecContext(ctx, "DELETE FROM pressdesk.layout_drafts WHERE issue_id=$1 AND actor=$2", id, actor); err != nil {
				return err
			}
		}
		if status == "approved_for_print" || status == "exported" {
			if _, err = tx.ExecContext(ctx, "UPDATE pressdesk.issues SET status='proofing',version=version+1 WHERE id=$1", id); err != nil {
				return err
			}
			if _, err = tx.ExecContext(ctx, "INSERT INTO pressdesk.issue_history(issue_id,actor,status,reason) VALUES($1,$2,'proofing','Layout revised')", id, actor); err != nil {
				return err
			}
		}
		out, _, _, err = load(ctx, tx, id)
		if err != nil {
			return err
		}
		return admin.Audit(ctx, tx, q, actor, "layouts.save", id, nil, map[string]any{"version": in.Version + 1, "status": status})
	})
	return out, err
}

// CheckReady verifies the latest saved version against current issue bookings.
func CheckReady(ctx context.Context, tx *sql.Tx, id string) error {
	state, _, _, err := load(ctx, tx, id)
	if err != nil {
		return err
	}
	if len(state.Problems) > 0 {
		return NotReady
	}
	return nil
}

func (s Service) Export(ctx context.Context, q admin.Request, id string, in ExportInput) (Export, error) {
	var result Export
	m, err := s.Me(ctx, q)
	if err != nil {
		return result, err
	}
	if !m.Can("issues.manage") {
		return result, admin.Denied
	}
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return result, err
	}
	state, manifest, status, err := load(ctx, tx, id)
	tx.Rollback()
	if err != nil {
		return result, err
	}
	if (status != "approved_for_print" && status != "exported") || in.Version != state.Version {
		return result, admin.Conflict
	}
	if len(state.Problems) > 0 {
		return result, NotReady
	}
	if s.Renderer == nil {
		return result, RendererUnavailable
	}
	html, err := RenderHTML(state.Document, manifest, s.Store)
	if err != nil {
		return result, err
	}
	pdf, renderer, err := s.Renderer.Render(ctx, html, state.Document)
	if err != nil {
		return result, err
	}
	sum := sha256.Sum256(pdf)
	if len(pdf) < 5 || string(pdf[:5]) != "%PDF-" || renderer == "" {
		return result, RendererUnavailable
	}
	if countPDFPages(pdf) != len(state.Document.Pages) {
		return result, RendererUnavailable
	}
	file, err := s.Store.PutPDF(bytes.NewReader(pdf))
	if err != nil {
		return result, err
	}
	err = s.Write(ctx, q, "issues.manage", func(tx *sql.Tx, actor string) error {
		current, _, status, err := load(ctx, tx, id)
		if err != nil {
			return err
		}
		if status != state.Status || current.Version != in.Version {
			return admin.Conflict
		}
		if len(current.Problems) > 0 {
			return NotReady
		}
		var created time.Time
		err = tx.QueryRowContext(ctx, `INSERT INTO pressdesk.issue_exports(issue_id,layout_version,storage_key,sha256,size,pages,renderer,actor)
		 VALUES($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id,created`, id, in.Version, file.Key, hex.EncodeToString(sum[:]), file.Size, len(state.Document.Pages), renderer, actor).Scan(&result.ID, &created)
		if err != nil {
			return err
		}
		result.LayoutVersion = in.Version
		result.SHA256 = hex.EncodeToString(sum[:])
		result.Size = file.Size
		result.Pages = len(state.Document.Pages)
		result.Renderer = renderer
		result.Created = created.UTC().Format(time.RFC3339Nano)
		result.DownloadURL = fmt.Sprintf("/api/v1/issues/%s/exports/%s/file", id, result.ID)
		if status == "approved_for_print" {
			if _, err = tx.ExecContext(ctx, "UPDATE pressdesk.issues SET status='exported',version=version+1 WHERE id=$1", id); err != nil {
				return err
			}
			if _, err = tx.ExecContext(ctx, "INSERT INTO pressdesk.issue_history(issue_id,actor,status,reason) VALUES($1,$2,'exported','')", id, actor); err != nil {
				return err
			}
		}
		return admin.Audit(ctx, tx, q, actor, "issues.export", id, nil, result)
	})
	if err != nil {
		_ = s.Store.Remove(file.Key)
	}
	return result, err
}

func (s Service) Download(ctx context.Context, q admin.Request, id, exportID string) (string, error) {
	if !admin.ValidID(id) || !admin.ValidID(exportID) {
		return "", admin.Invalid
	}
	m, err := s.Me(ctx, q)
	if err != nil {
		return "", err
	}
	if !m.Can("issues.manage") && !m.Can("publications.read") && !m.Can("publications.manage") {
		return "", admin.Denied
	}
	var key string
	err = s.DB.QueryRowContext(ctx, "SELECT storage_key FROM pressdesk.issue_exports WHERE issue_id=$1 AND id=$2", id, exportID).Scan(&key)
	if err == sql.ErrNoRows {
		return "", admin.Missing
	}
	return key, err
}

func (s Service) Asset(ctx context.Context, q admin.Request, id, attachmentID string) (string, string, error) {
	if !admin.ValidID(id) || !admin.ValidID(attachmentID) {
		return "", "", admin.Invalid
	}
	m, err := s.Me(ctx, q)
	if err != nil {
		return "", "", err
	}
	if !m.Can("issues.manage") && !m.Can("publications.read") && !m.Can("publications.manage") {
		return "", "", admin.Denied
	}
	var key, mime string
	err = s.DB.QueryRowContext(ctx, `SELECT f.storage_key,f.content_type FROM pressdesk.ad_attachments f
	 JOIN pressdesk.ad_issues ai ON ai.ad_id=f.ad_id WHERE ai.issue_id=$1 AND f.id=$2
	 AND ai.status IN ('prepared','placed','proofed','published') AND f.content_type IN ('image/jpeg','image/png','image/webp')`, id, attachmentID).Scan(&key, &mime)
	if err == sql.ErrNoRows {
		return "", "", admin.Missing
	}
	return key, mime, err
}

type frame struct {
	Page int
	Element
}

func frames(d Document) map[string]frame {
	out := map[string]frame{}
	for _, p := range d.Pages {
		for _, e := range p.Elements {
			if e.Kind == "ad" {
				e.ID = ""
				out[e.AppearanceID] = frame{p.Number, e}
			}
		}
	}
	return out
}
func reviseFrames(ctx context.Context, tx *sql.Tx, issue, actor string, before, after Document) error {
	current := frames(after)
	for id, old := range frames(before) {
		next, exists := current[id]
		if exists && next == old {
			continue
		}
		target := "placed"
		if !exists {
			target = "prepared"
		}
		_, err := tx.ExecContext(ctx, `WITH previous AS (
 SELECT id,status FROM pressdesk.ad_issues WHERE id=$1 AND issue_id=$2 AND status IN ('placed','proofed') AND status<>$3 FOR UPDATE
 ), changed AS (
 UPDATE pressdesk.ad_issues ai SET status=$3,version=version+1 FROM previous p WHERE ai.id=p.id RETURNING ai.id,p.status
 ) INSERT INTO pressdesk.ad_issue_history(appearance_id,actor,previous,next,reason)
 SELECT id,$4,status,$3,'Layout revised' FROM changed`, id, issue, target, actor)
		if err != nil {
			return err
		}
	}
	return nil
}

type ProofInput struct {
	Version int `json:"version"`
	Page    int `json:"page"`
}

// Proof renders one saved page without advancing workflow or storing a production export.
func (s Service) Proof(ctx context.Context, q admin.Request, id string, in ProofInput) ([]byte, error) {
	m, err := s.Me(ctx, q)
	if err != nil {
		return nil, err
	}
	if !m.Can("issues.manage") {
		return nil, admin.Denied
	}
	if !admin.ValidID(id) || in.Version < 1 || in.Page < 1 {
		return nil, admin.Invalid
	}
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, err
	}
	state, manifest, _, err := load(ctx, tx, id)
	tx.Rollback()
	if err != nil {
		return nil, err
	}
	if in.Version != state.Version {
		return nil, admin.Conflict
	}
	d := state.Document
	if in.Page > len(d.Pages) {
		return nil, admin.Invalid
	}
	p := d.Pages[in.Page-1]
	if len(p.Elements) == 0 && !hasArtwork(d, p) {
		return nil, NotReady
	}
	d.TotalPages = len(d.Pages)
	d.ProofPage = p.Number
	p.Number = 1
	d.Pages = []Page{p}
	html, err := RenderHTML(d, manifest, s.Store)
	if err != nil {
		return nil, err
	}
	if s.Renderer == nil {
		return nil, RendererUnavailable
	}
	pdf, _, err := s.Renderer.Render(ctx, html, d)
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) || countPDFPages(pdf) != 1 {
		return nil, RendererUnavailable
	}
	return pdf, nil
}
