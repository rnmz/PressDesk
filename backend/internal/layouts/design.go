package layouts

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"pressdesk/internal/admin"
	"regexp"
	"strings"
	"time"
)

type Master struct {
	Header     string `json:"header"`
	Footer     string `json:"footer"`
	Background string `json:"background"`
	Logo       bool   `json:"logo"`
}
type BlockStyle struct {
	Name   string `json:"name"`
	Text   string `json:"text"`
	Size   int    `json:"size"`
	Bold   bool   `json:"bold"`
	Accent bool   `json:"accent"`
}
type Design struct {
	Version  int          `json:"version"`
	Font     string       `json:"font"`
	FontName string       `json:"fontName"`
	Logo     string       `json:"logo"`
	Ink      string       `json:"ink"`
	Accent   string       `json:"accent"`
	Columns  int          `json:"columns"`
	Gap      int          `json:"gap"`
	Masters  []Master     `json:"masters"`
	Blocks   []BlockStyle `json:"blocks"`
}

var colorPattern = regexp.MustCompile("^#[0-9a-fA-F]{6}$")

func validPicture(s string) bool {
	if strings.ContainsAny(s, "\r\n") {
		return false
	}
	if s == "" {
		return true
	}
	prefix, data, ok := strings.Cut(s, ",")
	if !ok || (prefix != "data:image/png;base64" && prefix != "data:image/jpeg;base64") {
		return false
	}
	b, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return false
	}
	c, format, err := image.DecodeConfig(bytes.NewReader(b))
	return err == nil && prefix == "data:image/"+format+";base64" && c.Width > 0 && c.Height > 0 && int64(c.Width)*int64(c.Height) <= 32000000
}
func (d Design) valid() bool {
	if d.Version < 0 || len(d.Masters) != 3 || len(d.Blocks) > 20 || d.Columns < 1 || d.Columns > 12 || d.Gap < 0 || d.Gap > 30 || !colorPattern.MatchString(d.Ink) || !colorPattern.MatchString(d.Accent) || !validPicture(d.Logo) || len(d.FontName) > 300 {
		return false
	}
	for _, p := range d.Masters {
		if len(p.Header) > 500 || len(p.Footer) > 500 || !validPicture(p.Background) {
			return false
		}
	}
	for _, b := range d.Blocks {
		if strings.TrimSpace(b.Name) == "" || len(b.Name) > 150 || len(b.Text) > 8000 || b.Size < 6 || b.Size > 96 {
			return false
		}
	}
	return d.Font == "" || validFont(d.Font)
}

type designDB interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func readDesign(ctx context.Context, db designDB, id string, version int) (Design, error) {
	var d Design
	if !admin.ValidID(id) || version < 0 {
		return d, admin.Invalid
	}
	var raw []byte
	err := db.QueryRowContext(ctx, `SELECT settings FROM pressdesk.designs WHERE publication_id=$1 AND ($2::int=0 OR version=$2) ORDER BY version DESC LIMIT 1`, id, version).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		if version == 0 {
			return d, nil
		}
		return d, admin.Missing
	}
	if err != nil {
		return d, err
	}
	err = json.Unmarshal(raw, &d)
	return d, err
}
func (s Service) Design(ctx context.Context, q admin.Request, id string, version int) (Design, error) {
	m, e := s.Me(ctx, q)
	if e != nil {
		return Design{}, e
	}
	if !m.Can("publications.manage") && !m.Can("publications.read") && !m.Can("issues.manage") {
		return Design{}, admin.Denied
	}
	return readDesign(ctx, s.DB, id, version)
}
func (s Service) SaveDesign(ctx context.Context, q admin.Request, id string, d Design) (Design, error) {
	err := s.Write(ctx, q, "publications.manage", func(tx *sql.Tx, actor string) error {
		if !admin.ValidID(id) || !d.valid() {
			return admin.Invalid
		}
		var w, m int
		if e := tx.QueryRowContext(ctx, "SELECT width,margin FROM pressdesk.publications WHERE id=$1 AND active FOR UPDATE", id).Scan(&w, &m); e != nil {
			if errors.Is(e, sql.ErrNoRows) {
				return admin.Missing
			}
			return e
		}
		if w-2*m <= (d.Columns-1)*d.Gap {
			return admin.Invalid
		}
		var latest int
		if e := tx.QueryRowContext(ctx, "SELECT coalesce(max(version),0) FROM pressdesk.designs WHERE publication_id=$1", id).Scan(&latest); e != nil {
			return e
		}
		if d.Version != latest {
			return admin.Conflict
		}
		d.Version++
		raw, e := json.Marshal(d)
		if e != nil {
			return e
		}
		if _, e = tx.ExecContext(ctx, "INSERT INTO pressdesk.designs(publication_id,version,settings,actor) VALUES($1,$2,$3,$4)", id, d.Version, raw, actor); e != nil {
			return e
		}
		return admin.Audit(ctx, tx, q, actor, "designs.save", id, nil, map[string]any{"version": d.Version})
	})
	return d, err
}

func masterIndex(p Page, total int) int {
	switch p.Master {
	case "first":
		return 0
	case "inner":
		return 1
	case "last":
		return 2
	case "none":
		return -1
	}
	if p.Number == 1 {
		return 0
	}
	if p.Number == total {
		return 2
	}
	return 1
}
func expand(text string, d Document, page, total int) string {
	date := d.Date
	if t, e := time.Parse(time.DateOnly, date); e == nil {
		date = t.Format("02.01.2006")
	}
	return strings.NewReplacer("{issue}", d.Number, "{date}", date, "{page}", fmt.Sprint(page), "{pages}", fmt.Sprint(total)).Replace(text)
}
