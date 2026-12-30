package layouts

import (
	"context"
	"database/sql"
	"encoding/json"
	"pressdesk/internal/admin"
)

// ReleaseCancelled runs under the order write lock. Group by issue so cancelling
// several ads in one order produces just one new version of that issue.
func ReleaseCancelled(ctx context.Context, tx *sql.Tx, q admin.Request, actor, order, appearance string) error {
	rows, err := tx.QueryContext(ctx, `SELECT ai.issue_id,ai.id FROM pressdesk.ad_issues ai JOIN pressdesk.ads a ON a.id=ai.ad_id
 WHERE a.order_id=$1 AND ai.status='cancelled' AND ($2='' OR ai.id::text=$2)`, order, appearance)
	if err != nil {
		return err
	}
	groups := map[string]map[string]bool{}
	for rows.Next() {
		var id, key string
		if err = rows.Scan(&id, &key); err != nil {
			rows.Close()
			return err
		}
		if groups[id] == nil {
			groups[id] = map[string]bool{}
		}
		groups[id][key] = true
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	for id, keys := range groups {
		var version int
		var doc, raw []byte
		err = tx.QueryRowContext(ctx, `SELECT l.version,l.document,l.resolved FROM pressdesk.layouts l JOIN pressdesk.issues i ON i.id=l.issue_id WHERE l.issue_id=$1 AND i.status IN ('planned','accepting_ads','layout_in_progress','proofing') ORDER BY l.version DESC LIMIT 1`, id).Scan(&version, &doc, &raw)
		if err == sql.ErrNoRows {
			continue
		}
		if err != nil {
			return err
		}
		var d Document
		var manifest map[string]resolved
		if err = json.Unmarshal(doc, &d); err != nil {
			return err
		}
		if err = json.Unmarshal(raw, &manifest); err != nil {
			return err
		}
		removed := 0
		for n := range d.Pages {
			p := &d.Pages[n]
			keep := p.Elements[:0]
			for _, e := range p.Elements {
				if e.Kind == "ad" && keys[e.AppearanceID] {
					delete(manifest, e.ID)
					removed++
					continue
				}
				keep = append(keep, e)
			}
			p.Elements = keep
		}
		if removed == 0 {
			continue
		}
		if doc, err = json.Marshal(d); err != nil {
			return err
		}
		if raw, err = json.Marshal(manifest); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO pressdesk.layouts(issue_id,version,document,resolved,actor) VALUES($1,$2,$3,$4,$5)", id, version+1, doc, raw, actor); err != nil {
			return err
		}
		if err = admin.Audit(ctx, tx, q, actor, "layouts.release", id, map[string]int{"version": version}, map[string]int{"version": version + 1, "released": removed}); err != nil {
			return err
		}
	}
	return nil
}
