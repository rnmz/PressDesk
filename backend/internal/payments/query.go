package payments

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"

	"pressdesk/internal/admin"
)

func checkTarget(ctx context.Context, tx *sql.Tx, p Payment, target, id string, n int64) error {
	var capText, usedText string
	var err error
	switch target {
	case "order":
		if id != p.OrderID {
			return admin.Invalid
		}
		var total int64
		total, _, err = orderTotal(ctx, tx, p.OrderID, p.Currency)
		if errors.Is(err, admin.Missing) {
			return TargetExceeded
		}
		if err != nil {
			return err
		}
		capText = strconv.FormatInt(total, 10)
		usedText = p.Allocated
	case "ad":
		err = tx.QueryRowContext(ctx, `SELECT coalesce(sum(i.amount),0)::text FROM pressdesk.ads a
		 LEFT JOIN pressdesk.ad_issues i ON i.ad_id=a.id AND i.currency=$3 AND i.status NOT IN('cancelled','moved')
		 WHERE a.id=$1 AND a.order_id=$2 GROUP BY a.id`, id, p.OrderID, p.Currency).Scan(&capText)
		if err == nil {
			err = tx.QueryRowContext(ctx, activeAlloc+` SELECT coalesce(sum(x.remaining),0)::text FROM active x LEFT JOIN pressdesk.ad_issues i ON x.target='appearance' AND i.id=x.target_id WHERE (x.target='ad' AND x.target_id=$3) OR (x.target='appearance' AND i.ad_id=$3)`, p.OrderID, p.Currency, id).Scan(&usedText)
		}
	case "appearance":
		var ad, currency, status string
		err = tx.QueryRowContext(ctx, `SELECT i.amount::text,a.id,i.currency,i.status FROM pressdesk.ad_issues i JOIN pressdesk.ads a ON a.id=i.ad_id WHERE i.id=$1 AND a.order_id=$2`, id, p.OrderID).Scan(&capText, &ad, &currency, &status)
		if err == nil && (currency != p.Currency || status == "cancelled" || status == "moved") {
			return TargetExceeded
		}
		if err == nil {
			err = tx.QueryRowContext(ctx, activeAlloc+` SELECT coalesce(sum(x.remaining),0)::text FROM active x WHERE x.target='appearance' AND x.target_id=$3`, p.OrderID, p.Currency, id).Scan(&usedText)
			if err == nil {
				var adCap, adUsed string
				err = tx.QueryRowContext(ctx, `SELECT coalesce(sum(amount),0)::text FROM pressdesk.ad_issues WHERE ad_id=$1 AND currency=$2 AND status NOT IN('cancelled','moved')`, ad, p.Currency).Scan(&adCap)
				if err == nil {
					err = tx.QueryRowContext(ctx, activeAlloc+` SELECT coalesce(sum(x.remaining),0)::text FROM active x LEFT JOIN pressdesk.ad_issues i ON x.target='appearance' AND i.id=x.target_id WHERE (x.target='ad' AND x.target_id=$3) OR (x.target='appearance' AND i.ad_id=$3)`, p.OrderID, p.Currency, ad).Scan(&adUsed)
				}
				if err == nil && !fits(adCap, adUsed, n) {
					return TargetExceeded
				}
			}
		}
	default:
		return admin.Invalid
	}
	if err != nil {
		return dbError(err)
	}
	if !fits(capText, usedText, n) {
		return TargetExceeded
	}
	return nil
}

const activeAlloc = `WITH active AS (
 SELECT e.target,e.target_id,e.amount-coalesce((SELECT sum(r.amount) FROM pressdesk.payment_events r WHERE r.payment_id=e.payment_id AND r.kind='release' AND r.target_id=e.id),0) AS remaining
 FROM pressdesk.payment_events e JOIN pressdesk.payments p ON p.id=e.payment_id WHERE p.order_id=$1 AND p.currency=$2 AND e.kind='allocate'
)`

func fits(capText, usedText string, n int64) bool {
	cap, err := strconv.ParseInt(capText, 10, 64)
	if err != nil {
		return false
	}
	used, err := strconv.ParseInt(usedText, 10, 64)
	return err == nil && used >= 0 && used <= cap && n <= cap-used
}

type querier interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}
type Candidate struct {
	ID       string `json:"id"`
	Number   string `json:"number"`
	Customer string `json:"customer"`
	Eligible bool   `json:"eligible"`
}

func (s Service) Candidate(ctx context.Context, q admin.Request, id string) (Candidate, error) {
	var c Candidate
	if err := s.read(ctx, q); err != nil {
		return c, err
	}
	if !admin.ValidID(id) {
		return c, admin.Invalid
	}
	err := s.DB.QueryRowContext(ctx, `SELECT o.id,o.number,c.name,o.status NOT IN ('draft','cancelled') FROM pressdesk.orders o JOIN pressdesk.customers c ON c.id=o.customer_id WHERE o.id=$1`, id).Scan(&c.ID, &c.Number, &c.Customer, &c.Eligible)
	return c, dbError(err)
}

type Target struct {
	Kind  string `json:"kind"`
	ID    string `json:"id"`
	Label string `json:"label"`
}

