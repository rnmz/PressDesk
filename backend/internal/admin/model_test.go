package admin

import (
	"strings"
	"testing"
)

func TestPublication(t *testing.T) {
	active := true
	valid := Publication{Name: "Издание", Active: &active, Timezone: "Europe/Moscow", Currency: "RUB", Width: 210, Height: 297, Margin: 10, Pages: 8}
	if !valid.valid() {
		t.Fatal("valid publication rejected")
	}
	for name, change := range map[string]func(*Publication){
		"currency": func(p *Publication) { p.Currency = "ZZZ" },
		"timezone": func(p *Publication) { p.Timezone = "No/Zone" },
		"margin":   func(p *Publication) { p.Margin = 105 },
		"bleed":    func(p *Publication) { p.Bleed = 31 },
		"pages":    func(p *Publication) { p.Pages = 0 },
		"width":    func(p *Publication) { p.Width = 49 },
		"prefix":   func(p *Publication) { p.Prefix = strings.Repeat("№", 17) },
		"status":   func(p *Publication) { p.Active = nil },
	} {
		p := valid
		change(&p)
		if p.valid() {
			t.Error(name)
		}
	}
}
func TestPassword(t *testing.T) {
	for _, s := range []string{"short", strings.Repeat(" ", 15), strings.Repeat("x", 257), "пароль"} {
		if passwordOK(s) {
			t.Error("accepted invalid password")
		}
	}
	value := "сложный пароль"
	if !passwordOK(value) {
		t.Fatal("unicode")
	}
	a, b := hash(value), hash(value)
	if a == b || !matches(value, a) || matches("wrong", b) {
		t.Fatal("password verification")
	}
}
