package commerce

import (
	"slices"
	"strings"
	"testing"
)

func TestAdValidation(t *testing.T) {
	const id = "10000000-0000-4000-8000-000000000001"
	base := AdInput{Kind: "paid", Headline: "Notice", PublicationID: id, BlockID: id, Issues: []string{id}}
	if !validAd(base) {
		t.Fatal("valid paid advertisement rejected")
	}
	for name, change := range map[string]func(*AdInput){
		"kind":            func(a *AdInput) { a.Kind = "other" },
		"headline":        func(a *AdInput) { a.Headline = "  " },
		"publication":     func(a *AdInput) { a.PublicationID = "invalid" },
		"block":           func(a *AdInput) { a.BlockID = "invalid" },
		"issue":           func(a *AdInput) { a.Issues = []string{"invalid"} },
		"no issues":       func(a *AdInput) { a.Issues = nil },
		"duplicate issue": func(a *AdInput) { a.Issues = []string{id, id} },
		"free reason":     func(a *AdInput) { a.Kind = "free" },
		"oversized body":  func(a *AdInput) { a.Body = strings.Repeat("界", 8001) },
		"null byte":       func(a *AdInput) { a.Contacts = "a\x00b" },
	} {
		t.Run(name, func(t *testing.T) {
			a := base
			change(&a)
			if validAd(a) {
				t.Fatal("invalid advertisement accepted")
			}
		})
	}
	base.Kind, base.FreeReason = "free", "Community notice"
	if !validAd(base) {
		t.Fatal("valid free advertisement rejected")
	}
}

func TestOrderAndAppearanceTransitions(t *testing.T) {
	orders := map[string][]string{
		"draft":                 {"awaiting_confirmation", "cancelled"},
		"awaiting_confirmation": {"confirmed", "cancelled"},
		"confirmed":             {"in_progress", "completed", "cancelled"},
		"in_progress":           {"completed", "cancelled"},
		"completed":             {}, "cancelled": {}, "unknown": {},
	}
	for stage, want := range orders {
		if got := nextStages(stage); !slices.Equal(got, want) {
			t.Errorf("order %s: got %v, want %v", stage, got, want)
		}
	}
	appearances := map[string][]string{
		"planned": {"prepared", "cancelled"}, "prepared": {"placed", "cancelled"},
		"placed": {"proofed", "cancelled"}, "proofed": {"published", "cancelled"},
		"published": {}, "cancelled": {}, "unknown": {},
	}
	for stage, want := range appearances {
		if got := nextAppearance(stage); !slices.Equal(got, want) {
			t.Errorf("appearance %s: got %v, want %v", stage, got, want)
		}
	}
}

func TestCustomerValidationBoundaries(t *testing.T) {
	active := true
	base := CustomerInput{Kind: "person", Name: "  Example  ", Phone: "+1 (212) 555-0100", Email: "user@example.org", Tags: []string{" News "}, Active: &active}
	if !base.clean() || base.Name != "Example" || base.Tags[0] != "News" {
		t.Fatal("normalization failed", base)
	}
	for name, change := range map[string]func(*CustomerInput){
		"missing active": func(c *CustomerInput) { c.Active = nil },
		"missing tags":   func(c *CustomerInput) { c.Tags = nil },
		"invalid kind":   func(c *CustomerInput) { c.Kind = "other" },
		"blank name":     func(c *CustomerInput) { c.Name = " " },
		"short phone":    func(c *CustomerInput) { c.Phone = "1234" },
		"phone letters":  func(c *CustomerInput) { c.Phone = "12345abc" },
		"display email":  func(c *CustomerInput) { c.Email = "Name <user@example.org>" },
		"duplicate tags": func(c *CustomerInput) { c.Tags = []string{"News", " news "} },
		"long tag":       func(c *CustomerInput) { c.Tags = []string{strings.Repeat("界", 41)} },
	} {
		t.Run(name, func(t *testing.T) {
			c := base
			c.Tags = slices.Clone(base.Tags)
			change(&c)
			if c.clean() {
				t.Fatal("invalid customer accepted")
			}
		})
	}
}
