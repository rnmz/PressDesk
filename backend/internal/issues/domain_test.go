package issues

import (
	"slices"
	"testing"
	"time"
)

func TestRules(t *testing.T) {
	s := Schedule{Frequency: "weekly", Start: "2028-01-01", End: "2028-12-31", Weekdays: []int{1, 7}, Day: 31, Skip: []string{"2028-01-03"}, Extra: []string{"2028-01-04"}, Intake: Cutoff{2, "10:00"}, Proof: &Cutoff{1, "17:00"}}
	if !s.valid() {
		t.Fatal("valid rule rejected")
	}
	for d, want := range map[string]bool{"2028-01-02": true, "2028-01-03": false, "2028-01-04": true, "2028-01-05": false, "2029-01-01": false} {
		if s.matches(date(d)) != want {
			t.Error(d)
		}
	}
	s.Frequency = "monthly"
	if s.matches(date("2028-02-29")) || !s.matches(date("2028-03-31")) {
		t.Fatal("monthly")
	}
	s.Frequency = "manual"
	if s.matches(date("2028-03-31")) || !s.matches(date("2028-01-04")) {
		t.Fatal("manual")
	}
	s.Skip = s.Extra
	if s.valid() {
		t.Error("conflicting exceptions")
	}
	s.Skip = []string{}
	s.Proof.Days = 3
	if s.valid() {
		t.Error("reversed deadlines")
	}
	if _, _, ok := period("2028-01-01", "2029-01-01"); ok {
		t.Error("range too long")
	}
}
func TestDeadline(t *testing.T) {
	z, e := time.LoadLocation("Europe/Berlin")
	if e != nil {
		t.Fatal(e)
	}
	for _, s := range []string{"2028-03-26T02:30", "2028-10-29T02:30", "invalid"} {
		if local(s, z) != nil {
			t.Error(s)
		}
	}
	if local("2028-03-26T10:00", z).Hour() != 8 {
		t.Fatal("DST offset")
	}
	in := Input{Date: "2028-01-05", Intake: "2028-01-04T15:00", Pages: 8}
	for _, proof := range []string{"2028-01-03T11:00", "2028-01-06T10:30"} {
		in.Proof = proof
		if _, e := in.validate("UTC"); e == nil {
			t.Error(proof)
		}
	}
}
func TestWorkflow(t *testing.T) {
	for i, stage := range flow {
		for j, target := range flow {
			if slices.Contains(next(stage), target) != (j == i+1) {
				t.Error(stage, target)
			}
		}
		if (Transition{Status: "cancelled"}).valid(stage) {
			t.Fatal("missing cancellation reason")
		}
	}
	if len(next("archived")) != 0 || !slices.Equal(next("cancelled"), []string{"archived"}) || !slices.Equal(next("published"), []string{"archived"}) {
		t.Fatal("terminal states")
	}
}
