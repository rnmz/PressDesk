package issues

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"pressdesk/internal/admin"
	"pressdesk/internal/database/planning"
	"time"
)

type Service struct{ admin.Service }
type db = planning.DBTX
type publication struct {
	zone, prefix string
	pages        int
	active       bool
}
type card struct {
	Version                         int
	Status, Timezone, PublicationID string
	Number                          int
}

func rowError(e error) error {
	if errors.Is(e, sql.ErrNoRows) {
		return admin.Missing
	}
	return e
}
func publicationByID(ctx context.Context, d db, id string) (publication, error) {
	var p publication
	if !admin.ValidID(id) {
		return p, admin.Invalid
	}
	row, e := planning.New(d).Publication(ctx, id)
	p = publication{zone: row.Timezone, prefix: row.Prefix, pages: int(row.Pages), active: row.Active}
	return p, rowError(e)
}
func writable(ctx context.Context, tx *sql.Tx, id string) (publication, error) {
	p, e := publicationByID(ctx, tx, id)
	if e == nil && !p.active {
		return p, admin.Conflict
	}
	return p, e
}
func schedule(ctx context.Context, d db, id string, p publication) (Schedule, error) {

	var s Schedule
	raw, e := planning.New(d).Schedule(ctx, id)
	if errors.Is(e, sql.ErrNoRows) {
		z, e := time.LoadLocation(p.zone)
		if e != nil {
			return s, e
		}
		return Schedule{Start: time.Now().In(z).Format(time.DateOnly), Frequency: "manual", Day: 1, Weekdays: []int{}, Skip: []string{}, Extra: []string{}, Intake: Cutoff{1, "17:00"}}, nil
	}
	if e != nil {
		return s, e
	}
	e = json.Unmarshal(raw, &s)
	return s, e
}
func issue(ctx context.Context, d db, id string) (json.RawMessage, card, error) {

	var c card
	if !admin.ValidID(id) {
		return nil, c, admin.Invalid
	}
	raw, e := planning.New(d).Card(ctx, id)
	if e != nil {
		return nil, c, rowError(e)
	}
	e = json.Unmarshal(raw, &c)
	return raw, c, e
}
func history(ctx context.Context, tx *sql.Tx, id, actor, stage, reason string) error {
	_, e := tx.ExecContext(ctx, "INSERT INTO pressdesk.issue_history(issue_id,actor,status,reason) VALUES($1,$2,$3,$4)", id, actor, stage, reason)
	return e
}

type printReadiness struct {
	PendingPlacements     int `json:"pendingPlacements"`
	UnconfirmedPlacements int `json:"unconfirmedPlacements"`
}

