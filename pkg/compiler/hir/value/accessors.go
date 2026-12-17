package value

import "free-spice/pkg/expression"

// AsNumber extracts only a real literal, without lossy integer conversion.
func AsNumber(v Value) (float64, bool) { n, ok := v.(Number); return float64(n), ok }

// AsExpression retrieves the mathematical expression from an expression value.
func AsExpression(v Value) (expression.Expression, bool) {
	e, ok := v.(Expression)
	return e.Expr(), ok
}
