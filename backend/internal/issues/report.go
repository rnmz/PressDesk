package issues

import (
	"context"
	"database/sql"
	"encoding/json"
	"golang.org/x/text/currency"
	"pressdesk/internal/admin"
	"strconv"
	"time"
)

func canReadProduction(m admin.Identity) bool {
	return m.Can("issues.manage") || m.Can("publications.read") || m.Can("publications.manage")
}
func canReadSales(m admin.Identity) bool { return m.Can("orders.read") || m.Can("orders.manage") }
func canWriteCosts(m admin.Identity) bool {
	return canReadProduction(m) && canReadSales(m) && m.Can("payments.manage")
}
func (s Service) MonthReport(ctx context.Context, q admin.Request, pub, month string) (json.RawMessage, error) {
	m, e := s.Me(ctx, q)
	if e != nil {
		return nil, e
	}
	if !canReadProduction(m) {
		return nil, admin.Denied
	}
	start, e := time.Parse("2006-01", month)
	if e != nil || start.Year() < 1 || !admin.ValidID(pub) {
		return nil, admin.Invalid
	}
	sales := canReadSales(m)
	var result json.RawMessage
	e = s.DB.QueryRowContext(ctx, `
 WITH editions AS (
 SELECT i.id,i.issue_date AS date,i.prefix,i.number,i.status,i.pages,p.currency,
 CASE WHEN i.status IN ('planned','accepting_ads') THEN i.intake WHEN i.status='layout_in_progress' THEN coalesce(i.layout,i.proof) WHEN i.status='proofing' THEN i.proof END AS deadline,
 (SELECT count(*) FROM pressdesk.ad_issues ai JOIN pressdesk.ads ad ON ad.id=ai.ad_id JOIN pressdesk.orders o ON o.id=ad.order_id WHERE ai.issue_id=i.id AND ai.status='planned' AND o.status IN ('confirmed','in_progress')) AS pending,
 coalesce((SELECT json_agg(json_build_object('currency',c.currency,'scale',c.scale,'amount',c.amount::text,'version',c.version)) FROM pressdesk.issue_costs c WHERE c.issue_id=i.id AND $4::boolean),'[]') AS costs,
 (h.occurred_at AT TIME ZONE i.timezone)::date AS released,
 (now() AT TIME ZONE i.timezone)::date AS today
 FROM pressdesk.issues i JOIN pressdesk.publications p ON p.id=i.publication_id LEFT JOIN pressdesk.issue_history h ON h.issue_id=i.id AND h.status='published'
 WHERE i.publication_id=$1 AND i.issue_date >= $2::date AND i.issue_date < $2::date + interval '1 month'
 ), sales AS (
 SELECT i.issue_id AS issue,o.actor,u.name AS seller,i.block_name AS block,i.currency,i.scale,
 count(*) FILTER(WHERE a.kind='paid') AS paid,count(*) FILTER(WHERE a.kind='free') AS free,
 coalesce(sum(i.amount) FILTER(WHERE a.kind='paid'),0)::text AS amount
 FROM editions e JOIN pressdesk.ad_issues i ON i.issue_id=e.id
 JOIN pressdesk.ads a ON a.id=i.ad_id JOIN pressdesk.orders o ON o.id=a.order_id
 JOIN pressdesk.users u ON u.id=o.actor
 WHERE $3::boolean AND e.status!='cancelled' AND i.status NOT IN ('cancelled','moved')
 AND o.status IN ('confirmed','in_progress','completed')
 GROUP BY i.issue_id,o.actor,u.name,i.block_name,i.currency,i.scale
 ), related AS (
 SELECT DISTINCT o.id,o.number FROM editions e JOIN pressdesk.ad_issues ai ON ai.issue_id=e.id JOIN pressdesk.ads a ON a.id=ai.ad_id JOIN pressdesk.orders o ON o.id=a.order_id
 WHERE $4::boolean AND e.status!='cancelled' AND ai.status NOT IN ('cancelled','moved') AND o.status IN ('confirmed','in_progress','completed')
 ), charges AS (
 SELECT r.id,r.number,i.currency,i.scale,sum(i.amount) AS total FROM related r JOIN pressdesk.ads a ON a.order_id=r.id JOIN pressdesk.ad_issues i ON i.ad_id=a.id WHERE i.status NOT IN ('cancelled','moved') GROUP BY r.id,r.number,i.currency,i.scale
 ), due AS (
 SELECT c.*,c.total-coalesce((SELECT sum(p.amount-coalesce((SELECT sum(ev.amount) FROM pressdesk.payment_events ev WHERE ev.payment_id=p.id AND ev.kind IN ('refund','reverse')),0)) FROM pressdesk.payments p WHERE p.order_id=c.id AND p.currency=c.currency AND p.scale=c.scale),0) AS balance FROM charges c
 )
 SELECT json_build_object('debts',coalesce((SELECT json_agg(json_build_object('id',id,'number',number,'currency',currency,'scale',scale,'amount',balance::text) ORDER BY number) FROM due WHERE balance>0),'[]'),'issues',coalesce((SELECT json_agg(e ORDER BY e.date) FROM editions e),'[]'),
 'sales',coalesce((SELECT json_agg(s ORDER BY s.seller,s.block) FROM sales s),'[]'))`, pub, start.Format(time.DateOnly), sales, sales && (m.Can("payments.read") || m.Can("payments.manage"))).Scan(&result)
	return result, e
}

type Cost struct {
	Currency string `json:"currency"`
	Scale    int    `json:"scale"`
	Amount   string `json:"amount"`
	Version  int    `json:"version"`
}

func (s Service) SaveCost(ctx context.Context, q admin.Request, id string, in Cost) (Cost, error) {
	amount, err := strconv.ParseInt(in.Amount, 10, 64)
	unit, e := currency.ParseISO(in.Currency)
	scale, _ := currency.Standard.Rounding(unit)
	if err != nil || e != nil || strconv.FormatInt(amount, 10) != in.Amount || amount < 0 || scale != in.Scale || in.Version < 0 || !admin.ValidID(id) {
		return Cost{}, admin.Invalid
	}
	err = s.WriteAuthorized(ctx, q, func(tx *sql.Tx, m admin.Identity) error {
		if !canWriteCosts(m) {
			return admin.Denied
		}
		actor := m.ID
		var code string
		if err := tx.QueryRowContext(ctx, "SELECT p.currency FROM pressdesk.issues i JOIN pressdesk.publications p ON p.id=i.publication_id WHERE i.id=$1 AND i.status!='cancelled' FOR UPDATE OF i", id).Scan(&code); err != nil || code != in.Currency {
			return admin.Invalid
		}
		var prev int64
		var v int
		err := tx.QueryRowContext(ctx, "SELECT version,amount FROM pressdesk.issue_costs WHERE issue_id=$1 AND currency=$2 AND scale=$3", id, code, scale).Scan(&v, &prev)
		if err != nil && err != sql.ErrNoRows {
			return err
		}
		if v != in.Version {
			return admin.Conflict
		}
		in.Version++
		if _, err = tx.ExecContext(ctx, "INSERT INTO pressdesk.issue_costs(issue_id,currency,scale,amount,version,actor) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(issue_id,currency,scale) DO UPDATE SET amount=excluded.amount,version=excluded.version,actor=excluded.actor", id, code, scale, amount, in.Version, actor); err != nil {
			return err
		}
		return admin.Audit(ctx, tx, q, actor, "issues.cost", id, map[string]any{"version": v, "amount": strconv.FormatInt(prev, 10)}, in)
	})
	return in, err
}
