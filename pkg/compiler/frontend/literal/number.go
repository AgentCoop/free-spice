// Package literal handles shared SPICE literal conventions.
package literal

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ParseNumber converts common SPICE scale suffixes. Trailing ASCII unit
// letters are ignored after a recognized scale (or on unscaled literals).
// Callers choose when to interpret text as a number; node names remain strings.
func ParseNumber(text string) (float64, error) {
	s := strings.ToLower(strings.TrimSpace(text))
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	digits := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
		digits++
	}
	if i < len(s) && s[i] == '.' {
		i++
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
			digits++
		}
	}
	if digits == 0 {
		return 0, fmt.Errorf("invalid SPICE number %q", text)
	}
	if i < len(s) && s[i] == 'e' {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		k := j
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if j == k {
			return 0, fmt.Errorf("invalid exponent in %q", text)
		}
		i = j
	}
	v, err := strconv.ParseFloat(s[:i], 64)
	if err != nil {
		return 0, err
	}
	suffix := s[i:]
	for _, c := range suffix {
		if c < 'a' || c > 'z' {
			return 0, fmt.Errorf("invalid suffix in %q", text)
		}
	}
	scale := 1.0
	if strings.HasPrefix(suffix, "meg") {
		scale = 1e6
	} else if strings.HasPrefix(suffix, "mil") {
		scale = 25.4e-6
	} else if len(suffix) > 0 {
		switch suffix[0] {
		case 't':
			scale = 1e12
		case 'g':
			scale = 1e9
		case 'k':
			scale = 1e3
		case 'm':
			scale = 1e-3
		case 'u':
			scale = 1e-6
		case 'n':
			scale = 1e-9
		case 'p':
			scale = 1e-12
		case 'f':
			scale = 1e-15
		}
	}
	v *= scale
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, fmt.Errorf("non-finite number %q", text)
	}
	return v, nil
}
