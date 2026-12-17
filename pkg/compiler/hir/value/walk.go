package value

import (
	"fmt"
	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/expression"
)

// ExpressionVisitor receives one expression root at its enclosing field path.
type ExpressionVisitor func(validation.Path, expression.Expression) error

// WalkExpressions visits expression-valued scalars and vector elements.
// Nil has no expression occurrence. Shared expression identities at different
// paths are visited independently. It does not validate values or walk expression children.
func WalkExpressions(v Value, path validation.Path, visit ExpressionVisitor) error {
	if visit == nil {
		return fmt.Errorf("nil expression visitor")
	}
	if v == nil {
		return nil
	}

	switch x := v.(type) {
	case Expression:
		return visit(path, x.Expr())
	case Vector:
		for i := 0; i < x.Len(); i++ {
			e, _ := x.At(i)
			if v, ok := e.(Expression); ok {
				if err := visit(path.Index("Elements", i), v.Expr()); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
