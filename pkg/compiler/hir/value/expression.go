package value

import "free-spice/pkg/expression"

// Expression wraps an immutable, unevaluated mathematical expression.
// Its expected result type is determined by the containing field or schema.
type Expression expression.Expression

func (Expression) Kind() Kind { return ExpressionKind }
func (Expression) value()     {}
func (Expression) numeric()   {}

// Expr returns the underlying immutable mathematical expression.
func (e Expression) Expr() expression.Expression { return expression.Expression(e) }