func (s Service) Candidates(ctx context.Context, q admin.Request, search, cursor string) ([]Candidate, string, error) {
	if err := s.read(ctx, q); err != nil {
		return nil, "", err
	}
	if len([]rune(search)) > 100 || cursor != "" && !admin.ValidID(cursor) {
		return nil, "", admin.Invalid
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT o.id,o.number,c.name,true FROM pressdesk.orders o JOIN pressdesk.customers c ON c.id=o.customer_id
 WHERE o.status NOT IN('draft','cancelled') AND (strpos(lower(o.number),lower($1))>0 OR strpos(lower(c.name),lower($1))>0)
 AND ($2='' OR (o.created,o.id)<(SELECT created,id FROM pressdesk.orders WHERE id=nullif($2,'')::uuid))
 ORDER BY o.created DESC,o.id DESC LIMIT 31`, search, cursor)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	result := []Candidate{}
	for rows.Next() {
		var c Candidate
		if err = rows.Scan(&c.ID, &c.Number, &c.Customer, &c.Eligible); err != nil {
			return nil, "", err
		}
		result = append(result, c)
	}
	next := ""
	if len(result) > 30 {
		next = result[29].ID
		result = result[:30]
	}
	return result, next, rows.Err()
}
func (s Service) Targets(ctx context.Context, q admin.Request, order, currency, cursor, search string) ([]Target, string, error) {
	if err := s.read(ctx, q); err != nil {
		return nil, "", err
	}
	if !admin.ValidID(order) || len(currency) != 3 || len([]rune(search)) > 100 {
		return nil, "", admin.Invalid
	}
	var kind, id string
	if cursor != "" {
		var ok bool
		kind, id, ok = strings.Cut(cursor, ":")
		if !ok || (kind != "order" && kind != "ad" && kind != "appearance") || !admin.ValidID(id) {
			return nil, "", admin.Invalid
		}
	}
	rows, err := s.DB.QueryContext(ctx, `WITH targets AS (SELECT 'order' AS kind,o.id,o.number AS label FROM pressdesk.orders o WHERE o.id=$1 AND o.status NOT IN('draft','cancelled')
 UNION ALL SELECT DISTINCT 'ad',a.id,a.headline FROM pressdesk.ads a JOIN pressdesk.ad_issues i ON i.ad_id=a.id WHERE a.order_id=$1 AND i.currency=$2 AND i.status NOT IN('cancelled','moved')
 UNION ALL SELECT 'appearance',i.id,a.headline||' · '||iss.issue_date::text FROM pressdesk.ad_issues i JOIN pressdesk.ads a ON a.id=i.ad_id JOIN pressdesk.issues iss ON iss.id=i.issue_id WHERE a.order_id=$1 AND i.currency=$2 AND i.status NOT IN('cancelled','moved'))
 SELECT kind,id,label FROM targets WHERE ($3='' OR (kind,id)>($3,nullif($4,'')::uuid)) AND strpos(lower(label),lower($5))>0 ORDER BY kind,id LIMIT 31`, order, currency, kind, id, search)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	out := []Target{}
	for rows.Next() {
		var t Target
		if err = rows.Scan(&t.Kind, &t.ID, &t.Label); err != nil {
			return nil, "", err
		}
		out = append(out, t)
	}
	next := ""
	if len(out) > 30 {
		next = out[29].Kind + ":" + out[29].ID
		out = out[:30]
	}
	return out, next, rows.Err()
}
func detail(ctx context.Context, db querier, id string) (Payment, error) {
	var p Payment
	err := db.QueryRowContext(ctx, `SELECT p.id,p.order_id,o.number,o.customer_id,c.name,p.currency,p.scale,p.amount::text,p.method,p.created,
 coalesce(e.refunded,0)::text,coalesce(e.allocated,0)::text,(p.amount-coalesce(e.refunded,0)-coalesce(e.allocated,0))::text
 FROM pressdesk.payments p JOIN pressdesk.orders o ON o.id=p.order_id JOIN pressdesk.customers c ON c.id=o.customer_id
 LEFT JOIN LATERAL (SELECT sum(CASE WHEN kind IN('refund','reverse') THEN amount ELSE 0 END) refunded,
 sum(CASE WHEN kind='allocate' THEN amount WHEN kind='release' THEN -amount ELSE 0 END) allocated
 FROM pressdesk.payment_events WHERE payment_id=p.id) e ON true WHERE p.id=$1`, id).Scan(&p.ID, &p.OrderID, &p.OrderNumber, &p.CustomerID, &p.Customer, &p.Currency, &p.Scale, &p.Amount, &p.Method, &p.Created, &p.Refunded, &p.Allocated, &p.Available)
	if err != nil {
		return p, dbError(err)
	}
	p.Events = []Event{}
	rows, err := db.QueryContext(ctx, `SELECT e.id,e.kind,e.amount::text,e.target,coalesce(e.target_id::text,''),e.reason,u.name,e.created,
 coalesce(CASE e.target WHEN 'order' THEN o.number WHEN 'ad' THEN a.headline WHEN 'appearance' THEN aa.headline||' · '||iss.issue_date::text END,'')
 FROM pressdesk.payment_events e JOIN pressdesk.users u ON u.id=e.actor JOIN pressdesk.payments p ON p.id=e.payment_id JOIN pressdesk.orders o ON o.id=p.order_id
 LEFT JOIN pressdesk.ads a ON e.target='ad' AND a.id=e.target_id
 LEFT JOIN pressdesk.ad_issues ai ON e.target='appearance' AND ai.id=e.target_id
 LEFT JOIN pressdesk.ads aa ON aa.id=ai.ad_id LEFT JOIN pressdesk.issues iss ON iss.id=ai.issue_id
 WHERE e.payment_id=$1 ORDER BY e.created,e.id`, id)
	if err != nil {
		return p, err
	}
	defer rows.Close()
	for rows.Next() {
		var e Event
		if err = rows.Scan(&e.ID, &e.Kind, &e.Amount, &e.Target, &e.TargetID, &e.Reason, &e.Actor, &e.Created, &e.TargetLabel); err != nil {
			return p, err
		}
		p.Events = append(p.Events, e)
	}
	return p, rows.Err()
}
func (s Service) List(ctx context.Context, q admin.Request, order, customer, cursor string) (Page, error) {
	p := Page{Items: []Payment{}}
	if err := s.read(ctx, q); err != nil {
		return p, err
	}
	for _, id := range []string{order, customer, cursor} {
		if id != "" && !admin.ValidID(id) {
			return p, admin.Invalid
		}
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT p.id FROM pressdesk.payments p JOIN pressdesk.orders o ON o.id=p.order_id
 WHERE ($1='' OR p.order_id=nullif($1,'')::uuid) AND ($2='' OR o.customer_id=nullif($2,'')::uuid)
 AND ($3='' OR (p.created,p.id)<(SELECT created,id FROM pressdesk.payments WHERE id=nullif($3,'')::uuid))
 ORDER BY p.created DESC,p.id DESC LIMIT 31`, order, customer, cursor)
	if err != nil {
		return p, err
	}
	ids := []string{}
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			rows.Close()
			return p, err
		}
		ids = append(ids, id)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return p, err
	}
	if len(ids) > 30 {
		p.NextCursor = ids[29]
		ids = ids[:30]
	}
	for _, id := range ids {
		item, err := detail(ctx, s.DB, id)
		if err != nil {
			return p, err
		}
		p.Items = append(p.Items, item)
	}
	return p, nil
}
func (s Service) Detail(ctx context.Context, q admin.Request, id string) (Payment, error) {
	if err := s.read(ctx, q); err != nil {
		return Payment{}, err
	}
	if !admin.ValidID(id) {
		return Payment{}, admin.Invalid
	}
	return detail(ctx, s.DB, id)
}
func (s Service) Balances(ctx context.Context, q admin.Request, id string, customer bool) ([]Balance, error) {
	if err := s.read(ctx, q); err != nil {
		return nil, err
	}
	if !admin.ValidID(id) {
		return nil, admin.Invalid
	}
	// Aggregate orders independently of payment allocations to avoid multiplying charges.
	rows, err := s.DB.QueryContext(ctx, `WITH charges AS (
 SELECT o.id AS order_id,i.currency,i.scale,sum(i.amount) AS total FROM pressdesk.orders o
 JOIN pressdesk.ads a ON a.order_id=o.id JOIN pressdesk.ad_issues i ON i.ad_id=a.id
 WHERE o.status<>'cancelled' AND i.status NOT IN('cancelled','moved') AND (($2 AND o.customer_id=$1) OR (NOT $2 AND o.id=$1))
 GROUP BY o.id,i.currency,i.scale
 ), money AS (
 SELECT p.order_id,p.currency,p.scale,sum(p.amount-coalesce(e.refunded,0)) AS received,sum(coalesce(e.allocated,0)) AS allocated
 FROM pressdesk.payments p LEFT JOIN LATERAL (
 SELECT sum(CASE WHEN kind IN('refund','reverse') THEN amount ELSE 0 END) refunded,
 sum(CASE WHEN kind='allocate' THEN amount WHEN kind='release' THEN -amount ELSE 0 END) allocated
 FROM pressdesk.payment_events WHERE payment_id=p.id) e ON true GROUP BY p.order_id,p.currency,p.scale
 )
 SELECT c.currency,c.scale,sum(c.total)::text,sum(coalesce(m.received,0))::text,sum(coalesce(m.allocated,0))::text,(sum(c.total)-sum(coalesce(m.received,0)))::text
 FROM charges c LEFT JOIN money m ON m.order_id=c.order_id AND m.currency=c.currency AND m.scale=c.scale
 GROUP BY c.currency,c.scale ORDER BY c.currency,c.scale`, id, customer)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Balance{}
	for rows.Next() {
		var b Balance
		if err = rows.Scan(&b.Currency, &b.Scale, &b.Total, &b.Received, &b.Allocated, &b.Outstanding); err != nil {
			return nil, err
		}
		result = append(result, b)
	}
	return result, rows.Err()
}
