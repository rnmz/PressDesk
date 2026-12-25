package commerce

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"pressdesk/internal/admin"
	"strings"
	"time"
	"unicode/utf8"
)

type Service struct{ admin.Service }
type Filter struct{ Search, Cursor, State, Kind, Date, Available, Currency string }

func (f Filter) valid() bool {
	return (f.Cursor == "" || admin.ValidID(f.Cursor)) && size(f.Search, 200) && (f.State == "" || f.State == "all" || f.State == "active" || f.State == "inactive")
}
func (f Filter) active() any {
	if f.State == "active" || f.State == "inactive" {
		return f.State == "active"
	}
	return nil
}
func (s Service) read(ctx context.Context, q admin.Request, permissions ...string) error {
	m, e := s.Me(ctx, q)
	if e != nil {
		return e
	}
	for _, permission := range permissions {
		if m.Can(permission) {
			return nil
		}
	}
	return admin.Denied
}
func mapped(e error) error {
	if errors.Is(e, sql.ErrNoRows) {
		return admin.Missing
	}
	return e
}
func size(s string, max int) bool {
	return utf8.RuneCountInString(s) <= max && !strings.ContainsRune(s, 0)
}
func normalized(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }
func day(s string) (time.Time, bool) {
	t, e := time.Parse(time.DateOnly, s)
	return t, e == nil && t.Year() >= 1900 && t.Year() <= 9998
}
func page(rows *sql.Rows, e error) (admin.Page, error) {
	p := admin.Page{Items: []json.RawMessage{}}
	if e != nil {
		return p, e
	}
	defer rows.Close()
	var key string
	for rows.Next() {
		if len(p.Items) == 30 {
			p.Next = key
			break
		}
		var raw json.RawMessage
		if e = rows.Scan(&key, &raw); e != nil {
			return p, e
		}
		p.Items = append(p.Items, raw)
	}
	return p, rows.Err()
}
