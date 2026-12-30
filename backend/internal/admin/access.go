package admin

import (
	"context"
	"database/sql"
	"encoding/json"
)

func (s Service) Write(ctx context.Context, q Request, permission string, fn func(*sql.Tx, string) error) error {
	return s.WriteAll(ctx, q, []string{permission}, fn)
}
func (s Service) WriteAll(ctx context.Context, q Request, permissions []string, fn func(*sql.Tx, string) error) error {
	return s.WriteAuthorized(ctx, q, func(tx *sql.Tx, m Identity) error {
		for _, permission := range permissions {
			if !m.Can(permission) {
				return Denied
			}
		}
		return fn(tx, m.ID)
	})
}

// WriteAuthorized evaluates compound permissions under the same lock as the write.
func (s Service) WriteAuthorized(ctx context.Context, q Request, fn func(*sql.Tx, Identity) error) error {
	return s.transaction(ctx, func(tx *sql.Tx) error {
		m, e := current(ctx, tx, q.Token)
		if e != nil {
			return e
		}
		return fn(tx, m)
	})
}
func Audit(ctx context.Context, tx *sql.Tx, q Request, actor, action, id string, before, after any) error {
	a, e := json.Marshal(before)
	if e != nil {
		return e
	}
	b, e := json.Marshal(after)
	if e != nil {
		return e
	}
	return record(ctx, tx, q, actor, action, id, a, b)
}
func ValidID(id string) bool { return uuid.MatchString(id) }
