package literal

import "testing"

func TestNumber(t *testing.T) {
	for s, want := range map[string]float64{"1M": .001, "1MEG": 1e6, "2.5e-3": .0025, "1kOhm": 1000, "1MIL": 25.4e-6, "-2u": -2e-6} {
		got, err := ParseNumber(s)
		if err != nil || got != want {
			t.Errorf("%s = %g (%v), want %g", s, got, err, want)
		}
	}
	for _, s := range []string{"", "x", "1e+", "1.2.3", "1e999"} {
		if _, err := ParseNumber(s); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
}
