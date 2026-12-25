package commerce

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"golang.org/x/text/currency"
	"pressdesk/internal/admin"
	db "pressdesk/internal/database/commercequery"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Price struct {
	Amount    string `json:"amount"`
	Currency  string `json:"currency"`
	Effective string `json:"effective"`
	Reason    string `json:"reason"`
}
type TariffInput struct {
	Price
	Version int `json:"version"`
}

var (
	InvalidPrice = errors.New("PRICE_INVALID")
	InvalidSize  = errors.New("BLOCK_SIZE_INVALID")
	Backdated    = errors.New("BACKDATED_PRICE")
	decimal      = regexp.MustCompile(`^[0-9]{1,19}(\.[0-9]{1,6})?$`)
)

func minor(amount, code string) (int64, int16, error) {
	unit, e := currency.ParseISO(code)
	if e != nil || code == "XXX" || !decimal.MatchString(amount) {
		return 0, 0, InvalidPrice
	}
	scale, _ := currency.Standard.Rounding(unit)
	a, b, _ := strings.Cut(amount, ".")
	if len(b) > scale || scale > 6 {
		return 0, 0, InvalidPrice
	}
	n, e := strconv.ParseInt(a+b+strings.Repeat("0", scale-len(b)), 10, 64)
	if e != nil || n <= 0 {
		return 0, 0, InvalidPrice
	}
	return n, int16(scale), nil
}
func localToday(zone string) (string, error) {
	loc, e := time.LoadLocation(zone)
	if e != nil {
		return "", e
	}
	return time.Now().In(loc).Format(time.DateOnly), nil
}
func addPrice(ctx context.Context, tx *sql.Tx, q admin.Request, actor, id string, b BlockInput, p db.PublicationRow, price Price) (json.RawMessage, error) {
	if price.Currency != p.Currency {
		return nil, admin.Conflict
	}
	n, scale, e := minor(price.Amount, p.Currency)
	if e != nil {
		return nil, e
	}
	price.Reason = strings.TrimSpace(price.Reason)
	when, ok := day(price.Effective)
	if !ok || price.Reason == "" || !size(price.Reason, 500) || price.Effective < b.Start || b.End != "" && price.Effective > b.End {
		return nil, admin.Invalid
	}
	today, e := localToday(p.Timezone)
	if e != nil {
		return nil, e
	}
	if price.Effective < today {
		return nil, Backdated
	}
	repo := db.New(tx)
	tid, e := repo.NewTariff(ctx, db.NewTariffParams{BlockID: id, Actor: actor, Effective: when, Minor: n, Scale: scale, Currency: p.Currency, Reason: price.Reason})
	if e != nil {
		return nil, e
	}
	raw, e := repo.Tariff(ctx, tid)
	if e != nil {
		return nil, e
	}
	return raw, admin.Audit(ctx, tx, q, actor, "tariffs.create", id, nil, raw)
}
func (s Service) Price(ctx context.Context, q admin.Request, pub, id string, in TariffInput) (json.RawMessage, error) {
	var result json.RawMessage
	err := s.Write(ctx, q, "tariffs.manage", func(tx *sql.Tx, actor string) error {
		repo := db.New(tx)
		p, e := publication(ctx, repo, pub)
		if e != nil {
			return e
		}
		raw, e := block(ctx, repo, pub, id)
		if e != nil {
			return e
		}
		var b BlockInput
		if e = json.Unmarshal(raw, &b); e != nil {
			return e
		}
		if !p.Active || !*b.Active || in.Version != b.Version {
			return admin.Conflict
		}
		if !b.fits(p) {
			return InvalidSize
		}
		result, e = addPrice(ctx, tx, q, actor, id, b, p, in.Price)
		if e != nil {
			return e
		}
		_, e = tx.ExecContext(ctx, "UPDATE pressdesk.blocks SET version=version+1 WHERE id=$1", id)
		return e
	})
	return result, err
}
func (s Service) History(ctx context.Context, q admin.Request, pub, id string, f Filter) (admin.Page, error) {
	if e := s.catalogRead(ctx, q); e != nil {
		return admin.Page{}, e
	}
	if !f.valid() || f.Currency != "" && len(f.Currency) != 3 {
		return admin.Page{}, admin.Invalid
	}
	if _, e := block(ctx, db.New(s.DB), pub, id); e != nil {
		return admin.Page{}, e
	}
	return page(s.DB.QueryContext(ctx, `WITH revisions AS (
 SELECT t.*,max(revision) OVER (PARTITION BY currency,effective)>revision AS superseded,
 min(effective) OVER (PARTITION BY currency ORDER BY effective GROUPS BETWEEN 1 FOLLOWING AND 1 FOLLOWING)-1 AS last_day
 FROM pressdesk.tariff_cards t WHERE t."blockId"=$1 AND ($2='' OR t.currency=$2)
 )
 SELECT t.id,(to_jsonb(t)-'last_day')||jsonb_build_object('through',CASE WHEN NOT superseded THEN last_day END)
 FROM revisions t WHERE ($3='' OR t.revision<(SELECT revision FROM pressdesk.tariffs WHERE id=nullif($3,'')::uuid AND block_id=$1))
 ORDER BY revision DESC LIMIT 31`, id, f.Currency, f.Cursor))
}
