package commerce

import (
	"context"
	"database/sql"
	"encoding/json"
	"pressdesk/internal/admin"
	db "pressdesk/internal/database/commercequery"
	"regexp"
	"strings"
)

type BlockInput struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	Start       string `json:"start"`
	End         string `json:"end"`
	Active      *bool  `json:"active"`
	Version     int    `json:"version"`
	Initial     *Price `json:"initial"`
}
type Saved struct {
	ID string `json:"id"`
}

var codeFormat = regexp.MustCompile(`^[\pL\pN][\pL\pN_./-]*$`)

func (b *BlockInput) clean() bool {
	b.Name = strings.TrimSpace(b.Name)
	b.Code = strings.ToUpper(strings.TrimSpace(b.Code))
	b.Description = strings.TrimSpace(b.Description)
	_, ok := day(b.Start)
	_, end := day(b.End)
	return b.Active != nil && b.Name != "" && size(b.Name, 120) && codeFormat.MatchString(b.Code) && size(b.Code, 32) && size(b.Description, 1500) && ok && (b.End == "" || end && b.End >= b.Start)
}
func (b BlockInput) fits(p db.PublicationRow) bool {
	return b.Width > 0 && b.Height > 0 && b.Width <= int(p.Width-2*p.Margin) && b.Height <= int(p.Height-2*p.Margin)
}
func publication(ctx context.Context, repo *db.Queries, id string) (db.PublicationRow, error) {
	if !admin.ValidID(id) {
		return db.PublicationRow{}, admin.Invalid
	}
	p, e := repo.Publication(ctx, id)
	return p, mapped(e)
}
func block(ctx context.Context, repo *db.Queries, pub, id string) (json.RawMessage, error) {
	if !admin.ValidID(pub) || !admin.ValidID(id) {
		return nil, admin.Invalid
	}
	raw, e := repo.Block(ctx, db.BlockParams{ID: id, PublicationId: pub})
	return raw, mapped(e)
}
func (s Service) SaveBlock(ctx context.Context, q admin.Request, pub, id string, in BlockInput) (Saved, error) {
	permissions := []string{"blocks.manage"}
	if in.Initial != nil {
		permissions = append(permissions, "tariffs.manage")
	}
	err := s.WriteAll(ctx, q, permissions, func(tx *sql.Tx, actor string) error {
		if !in.clean() || id == "" && in.Version != 0 || in.Initial != nil && (id != "" || !*in.Active) {
			return admin.Invalid
		}
		repo := db.New(tx)
		p, e := publication(ctx, repo, pub)
		if e != nil {
			return e
		}
		if !p.Active {
			return admin.Conflict
		}
		if !in.fits(p) && (id == "" || *in.Active) {
			return InvalidSize
		}
		var before json.RawMessage
		action := "blocks.create"
		if id != "" {
			action = "blocks.update"
			before, e = block(ctx, repo, pub, id)
			if e != nil {
				return e
			}
			var old BlockInput
			if e = json.Unmarshal(before, &old); e != nil {
				return e
			}
			if in.Version != old.Version {
				return admin.Conflict
			}
			if !in.fits(p) && (in.Width != old.Width || in.Height != old.Height) {
				return InvalidSize
			}
		}
		id, e = persistBlock(ctx, tx, pub, id, in)
		if e != nil {
			return e
		}
		after, e := block(ctx, repo, pub, id)
		if e != nil {
			return e
		}
		if e = admin.Audit(ctx, tx, q, actor, action, id, before, after); e != nil {
			return e
		}
		if in.Initial != nil {
			_, e = addPrice(ctx, tx, q, actor, id, in, p, *in.Initial)
		}
		return e
	})
	return Saved{id}, err
}
func persistBlock(ctx context.Context, tx *sql.Tx, pub, id string, b BlockInput) (string, error) {
	args := []any{pub, b.Code, b.Name, b.Description, b.Width, b.Height, b.Start, b.End, *b.Active, normalized(b.Code + " " + b.Name + " " + b.Description)}
	query := `INSERT INTO pressdesk.blocks(publication_id,code,name,description,width,height,starts,ends,active,search_text)
 VALUES($1,$2,$3,$4,$5,$6,$7,nullif($8,'')::date,$9,$10) RETURNING id`
	if id != "" {
		args = append(args, id, b.Version)
		query = `UPDATE pressdesk.blocks SET (code,name,description,width,height,starts,ends,active,search_text)=
 ($2,$3,$4,$5,$6,$7,nullif($8,'')::date,$9,$10),version=version+1 WHERE publication_id=$1 AND id=$11 AND version=$12 RETURNING id`
	}
	e := tx.QueryRowContext(ctx, query, args...).Scan(&id)
	return id, e
}
func (s Service) catalogRead(ctx context.Context, q admin.Request) error {
	return s.read(ctx, q, "catalog.read", "blocks.manage", "tariffs.manage")
}

