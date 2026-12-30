package issues

import (
	"context"
	"encoding/json"
	"pressdesk/internal/admin"
	"time"
)

func (s Service) MonthReport(ctx context.Context, q admin.Request, pub, month string) (json.RawMessage, error) {
	m, e := s.Me(ctx, q)
	if e != nil {
		return nil, e
	}
	if !m.Can("issues.manage") && !m.Can("publications.read") && !m.Can("publications.manage") {
		return nil, admin.Denied
	}
	start, e := time.Parse("2006-01", month)
	if e != nil || start.Year() < 1 || !admin.ValidID(pub) {
		return nil, admin.Invalid
	}
	sales := m.Can("orders.read") || m.Can("orders.manage")
	var result json.RawMessage
	e = s.DB.QueryRowContext(ctx, `
 WITH editions AS (
 SELECT i.id,i.issue_date AS date,i.prefix,i.number,i.status,i.pages,
 (h.occurred_at AT TIME ZONE i.timezone)::date AS released,
 (now() AT TIME ZONE i.timezone)::date AS today
 FROM pressdesk.issues i LEFT JOIN pressdesk.issue_history h ON h.issue_id=i.id AND h.status='published'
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
 )
 SELECT json_build_object('issues',coalesce((SELECT json_agg(e ORDER BY e.date) FROM editions e),'[]'),
 'sales',coalesce((SELECT json_agg(s ORDER BY s.seller,s.block) FROM sales s),'[]'))`, pub, start.Format(time.DateOnly), sales).Scan(&result)
	return result, e
}
