package issues

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"pressdesk/internal/admin"
	"pressdesk/internal/database/planning"
	"pressdesk/internal/layouts"
	"strings"
	"time"
)

const manage = "issues.manage"

var LayoutPagesLocked = errors.New("LAYOUT_PAGES_LOCKED")
var ActiveBookings = errors.New("ISSUE_HAS_BOOKINGS")
var NotPrintReady = errors.New("ISSUE_NOT_PRINT_READY")

func (s Service) SaveSchedule(ctx context.Context, q admin.Request, pub string, in Schedule) (Schedule, error) {
	err := s.Write(ctx, q, manage, func(tx *sql.Tx, actor string) error {
		p, e := writable(ctx, tx, pub)
		if e != nil {
			return e
		}
		if !in.valid() {
			return admin.Invalid
		}
		old, e := schedule(ctx, tx, pub, p)
		if e != nil {
			return e
		}
		if old.Version != in.Version {
			return admin.Conflict
		}
		in.Version++
		raw, e := json.Marshal(in)
		if e != nil {
			return e
		}
		_, e = tx.ExecContext(ctx, `INSERT INTO pressdesk.schedules(publication_id,version,settings) VALUES($1,$2,$3)
 ON CONFLICT(publication_id) DO UPDATE SET version=excluded.version,settings=excluded.settings`, pub, in.Version, raw)
		if e != nil {
			return e
		}
		return admin.Audit(ctx, tx, q, actor, "schedules.save", pub, old, in)
	})
	return in, err
}
func (s Service) Generate(ctx context.Context, q admin.Request, pub string, g Generation) (Result, error) {
	result := Result{Dates: []string{}}
	err := s.Write(ctx, q, manage, func(tx *sql.Tx, actor string) error {
		p, e := writable(ctx, tx, pub)
		if e != nil {
			return e
		}
		rule, e := schedule(ctx, tx, pub, p)
		if e != nil {
			return e
		}
		if rule.Version == 0 || rule.Version != g.Version {
			return admin.Conflict
		}
		z, e := time.LoadLocation(p.zone)
		if e != nil {
			return e
		}
		first, last, ok := period(g.From, g.To)
		if !ok || g.Preview == nil || g.From < time.Now().In(z).Format(time.DateOnly) {
			return admin.Invalid
		}
		dates, e := planning.New(tx).Occupied(ctx, planning.OccupiedParams{PublicationID: pub, IssueDate: first, IssueDate_2: last})
		if e != nil {
			return e
		}
		occupied := map[string]bool{}
		for _, key := range dates {
			occupied[key] = true
		}
		n, e := nextNumber(ctx, tx, pub)
		if e != nil {
			return e
		}
		for day := first; !day.After(last); day = day.AddDate(0, 0, 1) {
			if !rule.matches(day) {
				continue
			}
			k := day.Format(time.DateOnly)
			if occupied[k] {
				result.Skipped++
				continue
			}
			in := Input{Publication: pub, Date: k, Pages: p.pages, Number: n, Intake: rule.Intake.wall(day), Layout: rule.Layout.wall(day), Proof: rule.Proof.wall(day)}
			d, e := in.validate(p.zone)
			if e != nil {
				return e
			}
			result.Dates = append(result.Dates, k)
			n++
			if *g.Preview {
				continue
			}
			id, e := insert(ctx, tx, in, p, d, k)
			if e != nil {
				return e
			}
			if e = history(ctx, tx, id, actor, "planned", ""); e != nil {
				return e
			}
			after, _, e := issue(ctx, tx, id)
			if e != nil {
				return e
			}
			if e = admin.Audit(ctx, tx, q, actor, "issues.generate", id, nil, after); e != nil {
				return e
			}
			result.Created++
		}
		return nil
	})
	return result, err
}
func (s Service) Save(ctx context.Context, q admin.Request, id string, in Input) (json.RawMessage, error) {
	var after json.RawMessage
	err := s.Write(ctx, q, manage, func(tx *sql.Tx, actor string) error {
		p, e := writable(ctx, tx, in.Publication)
		if e != nil {
			return e
		}
		var before json.RawMessage
		action := "issues.create"
		if id != "" {
			var c card
			before, c, e = issue(ctx, tx, id)
			if e != nil {
				return e
			}
			if c.PublicationID != in.Publication || c.Version != in.Version || !editable(c.Status) {
				return admin.Conflict
			}
			var booked, saved bool
			if e = tx.QueryRowContext(ctx, `SELECT to_char(issue_date,'YYYY-MM-DD')<>$2 AND EXISTS(SELECT 1 FROM pressdesk.ad_issues WHERE issue_id=$1 AND status NOT IN ('cancelled','moved')),
 pages<>$3 AND EXISTS(SELECT 1 FROM pressdesk.layouts WHERE issue_id=$1)
 FROM pressdesk.issues WHERE id=$1`, id, in.Date, in.Pages).Scan(&booked, &saved); e != nil {
				return e
			}
			if booked {
				return ActiveBookings
			}
			if saved {
				return LayoutPagesLocked
			}
			p.zone = c.Timezone
			action = "issues.update"
			if in.Number == 0 {
				in.Number = c.Number
			}
		} else {
			if in.Version != 0 {
				return admin.Invalid
			}
			if in.Number == 0 {
				in.Number, e = nextNumber(ctx, tx, in.Publication)
				if e != nil {
					return e
				}
			}
		}
		d, e := in.validate(p.zone)
		if e != nil {
			return e
		}
		if id == "" {
			id, e = insert(ctx, tx, in, p, d, nil)
			if e != nil {
				return e
			}
			if e = history(ctx, tx, id, actor, "planned", ""); e != nil {
				return e
			}
		} else {
			_, e = tx.ExecContext(ctx, `UPDATE pressdesk.issues SET issue_date=$1,number=$2,pages=$3,intake=$4,layout=$5,proof=$6,version=version+1 WHERE id=$7`, in.Date, in.Number, in.Pages, d.intake, d.layout, d.proof, id)
			if e != nil {
				return e
			}
		}
		after, _, e = issue(ctx, tx, id)
		if e != nil {
			return e
		}
		return admin.Audit(ctx, tx, q, actor, action, id, before, after)
	})
	return after, err
}
func (s Service) Change(ctx context.Context, q admin.Request, id string, t Transition) (json.RawMessage, error) {
	var after json.RawMessage
	err := s.Write(ctx, q, manage, func(tx *sql.Tx, actor string) error {
		if !admin.ValidID(id) {
			return admin.Invalid
		}
		var locked string
		if e := tx.QueryRowContext(ctx, "SELECT id FROM pressdesk.issues WHERE id=$1 FOR UPDATE", id).Scan(&locked); e != nil {
			return rowError(e)
		}
		before, c, e := issue(ctx, tx, id)
		if e != nil {
			return e
		}
		if _, e = writable(ctx, tx, c.PublicationID); e != nil {
			return e
		}
		if t.Version != c.Version {
			return admin.Conflict
		}
		if !t.valid(c.Status) {
			return admin.Invalid
		}
		if t.Status == "cancelled" {
			var active bool
			if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pressdesk.ad_issues WHERE issue_id=$1 AND status NOT IN ('cancelled','moved'))", id).Scan(&active); err != nil {
				return err
			}
			if active {
				return ActiveBookings
			}
		}
		if t.Status == "exported" {
			return layouts.NotReady
		}
		if t.Status == "approved_for_print" || t.Status == "exported" || t.Status == "published" {
			r, e := readiness(ctx, tx, id)
			if e != nil {
				return e
			}
			if r.PendingPlacements > 0 {
				return NotPrintReady
			}
			if e = layouts.CheckReady(ctx, tx, id); e != nil {
				return e
			}
		}
		_, e = tx.ExecContext(ctx, "UPDATE pressdesk.issues SET status=$1,version=version+1 WHERE id=$2", t.Status, id)
		if e != nil {
			return e
		}
		if e = history(ctx, tx, id, actor, t.Status, strings.TrimSpace(t.Reason)); e != nil {
			return e
		}
		after, _, e = issue(ctx, tx, id)
		if e != nil {
			return e
		}
		return admin.Audit(ctx, tx, q, actor, "issues.status", id, before, map[string]any{"issue": after, "reason": t.Reason})
	})
	return after, err
}