// Price selection is scoped to the publication currency and the chosen local day.
// The same projection serves lookup, availability filtering and detail views.
const catalogue = `WITH cards AS (
 SELECT c.id,c.code,to_jsonb(c)||jsonb_build_object('tariff',to_jsonb(t),'nextTariff',to_jsonb(n)) AS data,
 (p.active AND b.active AND b.width<=p.width-2*p.margin AND b.height<=p.height-2*p.margin
 AND b.starts<=$2::date AND (b.ends IS NULL OR b.ends>=$2) AND t.id IS NOT NULL) AS available
 FROM pressdesk.blocks b JOIN pressdesk.block_cards c ON c.id=b.id
 JOIN pressdesk.publications p ON p.id=b.publication_id
 LEFT JOIN LATERAL (SELECT * FROM pressdesk.tariff_cards r WHERE r."blockId"=b.id AND r.currency=p.currency AND r.effective<=$2
 ORDER BY r.effective DESC,r.revision DESC LIMIT 1) t ON true
 LEFT JOIN LATERAL (SELECT * FROM pressdesk.tariff_cards r WHERE r."blockId"=b.id AND r.currency=p.currency AND r.effective>$2
 ORDER BY r.effective,r.revision DESC LIMIT 1) n ON true
 WHERE b.publication_id=$1 AND ($3::boolean IS NULL OR b.active=$3) AND strpos(b.search_text,$4)>0
 AND ($5='' OR b.code>(SELECT code FROM pressdesk.blocks WHERE id=nullif($5,'')::uuid AND publication_id=$1))
 AND ($6='' OR b.id=nullif($6,'')::uuid))
 SELECT id,data||jsonb_build_object('available',available) FROM cards
 WHERE $7::boolean IS NULL OR available=$7 ORDER BY code LIMIT 31`

func (s Service) Blocks(ctx context.Context, q admin.Request, pub, id string, f Filter) (admin.Page, error) {
	if e := s.catalogRead(ctx, q); e != nil {
		return admin.Page{}, e
	}
	if !f.valid() || id != "" && !admin.ValidID(id) {
		return admin.Page{}, admin.Invalid
	}
	p, e := publication(ctx, db.New(s.DB), pub)
	if e != nil {
		return admin.Page{}, e
	}
	if f.Date == "" {
		f.Date, e = localToday(p.Timezone)
		if e != nil {
			return admin.Page{}, e
		}
	}
	if _, ok := day(f.Date); !ok {
		return admin.Page{}, admin.Invalid
	}
	var available any
	if f.Available != "" {
		if f.Available != "true" && f.Available != "false" {
			return admin.Page{}, admin.Invalid
		}
		available = f.Available == "true"
	}
	return page(s.DB.QueryContext(ctx, catalogue, pub, f.Date, f.active(), normalized(f.Search), f.Cursor, id, available))
}
