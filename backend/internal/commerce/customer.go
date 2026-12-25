package commerce

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/mail"
	"pressdesk/internal/admin"
	db "pressdesk/internal/database/commercequery"
	"regexp"
	"slices"
	"strings"
)

type CustomerInput struct {
	Kind         string   `json:"kind"`
	Name         string   `json:"name"`
	LegalName    string   `json:"legalName"`
	Phone        string   `json:"phone"`
	Email        string   `json:"email"`
	Address      string   `json:"address"`
	TaxID        string   `json:"taxId"`
	Registration string   `json:"registration"`
	Notes        string   `json:"notes"`
	Tags         []string `json:"tags"`
	Active       *bool    `json:"active"`
	Version      int      `json:"version"`
	Acknowledge  bool     `json:"acknowledge"`
}
type CustomerResult struct {
	Customer   json.RawMessage   `json:"customer"`
	Duplicates []json.RawMessage `json:"duplicates"`
}

var phoneFormat = regexp.MustCompile(`^\+?[0-9() .-]+$`)

func digits(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
}
func (c *CustomerInput) clean() bool {
	for ptr, max := range map[*string]int{&c.Name: 160, &c.LegalName: 240, &c.Phone: 40, &c.Email: 254, &c.Address: 500, &c.TaxID: 64, &c.Registration: 64, &c.Notes: 3000} {
		*ptr = strings.TrimSpace(*ptr)
		if !size(*ptr, max) {
			return false
		}
	}
	if c.Kind != "person" && c.Kind != "organization" || c.Name == "" || c.Active == nil || len(c.Tags) > 20 || c.Tags == nil {
		return false
	}
	if c.Phone != "" {
		n := len(digits(c.Phone))
		if n < 5 || n > 18 || !phoneFormat.MatchString(c.Phone) {
			return false
		}
	}
	if c.Email != "" {
		a, e := mail.ParseAddress(c.Email)
		if e != nil || a.Address != c.Email {
			return false
		}
	}
	seen := map[string]bool{}
	for i, t := range c.Tags {
		t = strings.TrimSpace(t)
		k := normalized(t)
		if k == "" || !size(t, 40) || seen[k] {
			return false
		}
		seen[k] = true
		c.Tags[i] = t
	}
	return true
}
func (c CustomerInput) keys() []string {
	var keys []string
	for _, v := range [][2]string{{"name", c.Name}, {"name", c.LegalName}, {"email", c.Email}, {"phone", digits(c.Phone)}, {"tax", c.TaxID}, {"reg", c.Registration}} {
		k := normalized(v[1])
		if k == "" {
			continue
		}
		if v[0] == "phone" && len(k) > 10 {
			k = k[len(k)-10:]
		}
		keys = append(keys, v[0]+":"+k)
	}
	return keys
}
func (c CustomerInput) search() string {
	return normalized(strings.Join([]string{c.Name, c.LegalName, c.Phone, c.Email, c.Address, c.TaxID, c.Registration, strings.Join(c.Tags, " ")}, " "))
}
func (s Service) Customers(ctx context.Context, q admin.Request, f Filter) (admin.Page, error) {
	if e := s.read(ctx, q, "customers.read", "customers.manage"); e != nil {
		return admin.Page{}, e
	}
	if !f.valid() || f.Kind != "" && f.Kind != "person" && f.Kind != "organization" {
		return admin.Page{}, admin.Invalid
	}
	text := normalized(f.Search)
	phone := ""
	if phoneFormat.MatchString(text) {
		phone = digits(text)
	}
	return page(s.DB.QueryContext(ctx, `SELECT c.id,to_jsonb(c) FROM pressdesk.customer_cards c
 JOIN pressdesk.customers s ON c.id=s.id
 WHERE ($1::boolean IS NULL OR c.active=$1) AND ($2='' OR c.kind=$2)
 AND (strpos(s.search_text,$3)>0 OR ($4<>'' AND strpos(s.digits,$4)>0))
 AND ($5='' OR (s.sort_name,c.id)>(SELECT sort_name,id FROM pressdesk.customers WHERE id=nullif($5,'')::uuid))
 ORDER BY s.sort_name,c.id LIMIT 31`, f.active(), f.Kind, text, phone, f.Cursor))
}
func (s Service) Customer(ctx context.Context, q admin.Request, id string) (json.RawMessage, error) {
	if e := s.read(ctx, q, "customers.read", "customers.manage"); e != nil {
		return nil, e
	}
	if !admin.ValidID(id) {
		return nil, admin.Invalid
	}
	raw, e := db.New(s.DB).Customer(ctx, id)
	return raw, mapped(e)
}
func (s Service) SaveCustomer(ctx context.Context, q admin.Request, id string, c CustomerInput) (CustomerResult, error) {
	result := CustomerResult{Duplicates: []json.RawMessage{}}
	err := s.Write(ctx, q, "customers.manage", func(tx *sql.Tx, actor string) error {
		if !c.clean() || id != "" && !admin.ValidID(id) || id == "" && c.Version != 0 {
			return admin.Invalid
		}
		repo := db.New(tx)
		var old CustomerInput
		exclude := "00000000-0000-0000-0000-000000000000"
		action := "customers.create"
		var before json.RawMessage
		if id != "" {
			exclude = id
			action = "customers.update"
			var e error
			before, e = repo.Customer(ctx, id)
			if e != nil {
				return mapped(e)
			}
			if e = json.Unmarshal(before, &old); e != nil {
				return e
			}
			if old.Version != c.Version {
				return admin.Conflict
			}
		}
		keys := c.keys()
		if !c.Acknowledge && (id == "" || !slices.Equal(keys, old.keys()) || !*old.Active && *c.Active) {
			raw, e := json.Marshal(keys)
			if e != nil {
				return e
			}
			matches, e := repo.Matches(ctx, db.MatchesParams{Keys: raw, ExcludeID: exclude})
			if e != nil {
				return e
			}
			if len(matches) > 0 {
				result.Duplicates = matches
				return nil
			}
		}
		saved, e := persistCustomer(ctx, tx, id, c, keys)
		if e != nil {
			return e
		}
		result.Customer, e = repo.Customer(ctx, saved)
		if e != nil {
			return e
		}
		changed, e := changedFields(before, result.Customer)
		if e != nil {
			return e
		}
		return admin.Audit(ctx, tx, q, actor, action, saved, nil, map[string]any{"fields": changed, "active": *c.Active, "acknowledged": c.Acknowledge})
	})
	return result, err
}
func changedFields(before, after json.RawMessage) ([]string, error) {
	var a, b map[string]json.RawMessage
	if before != nil {
		if e := json.Unmarshal(before, &a); e != nil {
			return nil, e
		}
	}
	if e := json.Unmarshal(after, &b); e != nil {
		return nil, e
	}
	fields := []string{}
	for k, v := range b {
		if k != "id" && k != "version" && string(v) != string(a[k]) {
			fields = append(fields, k)
		}
	}
	slices.Sort(fields)
	return fields, nil
}
func persistCustomer(ctx context.Context, tx *sql.Tx, id string, c CustomerInput, keys []string) (string, error) {
	args := []any{c.Kind, c.Name, c.LegalName, c.Phone, c.Email, c.Address, c.TaxID, c.Registration, c.Notes, c.Tags, *c.Active, normalized(c.Name), c.search(), digits(c.Phone), keys}
	query := `INSERT INTO pressdesk.customers(kind,name,legal_name,phone,email,address,tax_id,registration,notes,tags,active,sort_name,search_text,digits,match_keys)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15) RETURNING id`
	if id != "" {
		args = append(args, id, c.Version)
		query = `UPDATE pressdesk.customers SET (kind,name,legal_name,phone,email,address,tax_id,registration,notes,tags,active,sort_name,search_text,digits,match_keys)=
 ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15),version=version+1 WHERE id=$16 AND version=$17 RETURNING id`
	}
	e := tx.QueryRowContext(ctx, query, args...).Scan(&id)
	return id, e
}
