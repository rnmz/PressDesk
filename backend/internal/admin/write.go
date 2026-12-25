package admin

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"pressdesk/internal/database/sessions"
	"slices"
	"strings"
)

func (s Service) Save(ctx context.Context, q Request, id string, input any) (string, error) {
	if id != "" && !uuid.MatchString(id) {
		return "", Invalid
	}
	var kind string
	switch input.(type) {
	case User:
		kind = "users"
	case Role:
		kind = "roles"
	case Publication:
		kind = "publications"
	default:
		return "", Invalid
	}
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		m, e := current(ctx, tx, q.Token)
		if e != nil {
			return e
		}
		if !m.Can(kind + ".manage") {
			return Denied
		}
		var before json.RawMessage
		action := kind + ".create"
		if id != "" {
			action = kind + ".update"
			before, e = snapshot(ctx, tx, kind, id)
			if e != nil {
				return e
			}
		}
		switch in := input.(type) {
		case User:
			if !m.Can("roles.manage") {
				var elevated bool
				e = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT FROM pressdesk.roles WHERE (id=ANY($1::uuid[]) OR id IN(SELECT role_id FROM pressdesk.user_roles WHERE user_id=$2::uuid)) AND NOT permissions <@ $3::text[])", in.Roles, nullable(id), m.Permissions).Scan(&elevated)
				if e != nil {
					return e
				}
				if elevated {
					return Denied
				}
			}
			id, e = saveUser(ctx, tx, id, in)
		case Role:
			if !m.Can("users.manage") {
				var previous Role
				if before != nil {
					if e = json.Unmarshal(before, &previous); e != nil {
						return e
					}
				}
				for _, p := range append(previous.Permissions, in.Permissions...) {
					if !m.Can(p) {
						return Denied
					}
				}
			}
			id, e = saveRole(ctx, tx, id, in)
		case Publication:
			id, e = savePublication(ctx, tx, id, in)
		}
		if errors.Is(e, sql.ErrNoRows) {
			return Conflict
		}
		if e != nil {
			return e
		}
		if kind != "publications" {
			var ok bool
			if e = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT FROM pressdesk.members WHERE active AND permissions @> ARRAY['users.manage','roles.manage'])").Scan(&ok); e != nil {
				return e
			}
			if !ok {
				return LastAdmin
			}
		}
		after, e := snapshot(ctx, tx, kind, id)
		if e != nil {
			return e
		}
		return record(ctx, tx, q, m.ID, action, id, before, after)
	})
	return id, err
}
func nullable(id string) any {
	if id == "" {
		return nil
	}
	return id
}
func saveUser(ctx context.Context, tx *sql.Tx, id string, in User) (string, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Email = email(in.Email)
	if !validName(in.Name) || !validEmail(in.Email) || in.Active == nil || len(in.Roles) == 0 || len(in.Roles) > 50 || !unique(in.Roles) {
		return "", Invalid
	}
	for _, r := range in.Roles {
		if !uuid.MatchString(r) {
			return "", Invalid
		}
	}
	var encoded string
	if id == "" || in.Password != "" {
		if !passwordOK(in.Password) {
			return "", Invalid
		}
		if !acquire() {
			return "", Busy
		}
		encoded = hash(in.Password)
		release()
	}
	var e error
	if id == "" {
		e = tx.QueryRowContext(ctx, "INSERT INTO pressdesk.users(name,email,active,password_hash) VALUES($1,$2,$3,$4) RETURNING id", in.Name, in.Email, *in.Active, encoded).Scan(&id)
	} else {
		e = tx.QueryRowContext(ctx, "UPDATE pressdesk.users SET name=$1,email=$2,active=$3,password_hash=coalesce(nullif($4,''),password_hash),version=version+1 WHERE id=$5 AND version=$6 RETURNING id", in.Name, in.Email, *in.Active, encoded, id, in.Version).Scan(&id)
		if e == nil && (!*in.Active || encoded != "") {
			e = sessions.New(tx).Revoke(ctx, id)
		}
		if e == nil {
			_, e = tx.ExecContext(ctx, "DELETE FROM pressdesk.user_roles WHERE user_id=$1", id)
		}
	}
	if e != nil {
		return "", e
	}
	_, e = tx.ExecContext(ctx, "INSERT INTO pressdesk.user_roles(user_id,role_id) SELECT $1,unnest($2::uuid[])", id, in.Roles)
	return id, e
}
func saveRole(ctx context.Context, tx *sql.Tx, id string, in Role) (string, error) {
	in.Name = strings.TrimSpace(in.Name)
	if !validName(in.Name) || in.Permissions == nil || len(in.Permissions) > len(Permissions) || !unique(in.Permissions) {
		return "", Invalid
	}
	for _, p := range in.Permissions {
		if !slices.Contains(Permissions, p) {
			return "", Invalid
		}
	}
	var e error
	if id == "" {
		e = tx.QueryRowContext(ctx, "INSERT INTO pressdesk.roles(name,permissions) VALUES($1,$2) RETURNING id", in.Name, in.Permissions).Scan(&id)
	} else {
		e = tx.QueryRowContext(ctx, "UPDATE pressdesk.roles SET name=$1,permissions=$2,version=version+1 WHERE id=$3 AND version=$4 RETURNING id", in.Name, in.Permissions, id, in.Version).Scan(&id)
	}
	return id, e
}
func savePublication(ctx context.Context, tx *sql.Tx, id string, p Publication) (string, error) {
	p.Name = strings.TrimSpace(p.Name)
	p.Currency = strings.ToUpper(p.Currency)
	if !p.valid() {
		return "", Invalid
	}
	args := []any{p.Name, p.Description, p.Currency, p.Timezone, *p.Active, p.Width, p.Height, p.Margin, p.Pages, p.Bleed, p.Prefix}
	query := "INSERT INTO pressdesk.publications(name,description,currency,timezone,active,width,height,margin,pages,bleed,prefix) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id"
	if id != "" {
		args = append(args, id, p.Version)
		query = "UPDATE pressdesk.publications SET (name,description,currency,timezone,active,width,height,margin,pages,bleed,prefix)=($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11),version=version+1 WHERE id=$12 AND version=$13 RETURNING id"
	}
	e := tx.QueryRowContext(ctx, query, args...).Scan(&id)
	return id, e
}
