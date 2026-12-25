package issues

import (
	"fmt"
	"pressdesk/internal/admin"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

type Cutoff struct {
	Days  int    `json:"days"`
	Clock string `json:"clock"`
}
type Schedule struct {
	Version   int      `json:"version"`
	Frequency string   `json:"frequency"`
	Start     string   `json:"start"`
	End       string   `json:"end"`
	Weekdays  []int    `json:"weekdays"`
	Day       int      `json:"day"`
	Skip      []string `json:"skip"`
	Extra     []string `json:"extra"`
	Intake    Cutoff   `json:"intake"`
	Layout    *Cutoff  `json:"layout"`
	Proof     *Cutoff  `json:"proof"`
}
type Generation struct {
	From    string `json:"from"`
	To      string `json:"to"`
	Version int    `json:"version"`
	Preview *bool  `json:"preview"`
}
type Result struct {
	Dates   []string `json:"dates"`
	Created int      `json:"created"`
	Skipped int      `json:"skipped"`
}
type Input struct {
	Publication string `json:"publicationId"`
	Date        string `json:"date"`
	Number      int    `json:"number"`
	Pages       int    `json:"pages"`
	Intake      string `json:"intake"`
	Layout      string `json:"layout"`
	Proof       string `json:"proof"`
	Version     int    `json:"version"`
}
type Transition struct {
	Version int    `json:"version"`
	Status  string `json:"status"`
	Reason  string `json:"reason"`
}
type deadlines struct{ intake, layout, proof *time.Time }

const minute = "2006-01-02T15:04"

func date(s string) time.Time {
	d, e := time.Parse(time.DateOnly, s)
	if e != nil || d.Year() < 1900 || d.Year() > 9998 {
		return time.Time{}
	}
	return d
}
func period(start, end string) (time.Time, time.Time, bool) {
	a, b := date(start), date(end)
	return a, b, !a.IsZero() && !b.Before(a) && !b.After(a.AddDate(0, 0, 365))
}
func local(s string, z *time.Location) *time.Time {
	t, e := time.ParseInLocation(minute, s, z)
	if e != nil || t.Format(minute) != s {
		return nil
	}
	_, offset := t.Zone()
	for _, delta := range []time.Duration{-24 * time.Hour, 24 * time.Hour} {
		_, other := t.Add(delta).Zone()
		if other != offset && t.Add(time.Duration(offset-other)*time.Second).In(z).Format(minute) == s {
			return nil
		}
	}
	u := t.UTC()
	return &u
}
func (in Input) validate(zone string) (deadlines, error) {
	z, e := time.LoadLocation(zone)
	if e != nil || date(in.Date).IsZero() || in.Pages < 1 || in.Pages > 1000 || in.Number < 0 || in.Number > 2147483647 {
		return deadlines{}, admin.Invalid
	}
	d := deadlines{local(in.Intake, z), local(in.Layout, z), local(in.Proof, z)}
	if d.intake == nil || in.Layout != "" && d.layout == nil || in.Proof != "" && d.proof == nil {
		return d, admin.Invalid
	}
	prev := d.intake
	for _, v := range []*time.Time{d.intake, d.layout, d.proof} {
		if v == nil {
			continue
		}
		if v.Before(*prev) || v.In(z).Format(time.DateOnly) > in.Date || v.In(z).Year() < 1900 {
			return d, admin.Invalid
		}
		prev = v
	}
	return d, nil
}
func (c *Cutoff) wall(d time.Time) string {
	if c == nil {
		return ""
	}
	return d.AddDate(0, 0, -c.Days).Format(time.DateOnly) + "T" + c.Clock
}
func (s Schedule) valid() bool {
	if !slices.Contains([]string{"daily", "weekly", "monthly", "manual"}, s.Frequency) || date(s.Start).IsZero() || s.End != "" && (date(s.End).IsZero() || s.End < s.Start) || s.Day < 1 || s.Day > 31 || s.Frequency == "weekly" && len(s.Weekdays) == 0 || len(s.Weekdays) > 7 || s.Weekdays == nil || s.Skip == nil || s.Extra == nil {
		return false
	}
	for i, n := range s.Weekdays {
		if n < 1 || n > 7 || slices.Contains(s.Weekdays[:i], n) {
			return false
		}
	}
	seen := map[string]bool{}
	for _, dates := range [][]string{s.Skip, s.Extra} {
		for _, v := range dates {
			if date(v).IsZero() || seen[v] || v < s.Start || s.End != "" && v > s.End {
				return false
			}
			seen[v] = true
		}
	}
	prev := ""
	for _, c := range []*Cutoff{&s.Intake, s.Layout, s.Proof} {
		if c == nil {
			continue
		}
		t, e := time.Parse("15:04", c.Clock)
		if e != nil || t.Format("15:04") != c.Clock || c.Days < 0 || c.Days > 365 {
			return false
		}
		key := fmt.Sprintf("%03d%s", 365-c.Days, c.Clock)
		if key < prev {
			return false
		}
		prev = key
	}
	return true
}
func (s Schedule) matches(d time.Time) bool {
	k := d.Format(time.DateOnly)
	if k < s.Start || s.End != "" && k > s.End || slices.Contains(s.Skip, k) {
		return false
	}
	if slices.Contains(s.Extra, k) {
		return true
	}
	switch s.Frequency {
	case "daily":
		return true
	case "weekly":
		return slices.Contains(s.Weekdays, (int(d.Weekday())+6)%7+1)
	case "monthly":
		return d.Day() == s.Day
	}
	return false
}

var flow = []string{"planned", "accepting_ads", "layout_in_progress", "proofing", "approved_for_print", "exported", "published"}

func editable(stage string) bool { return stage == "planned" || stage == "accepting_ads" }
func next(stage string) []string {
	if stage == "cancelled" || stage == "published" {
		return []string{"archived"}
	}
	i := slices.Index(flow, stage)
	if i < 0 {
		return []string{}
	}
	return []string{flow[i+1], "cancelled"}
}
func (t Transition) valid(stage string) bool {
	return slices.Contains(next(stage), t.Status) && utf8.RuneCountInString(t.Reason) <= 500 && (t.Status != "cancelled" || strings.TrimSpace(t.Reason) != "")
}
