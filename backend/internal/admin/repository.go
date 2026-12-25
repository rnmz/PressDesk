package admin

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"pressdesk/internal/database/sessions"
)

type Service struct {
	DB         *sql.DB
	SetupToken string
}
type Request struct{ Token, ID string }
type store interface{ sessions.DBTX }

func internal(err error) error {
	var pe *pgconn.PgError
	if errors.As(err, &pe) {
		switch pe.Code {
		case "23505":
			return Conflict
		case "23503", "23514", "22021", "22P02":
			return Invalid
		}
	}
	return err
}
func current(ctx context.Context, db store, token string) (Identity, error) {
	var m Identity
	if token == "" {
		return m, Unauthorized
	}
	id, err := sessions.New(db).Identify(ctx, digest(token))
	if errors.Is(err, sql.ErrNoRows) {
		return m, Unauthorized
	}
	if err != nil {
		return m, err
	}
	var raw []byte
	err = db.QueryRowContext(ctx, "SELECT to_jsonb(m) FROM pressdesk.members m WHERE id=$1 AND active", id).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return m, Unauthorized
	}
	if err != nil {
		return m, err
	}
	err = json.Unmarshal(raw, &m)
	return m, err
}
func (s Service) Me(ctx context.Context, q Request) (Identity, error) {
	return current(ctx, s.DB, q.Token)
}
func (s Service) transaction(ctx context.Context, f func(*sql.Tx) error) error {
	tx, e := s.DB.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(807084)"); e != nil {
		return e
	}
	if e = f(tx); e != nil {
		return internal(e)
	}
	return tx.Commit()
}
func record(ctx context.Context, tx *sql.Tx, q Request, actor, action, id string, before, after json.RawMessage) error {
	body, e := json.Marshal(map[string]json.RawMessage{"before": before, "after": after})
	if e != nil {
		return e
	}
	_, e = tx.ExecContext(ctx, "INSERT INTO pressdesk.audit(actor,action,entity,request_id,changes) VALUES($1,$2,$3,$4,$5)", actor, action, id, q.ID, body)
	return e
}

var sources = map[string]string{
	"users":        "SELECT * FROM pressdesk.members",
	"roles":        "SELECT * FROM pressdesk.roles",
	"publications": "SELECT * FROM pressdesk.publications",
	"audit":        "SELECT a.id,a.actor,u.name,a.action,a.entity,a.changes,a.occurred_at AS time,a.request_id AS request FROM pressdesk.audit a JOIN pressdesk.users u ON a.actor=u.id",
}

func snapshot(ctx context.Context, tx *sql.Tx, kind, id string) (json.RawMessage, error) {
	var data json.RawMessage
	e := tx.QueryRowContext(ctx, "SELECT to_jsonb(t)-'email' FROM ("+sources[kind]+") t WHERE id=$1", id).Scan(&data)
	if errors.Is(e, sql.ErrNoRows) {
		return nil, Missing
	}
	return data, e
}

type Page struct {
	Items []json.RawMessage `json:"items"`
	Next  string            `json:"nextCursor"`
}

func (s Service) List(ctx context.Context, q Request, kind, cursor, search, state string) (Page, error) {
	page := Page{Items: []json.RawMessage{}}
	m, e := s.Me(ctx, q)
	if e != nil {
		return page, e
	}
	access := map[string]bool{"users": m.Can("users.manage"), "roles": m.Can("roles.manage") || m.Can("users.manage"), "publications": m.Can("publications.read") || m.Can("publications.manage") || m.Can("issues.manage") || m.Can("catalog.read") || m.Can("blocks.manage") || m.Can("tariffs.manage"), "audit": m.Can("audit.read")}
	if !access[kind] {
		return page, Denied
	}
	if cursor != "" && !uuid.MatchString(cursor) || len(search) > 300 {
		return page, Invalid
	}
	order := "(lower(name),id)"
	filter := "name"
	if kind == "users" {
		filter = "name||' '||email"
	}
	if kind == "audit" {
		order = "(time,id)"
		filter = "name||' '||action"
	}
	compare, sort := ">", "lower(name),id"
	if kind == "audit" {
		compare, sort = "<", "time DESC,id DESC"
	}
	src := sources[kind]
	if state != "" && state != "all" {
		if kind != "users" && kind != "publications" {
			return page, Invalid
		}
		switch state {
		case "active":
			src += " WHERE active"
		case "inactive":
			src += " WHERE NOT active"
		default:
			return page, Invalid
		}
	}
	query := "WITH entries AS (" + src + ") SELECT id,to_jsonb(t) FROM entries t WHERE ($1::uuid IS NULL OR " + order + compare + "(SELECT " + order[1:len(order)-1] + " FROM entries WHERE id=$1)) AND strpos(lower(" + filter + "),lower($2))>0 ORDER BY " + sort + " LIMIT 31"
	var key any
	if cursor != "" {
		key = cursor
	}
	rows, e := s.DB.QueryContext(ctx, query, key, search)
	if e != nil {
		return page, internal(e)
	}
	defer rows.Close()
	var id string
	for rows.Next() {
		if len(page.Items) == 30 {
			page.Next = id
			break
		}
		var item json.RawMessage
		if e = rows.Scan(&id, &item); e != nil {
			return page, e
		}
		page.Items = append(page.Items, item)
	}
	return page, rows.Err()
}
