package hir

import (
	"fmt"

	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/compiler/hir/value"
	"free-spice/pkg/expression"
)

// WalkExpressions visits every expression root in the circuit and imported
// modules, with its containing structural path. It visits shared expressions
// once per occurrence, not once per identity. Expression children can be
// inspected independently using expression.Child or expression.Walk.
func WalkExpressions(p Program, visit value.ExpressionVisitor) error {
	if visit == nil {
		return fmt.Errorf("nil expression visitor")
	}
	return Walk(p, func(path validation.Path, node interface{}) error {
		switch v := node.(type) {
		case expression.Expression:
			return visit(path, v)
		case value.Value:
			return value.WalkExpressions(v, path, visit)
		}
		return nil
	})
}
