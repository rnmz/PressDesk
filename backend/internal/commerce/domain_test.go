package commerce

import (
	"math"
	"slices"
	"testing"
)

func TestMinor(t *testing.T) {
	for _, c := range []struct {
		amount, code string
		n            int64
		scale        int16
	}{
		{"0.01", "RUB", 1, 2}, {"120", "RUB", 12000, 2}, {"1.2", "USD", 120, 2}, {"1", "JPY", 1, 0}, {"3.001", "KWD", 3001, 3}, {"92233720368547758.07", "RUB", math.MaxInt64, 2},
	} {
		n, s, e := minor(c.amount, c.code)
		if e != nil || n != c.n || s != c.scale {
			t.Error(c, n, s, e)
		}
	}
	for _, v := range []string{"0", "-1", "1.000", "2e4", "3,2", "NaN", "92233720368547758.08", "0.0", "", ".4"} {
		if _, _, e := minor(v, "RUB"); e == nil {
			t.Error(v)
		}
	}
	if _, _, e := minor("1.2", "JPY"); e == nil {
		t.Error("fractional yen")
	}
}
func TestCustomerKeys(t *testing.T) {
	a := CustomerInput{Name: " Анна   Орлова ", Phone: "+7 (900) 000-00-00"}
	b := CustomerInput{Name: "анна орлова", Phone: "8 900 000 00 00"}
	if !slices.Equal(a.keys(), b.keys()) {
		t.Fatal(a.keys(), b.keys())
	}
	active := true
	a.Active = &active
	a.Kind = "person"
	a.Tags = []string{"тест", "Тест"}
	if a.clean() {
		t.Fatal("duplicate tags")
	}
	a.Tags = []string{}
	a.Email = "broken"
	if a.clean() {
		t.Fatal("bad email")
	}
}