func readiness(ctx context.Context, tx *sql.Tx, id string) (printReadiness, error) {
	var r printReadiness
	err := tx.QueryRowContext(ctx, `SELECT
		count(*) FILTER (WHERE ai.status NOT IN ('cancelled','moved') AND
			(ai.status NOT IN ('proofed','published') OR o.status NOT IN ('confirmed','in_progress','completed'))),
		count(*) FILTER (WHERE ai.status NOT IN ('cancelled','moved') AND o.status NOT IN ('confirmed','in_progress','completed'))
		FROM pressdesk.ad_issues ai JOIN pressdesk.ads a ON a.id=ai.ad_id
		JOIN pressdesk.orders o ON o.id=a.order_id WHERE ai.issue_id=$1`, id).
		Scan(&r.PendingPlacements, &r.UnconfirmedPlacements)
	return r, err
}
func nextNumber(ctx context.Context, tx *sql.Tx, pub string) (int, error) {
	n, e := planning.New(tx).NextNumber(ctx, pub)
	return int(n), e
}
func insert(ctx context.Context, tx *sql.Tx, in Input, p publication, d deadlines, source any) (string, error) {
	var id string
	e := tx.QueryRowContext(ctx, `INSERT INTO pressdesk.issues(publication_id,issue_date,number,pages,prefix,timezone,intake,layout,proof,source_date)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`, in.Publication, in.Date, in.Number, in.Pages, p.prefix, p.zone, d.intake, d.layout, d.proof, source).Scan(&id)
	return id, e
}
func (s Service) read(ctx context.Context, q admin.Request) error {
	m, e := s.Me(ctx, q)
	if e != nil {
		return e
	}
	if !m.Can("issues.manage") && !m.Can("publications.read") && !m.Can("publications.manage") {
		return admin.Denied
	}
	return nil
}
func (s Service) Schedule(ctx context.Context, q admin.Request, id string) (Schedule, error) {
	if e := s.read(ctx, q); e != nil {
		return Schedule{}, e
	}
	p, e := publicationByID(ctx, s.DB, id)
	if e != nil {
		return Schedule{}, e
	}
	return schedule(ctx, s.DB, id, p)
}
func (s Service) Detail(ctx context.Context, q admin.Request, id string) (any, error) {
	if e := s.read(ctx, q); e != nil {
		return nil, e
	}
	tx, e := s.DB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	raw, c, e := issue(ctx, tx, id)
	if e != nil {
		return nil, e
	}
	var events json.RawMessage
	e = tx.QueryRowContext(ctx, `SELECT jsonb_agg(jsonb_build_object('actor',u.name,'status',h.status,'reason',h.reason,'time',h.occurred_at) ORDER BY h.occurred_at,h.id)
 FROM pressdesk.issue_history h JOIN pressdesk.users u ON h.actor=u.id WHERE h.issue_id=$1`, id).Scan(&events)
	if e != nil {
		return nil, e
	}
	r, e := readiness(ctx, tx, id)
	if e != nil {
		return nil, e
	}
	stages := next(c.Status)
	if c.Status == "approved_for_print" {
		filtered := []string{}
		for _, stage := range stages {
			if stage != "exported" {
				filtered = append(filtered, stage)
			}
		}
		stages = filtered
	}
	return map[string]any{"issue": raw, "history": events, "next": stages, "editable": editable(c.Status), "printReadiness": r}, tx.Commit()
}
func (s Service) List(ctx context.Context, q admin.Request, id, from, to, cursor, status, basis string) (admin.Page, error) {
	page := admin.Page{Items: []json.RawMessage{}}
	if e := s.read(ctx, q); e != nil {
		return page, e
	}
	if _, _, ok := period(from, to); !ok || cursor != "" && date(cursor).IsZero() {
		return page, admin.Invalid
	}
	if _, e := publicationByID(ctx, s.DB, id); e != nil {
		return page, e
	}
	if status != "" && status != "archived" && len(next(status)) == 0 {
		return page, admin.Invalid
	}
	if cursor == "" {
		cursor = "1800-01-01"
	}
	if basis != "" && basis != "release" && basis != "deadline" {
		return page, admin.Invalid
	}
	rows, e := s.DB.QueryContext(ctx, `SELECT to_char(date,'YYYY-MM-DD'),to_jsonb(i)
 FROM pressdesk.issue_cards i WHERE "publicationId"=$1 AND date>$4 AND ($5='' OR status::text=$5)
 AND CASE WHEN $6::boolean THEN
 (intake AT TIME ZONE timezone)::date BETWEEN $2::date AND $3::date OR
 (layout AT TIME ZONE timezone)::date BETWEEN $2 AND $3 OR
 (proof AT TIME ZONE timezone)::date BETWEEN $2 AND $3
 ELSE date BETWEEN $2 AND $3 END
 ORDER BY date LIMIT 32`, id, from, to, cursor, status, basis == "deadline")
	if e != nil {
		return page, e
	}
	defer rows.Close()
	var key string
	for rows.Next() {
		if len(page.Items) == 31 {
			page.Next = key
			break
		}

		var raw json.RawMessage
		if e = rows.Scan(&key, &raw); e != nil {
			return page, e
		}
		page.Items = append(page.Items, raw)
	}
	return page, rows.Err()
}
