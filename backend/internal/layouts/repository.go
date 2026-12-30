package layouts

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"pressdesk/internal/admin"
)

func load(ctx context.Context, tx *sql.Tx, id string) (State, map[string]resolved, string, error) {
	s := State{Ads: []Ad{}, Exports: []Export{}, Problems: []string{}}
	r := map[string]resolved{}
	if !admin.ValidID(id) {
		return s, r, "", admin.Invalid
	}
	var status string
	var pages, w, h, m, b int
	var number, date string
	err := tx.QueryRowContext(ctx, `SELECT p.id,i.prefix||i.number,to_char(i.issue_date,'YYYY-MM-DD'),(SELECT coalesce(max(version),0) FROM pressdesk.designs WHERE publication_id=p.id),i.status,i.pages,p.width,p.height,p.margin,p.bleed,
	 p.name||' · '||i.prefix||i.number||' · '||i.issue_date
	 FROM pressdesk.issues i JOIN pressdesk.publications p ON p.id=i.publication_id WHERE i.id=$1`, id).
		Scan(&s.PublicationID, &number, &date, &s.LatestDesign, &status, &pages, &w, &h, &m, &b, &s.IssueLabel)
	if errors.Is(err, sql.ErrNoRows) {
		return s, r, "", admin.Missing
	}
	if err != nil {
		return s, r, "", err
	}
	s.Status = status
	s.Editable = status == "planned" || status == "accepting_ads" || status == "layout_in_progress" || status == "proofing" || status == "approved_for_print" || status == "exported"
	s.Document = Document{SchemaVersion: 1, Width: w, Height: h, Margin: m, Bleed: b, Pages: make([]Page, pages)}
	for i := range s.Document.Pages {
		s.Document.Pages[i] = Page{Number: i + 1, Elements: []Element{}}
	}
	var doc, manifest []byte
	err = tx.QueryRowContext(ctx, "SELECT version,document,resolved FROM pressdesk.layouts WHERE issue_id=$1 ORDER BY version DESC LIMIT 1", id).Scan(&s.Version, &doc, &manifest)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return s, r, status, err
	}
	if err == nil {
		if err = json.Unmarshal(doc, &s.Document); err != nil {
			return s, r, status, err
		}
		if err = json.Unmarshal(manifest, &r); err != nil {
			return s, r, status, err
		}
	}
	if s.Version == 0 {
		s.Document.DesignVersion = s.LatestDesign
	}
	if s.Document.Number == "" {
		s.Document.Number = number
		s.Document.Date = date
	}
	if s.Document.DesignVersion > 0 {
		style, e := readDesign(ctx, tx, s.PublicationID, s.Document.DesignVersion)
		if e != nil {
			return s, r, status, e
		}
		s.Design = &style
		s.Document.Design = s.Design
	}
	rows, err := tx.QueryContext(ctx, `SELECT ai.status='planned',ai.id,a.headline,a.body,a.contacts,ai.width,ai.height,
	 coalesce((SELECT jsonb_agg(jsonb_build_object('id',f.id,'fileName',f.file_name,'contentType',f.content_type,
	 'size',f.size,'sha256',f.sha256,'created',f.created,'downloadUrl','/api/v1/issues/'||ai.issue_id||'/layout/assets/'||f.id) ORDER BY f.created)
	 FROM pressdesk.ad_attachments f WHERE f.ad_id=a.id AND ai.status!='planned'),'[]')
	 FROM pressdesk.ad_issues ai JOIN pressdesk.ads a ON a.id=ai.ad_id
	 JOIN pressdesk.orders o ON o.id=a.order_id WHERE ai.issue_id=$1 AND (ai.status IN ('prepared','placed','proofed','published') OR (ai.status='planned' AND o.status IN ('confirmed','in_progress'))) ORDER BY ai.status='planned',ai.id`, id)
	if err != nil {
		return s, r, status, err
	}
	for rows.Next() {
		var a Ad
		var raw []byte
		if err = rows.Scan(&a.Pending, &a.ID, &a.Headline, &a.Body, &a.Contacts, &a.Width, &a.Height, &raw); err != nil {
			rows.Close()
			return s, r, status, err
		}
		if err = json.Unmarshal(raw, &a.Attachments); err != nil {
			rows.Close()
			return s, r, status, err
		}
		s.Ads = append(s.Ads, a)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return s, r, status, err
	}
	rows, err = tx.QueryContext(ctx, `SELECT id,layout_version,sha256,size,pages,renderer,created FROM pressdesk.issue_exports WHERE issue_id=$1 ORDER BY created DESC,id DESC`, id)
	if err != nil {
		return s, r, status, err
	}
	for rows.Next() {
		var e Export
		var created time.Time
		if err = rows.Scan(&e.ID, &e.LayoutVersion, &e.SHA256, &e.Size, &e.Pages, &e.Renderer, &created); err != nil {
			rows.Close()
			return s, r, status, err
		}
		e.Created = created.UTC().Format(time.RFC3339Nano)
		e.DownloadURL = fmt.Sprintf("/api/v1/issues/%s/exports/%s/file", id, e.ID)
		s.Exports = append(s.Exports, e)
	}
	err = rows.Err()
	rows.Close()
	s.Problems = problems(s.Document, s.Ads)
	if s.Version == 0 {
		s.Problems = append(s.Problems, "NO_LAYOUT")
	}
	for _, p := range s.Document.Pages {
		for _, e := range p.Elements {
			if e.Kind == "ad" {
				found := false
				for _, a := range s.Ads {
					if a.ID == e.AppearanceID {
						found = true
						break
					}
				}
				if !found {
					s.Problems = append(s.Problems, "AD_UNAVAILABLE")
				}
			}
		}
	}
	return s, r, status, err
}

func resolve(ctx context.Context, tx *sql.Tx, d Document, ads []Ad) (map[string]resolved, error) {
	out := map[string]resolved{}
	for _, p := range d.Pages {
		for index, e := range p.Elements {
			if e.Kind != "ad" {
				continue
			}
			for j, b := range p.Elements {
				if j != index && !b.Backdrop && intersects(e, b) {
					return nil, NotReady
				}
			}
			var ad *Ad
			for i := range ads {
				if ads[i].ID == e.AppearanceID {
					ad = &ads[i]
					break
				}
			}
			if ad == nil || e.Width != ad.Width || e.Height != ad.Height || ad.Pending && e.AttachmentID != "" {
				return nil, admin.Invalid
			}
			lines := []string{ad.Headline}
			for _, line := range []string{ad.Body, ad.Contacts} {
				if line != "" {
					lines = append(lines, line)
				}
			}
			v := resolved{Text: strings.Join(lines, "\n")}
			if e.AttachmentID != "" {
				err := tx.QueryRowContext(ctx, `SELECT f.storage_key,f.content_type,f.sha256 FROM pressdesk.ad_attachments f
				 JOIN pressdesk.ad_issues ai ON ai.ad_id=f.ad_id WHERE f.id=$1 AND ai.id=$2
				 AND f.content_type IN ('image/jpeg','image/png','image/webp')`, e.AttachmentID, e.AppearanceID).Scan(&v.Key, &v.MIME, &v.SHA)
				if errors.Is(err, sql.ErrNoRows) {
					return nil, admin.Invalid
				}
				if err != nil {
					return nil, err
				}
			}
			out[e.ID] = v
		}
	}
	return out, nil
}
