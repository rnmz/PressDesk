package admin

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"errors"
	"pressdesk/internal/database/sessions"
)

type Login struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type Setup struct {
	Login
	Name string `json:"name"`
	Code string `json:"code"`
}
type Password struct {
	Current  string `json:"current"`
	Password string `json:"password"`
}

func (s Service) Empty(ctx context.Context) (bool, error) {
	var empty bool
	e := s.DB.QueryRowContext(ctx, "SELECT NOT EXISTS(SELECT FROM pressdesk.users)").Scan(&empty)
	return empty, e
}
func (s Service) Initialize(ctx context.Context, q Request, in Setup) error {
	if len(s.SetupToken) < 32 || subtle.ConstantTimeCompare(digest(s.SetupToken), digest(in.Code)) != 1 {
		return Denied
	}
	return s.transaction(ctx, func(tx *sql.Tx) error {
		var role string
		e := tx.QueryRowContext(ctx, "SELECT id FROM pressdesk.roles WHERE permissions @> ARRAY['users.manage','roles.manage'] AND NOT EXISTS(SELECT FROM pressdesk.users) LIMIT 1").Scan(&role)
		if errors.Is(e, sql.ErrNoRows) {
			return Conflict
		}
		if e != nil {
			return e
		}
		active := true
		id, e := saveUser(ctx, tx, "", User{Name: in.Name, Email: in.Email, Password: in.Password, Active: &active, Roles: []string{role}})
		if e != nil {
			return e
		}
		after, e := snapshot(ctx, tx, "users", id)
		if e != nil {
			return e
		}
		return record(ctx, tx, q, id, "users.setup", id, nil, after)
	})
}
func (s Service) Login(ctx context.Context, q Request, in Login) (string, error) {
	if len(in.Password) > 256 || len(in.Email) > 254 {
		return "", Unauthorized
	}
	if !acquire() {
		return "", Busy
	}
	defer release()
	var id, encoded string
	var blocked bool
	err := s.DB.QueryRowContext(ctx, "SELECT id,password_hash,coalesce(blocked_until>now(),false) FROM pressdesk.users WHERE active AND email=$1", email(in.Email)).Scan(&id, &encoded, &blocked)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	if blocked {
		return "", Unauthorized
	}
	if !matches(in.Password, encoded) || id == "" {
		if id != "" {
			_, err = s.DB.ExecContext(ctx, "UPDATE pressdesk.users SET failures=(failures+1)%6,blocked_until=CASE WHEN failures>=5 THEN now()+interval '1 minute' END WHERE id=$1 AND password_hash=$2", id, encoded)
			if err != nil {
				return "", err
			}
		}
		return "", Unauthorized
	}
	token := rand.Text()
	err = s.transaction(ctx, func(tx *sql.Tx) error {
		res, e := tx.ExecContext(ctx, "UPDATE pressdesk.users SET failures=0,blocked_until=NULL WHERE id=$1 AND active AND password_hash=$2", id, encoded)
		if e != nil {
			return e
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return Unauthorized
		}
		st := sessions.New(tx)
		if e = st.Prune(ctx); e != nil {
			return e
		}
		if e = st.EndSession(ctx, digest(q.Token)); e != nil {
			return e
		}
		if e = st.Create(ctx, sessions.CreateParams{Digest: digest(token), UserID: id}); e != nil {
			return e
		}
		return record(ctx, tx, q, id, "auth.login", id, nil, nil)
	})
	return token, err
}
func (s Service) Logout(ctx context.Context, q Request) error {
	return s.transaction(ctx, func(tx *sql.Tx) error {
		m, e := current(ctx, tx, q.Token)
		if errors.Is(e, Unauthorized) {
			return nil
		}
		if e != nil {
			return e
		}
		if e = sessions.New(tx).EndSession(ctx, digest(q.Token)); e != nil {
			return e
		}
		return record(ctx, tx, q, m.ID, "auth.logout", m.ID, nil, nil)
	})
}
func (s Service) Change(ctx context.Context, q Request, in Password) error {
	if !passwordOK(in.Password) || len(in.Current) > 256 || in.Current == in.Password {
		return Invalid
	}
	m, e := s.Me(ctx, q)
	if e != nil {
		return e
	}
	if !acquire() {
		return Busy
	}
	defer release()
	var encoded string
	if e = s.DB.QueryRowContext(ctx, "SELECT password_hash FROM pressdesk.users WHERE id=$1", m.ID).Scan(&encoded); e != nil {
		return e
	}
	if !matches(in.Current, encoded) {
		return Invalid
	}
	next := hash(in.Password)
	return s.transaction(ctx, func(tx *sql.Tx) error {
		if _, e := current(ctx, tx, q.Token); e != nil {
			return e
		}
		if _, e := tx.ExecContext(ctx, "UPDATE pressdesk.users SET password_hash=$1,version=version+1 WHERE id=$2", next, m.ID); e != nil {
			return e
		}
		if e := sessions.New(tx).Revoke(ctx, m.ID); e != nil {
			return e
		}
		return record(ctx, tx, q, m.ID, "auth.password", m.ID, nil, nil)
	})
}
