package expression

import (
	"fmt"
	"math"
	"strings"
)

// MaxDepth bounds the height of a supported expression tree.
const MaxDepth = 256

// Validate checks mathematical structure, not symbol existence, function
// arity, numerical domains or dialect semantics. Shared subtrees are
// validated once and their heights cached.
func Validate(e Expression) error {
	heights := make(map[Expression]int)
	var visit func(Expression, int) (int, error)
	visit = func(cur Expression, depth int) (int, error) {
		if depth > MaxDepth {
			return 0, fmt.Errorf("maximum expression depth exceeded")
		}
		if h, ok := heights[cur]; ok {
			if depth+h-1 > MaxDepth {
				return 0, fmt.Errorf("maximum expression depth exceeded")
			}
			return h, nil
		}
		switch cur.Kind() {
		case NumberKind:
			n, _ := cur.Number()
			if math.IsNaN(n) || math.IsInf(n, 0) {
				return 0, fmt.Errorf("non-finite expression constant")
			}
		case VariableKind, CallKind:
			name, _ := cur.Name()
			if strings.TrimSpace(name) == "" || strings.TrimSpace(name) != name {
				return 0, fmt.Errorf("invalid expression name %q", name)
			}
		case UnaryKind, BinaryKind:
			op, _ := cur.Operator()
			expected := 1
			if cur.Kind() == BinaryKind {
				expected = 2
			}
			if op.Arity() != expected || cur.Arity() != expected {
				return 0, fmt.Errorf("invalid operator %q for %d operands", op, expected)
			}
		case VoltageKind:
			if !validReferenceName(cur.node.positive) || !validReferenceName(cur.node.negative) {
				return 0, fmt.Errorf("invalid voltage reference")
			}
		case CurrentKind:
			if !validReferenceName(cur.node.name) || (cur.node.terminal != "" && !validReferenceName(cur.node.terminal)) {
				return 0, fmt.Errorf("invalid current reference")
			}
		case EnvironmentKind:
			if !cur.node.environment.valid() {
				return 0, fmt.Errorf("invalid environment quantity %q", cur.node.environment)
			}
		case ConditionalKind:
			if cur.Arity() != 3 {
				return 0, fmt.Errorf("invalid conditional expression")
			}
		default:
			return 0, fmt.Errorf("missing or invalid expression")
		}
		height := 1
		for i := 0; i < cur.Arity(); i++ {
			child, _ := cur.Child(i)
			h, err := visit(child, depth+1)
			if err != nil {
				return 0, fmt.Errorf("operand %d: %w", i+1, err)
			}
			if h+1 > height {
				height = h + 1
			}
		}
		heights[cur] = height
		return height, nil
	}
	_, err := visit(e, 1)
	return err
}
