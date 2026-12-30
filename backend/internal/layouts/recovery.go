package layouts

import (
	"context"
	"database/sql"
	"encoding/json"
	"pressdesk/internal/admin"
)

type Recovery struct {
	Base     int       `json:"base"`
	Revision int       `json:"revision"`
	Document *Document `json:"document,omitempty"`
}

func (s Service) History(ctx context.Context, q admin.Request, id, version string) (json.RawMessage, error) {
	m, e := s.Me(ctx, q)
	if e != nil {
		return nil, e
	}
	if !m.Can("issues.manage") {
		return nil, admin.Denied
	}
	if !admin.ValidID(id) {
		return nil, admin.Invalid
	}
	var out json.RawMessage
	switch version {
	case "draft":
		e = s.DB.QueryRowContext(ctx, "SELECT json_build_object('base',base,'revision',revision,'document',document) FROM pressdesk.layout_drafts WHERE issue_id=$1 AND actor=$2", id, m.ID).Scan(&out)
		if e == sql.ErrNoRows {
			return json.RawMessage(`{"base":0,"revision":0}`), nil
		}
	case "":
		e = s.DB.QueryRowContext(ctx, "SELECT coalesce(json_agg(json_build_object('version',l.version,'author',u.name,'created',l.created) ORDER BY l.version DESC),'[]') FROM pressdesk.layouts l JOIN pressdesk.users u ON u.id=l.actor WHERE issue_id=$1", id).Scan(&out)
	default:
		e = s.DB.QueryRowContext(ctx, "SELECT document FROM pressdesk.layouts WHERE issue_id=$1 AND version::text=$2", id, version).Scan(&out)
	}
	if e == sql.ErrNoRows {
		return nil, admin.Invalid
	}
	return out, e
}
func (s Service) Autosave(ctx context.Context, q admin.Request, id string, in Recovery) (Recovery, error) {
	if !admin.ValidID(id) || in.Revision < 0 || in.Base < 0 {
		return Recovery{}, admin.Invalid
	}
	err := s.Write(ctx, q, "issues.manage", func(tx *sql.Tx, actor string) error {
		var status string
		if err := tx.QueryRowContext(ctx, "SELECT status FROM pressdesk.issues WHERE id=$1 FOR UPDATE", id).Scan(&status); err != nil {
			return err
		}
		var base int
		if err := tx.QueryRowContext(ctx, "SELECT coalesce(max(version),0) FROM pressdesk.layouts WHERE issue_id=$1", id).Scan(&base); err != nil {
			return err
		}
		if base != in.Base || status == "published" || status == "archived" || status == "cancelled" {
			return admin.Conflict
		}
		// Drafts may have unfinished text but must remain safe to reopen.
		if d := in.Document; d != nil {
			if d.SchemaVersion != 1 || len(d.Pages) < 1 || len(d.Pages) > 1000 || d.Width < 50 || d.Height < 50 || d.Width > 2000 || d.Height > 2000 {
				return admin.Invalid
			}
			for i, p := range d.Pages {
				if p.Number != i+1 || p.Elements == nil || len(p.Elements) > 200 {
					return admin.Invalid
				}
				for _, el := range p.Elements {
					if !validPicture(el.Picture) {
						return admin.Invalid
					}
				}
			}
		}
		var rev int
		err := tx.QueryRowContext(ctx, "SELECT revision FROM pressdesk.layout_drafts WHERE issue_id=$1 AND actor=$2", id, actor).Scan(&rev)
		if err != nil && err != sql.ErrNoRows {
			return err
		}
		if rev != in.Revision {
			return admin.Conflict
		}
		raw, err := json.Marshal(in.Document)
		if err != nil {
			return err
		}
		in.Revision++
		_, err = tx.ExecContext(ctx, "INSERT INTO pressdesk.layout_drafts(issue_id,actor,base,revision,document) VALUES($1,$2,$3,$4,$5) ON CONFLICT(issue_id,actor) DO UPDATE SET base=excluded.base,revision=excluded.revision,document=excluded.document,updated=now()", id, actor, base, in.Revision, raw)
		return err
	})
	in.Document = nil
	return in, err
}
