package payments

import "testing"

func TestParseAmount(t *testing.T) {
	for _, tc := range []struct {
		value string
		scale int
		want  int64
		valid bool
	}{
		{"10.03", 2, 1003, true}, {"1", 0, 1, true}, {"0.001", 3, 1, true},
		{"0", 2, 0, false}, {"-1", 2, 0, false}, {"1.001", 2, 0, false}, {"1e3", 2, 0, false},
		{"92233720368547758.07", 2, 9223372036854775807, true}, {"92233720368547758.08", 2, 0, false},
	} {
		got, err := parseAmount(tc.value, tc.scale)
		if (err == nil) != tc.valid || tc.valid && got != tc.want {
			t.Errorf("%s scale %d: %d %v", tc.value, tc.scale, got, err)
		}
	}
}
func TestFits(t *testing.T) {
	if !fits("100", "80", 20) || fits("100", "80", 21) || fits("100", "-1", 1) || fits("bad", "0", 1) {
		t.Fatal("invalid capacity check")
	}
}
func TestValidCurrency(t *testing.T) {
	for _, code := range []string{"RUB", "USD", "KWD", "JPY"} {
		if !validCurrency(code) {
			t.Errorf("valid currency rejected: %s", code)
		}
	}
	for _, code := range []string{"rub", "US", "USDT", "XXX", "ZZZ", ""} {
		if validCurrency(code) {
			t.Errorf("invalid currency accepted: %s", code)
		}
	}
}
