package value

import (
	"fmt"
	"free-spice/pkg/expression"
	"math"
)

func finite(n float64) error {
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return fmt.Errorf("non-finite numeric value")
	}
	return nil
}

// Validate checks concrete representation integrity, not schema semantics.
func Validate(v Value) error {
	switch x := v.(type) {
	case Vector:
		if x.data == nil {
			return fmt.Errorf("missing or invalid vector")
		}
		return nil // Elements were checked by NewVector and are immutable.
	default:
		return validateScalar(v)
	}
}
func validateScalar(v Value) error {
	switch x := v.(type) {
	case Boolean, Integer, String:
		return nil
	case Number:
		return finite(float64(x))
	case Complex:
		if err := finite(real(complex128(x))); err != nil {
			return err
		}
		return finite(imag(complex128(x)))
	case Expression:
		return expression.Validate(x.Expr())
	default:
		return fmt.Errorf("invalid scalar value %T; use concrete value types", v)
	}
}

// ValidateNumeric checks a concrete real-numeric value at an input boundary.
func ValidateNumeric(v Numeric) error {
	switch v.(type) {
	case Number, Integer, Expression:
		return Validate(v)
	}
	return fmt.Errorf("invalid numeric value %T; use concrete numeric types", v)
}
