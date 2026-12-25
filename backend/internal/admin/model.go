package admin

import (
	"errors"
	"golang.org/x/text/currency"
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode/utf8"
)

var (
	Invalid      = errors.New("VALIDATION_ERROR")
	Denied       = errors.New("FORBIDDEN")
	Unauthorized = errors.New("UNAUTHORIZED")
	Conflict     = errors.New("CONFLICT")
	LastAdmin    = errors.New("LAST_ADMIN")
	Missing      = errors.New("NOT_FOUND")
	Busy         = errors.New("RATE_LIMITED")
)
var Permissions = []string{"users.manage", "roles.manage", "publications.read", "publications.manage", "audit.read", "issues.manage", "customers.read", "customers.manage", "catalog.read", "blocks.manage", "tariffs.manage", "orders.read", "orders.manage", "payments.read", "payments.manage"}
var uuid = regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")

type Identity struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Email       string   `json:"email"`
	Permissions []string `json:"permissions"`
	Roles       []string `json:"roles"`
	Version     int      `json:"version"`
	Active      bool     `json:"active"`
}

func (m Identity) Can(p string) bool { return slices.Contains(m.Permissions, p) }

type User struct {
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	Active   *bool    `json:"active"`
	Roles    []string `json:"roles"`
	Password string   `json:"password"`
	Version  int      `json:"version"`
}
type Role struct {
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
	Version     int      `json:"version"`
}
type Publication struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Currency    string `json:"currency"`
	Timezone    string `json:"timezone"`
	Active      *bool  `json:"active"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	Margin      int    `json:"margin"`
	Pages       int    `json:"pages"`
	Bleed       int    `json:"bleed"`
	Prefix      string `json:"prefix"`
	Version     int    `json:"version"`
}

func validName(s string) bool { return s != "" && utf8.RuneCountInString(s) <= 80 }
func email(s string) string   { return strings.ToLower(strings.TrimSpace(s)) }
func validEmail(s string) bool {
	a, e := mail.ParseAddress(s)
	return e == nil && a.Address == s && len(s) <= 254
}
func passwordOK(s string) bool {
	return utf8.RuneCountInString(s) >= 12 && len(s) <= 256 && strings.TrimSpace(s) != ""
}
func unique(ss []string) bool {
	for i, s := range ss {
		if slices.Contains(ss[:i], s) {
			return false
		}
	}
	return true
}
func (p Publication) valid() bool {
	_, err := time.LoadLocation(p.Timezone)
	_, cur := currency.ParseISO(p.Currency)
	return validName(p.Name) && p.Active != nil && err == nil && p.Timezone != "" && p.Timezone != "Local" && cur == nil && p.Currency != "XXX" && utf8.RuneCountInString(p.Description) <= 1500 && utf8.RuneCountInString(p.Prefix) <= 16 && min(p.Width, p.Height) >= 50 && max(p.Width, p.Height) <= 2000 && p.Margin >= 0 && p.Margin < 1000 && 2*p.Margin < min(p.Width, p.Height) && p.Pages > 0 && p.Pages <= 1000 && p.Bleed >= 0 && p.Bleed <= 30
}
