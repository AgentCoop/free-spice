package expression_test

import (
	"errors"
	"free-spice/pkg/expression"
	"math"
	"testing"
)

func TestConstruction(t *testing.T) {
	base := expression.Var("RBASE")
	mul := expression.Multiply(base, expression.Const(2))
	root := expression.Add(mul, expression.Const(100))
	if err := expression.Validate(root); err != nil {
		t.Fatal(err)
	}
	if op, ok := root.Operator(); !ok || op != expression.OpAdd {
		t.Fatal(op)
	}
	lhs, _ := root.Child(0)
	if lhs != mul {
		t.Fatal("child identity lost")
	}
	v, _ := lhs.Child(0)
	if name, ok := v.Name(); !ok || name != "RBASE" {
		t.Fatal(name)
	}
	rhs, _ := root.Child(1)
	if n, ok := rhs.Number(); !ok || n != 100 {
		t.Fatal(n)
	}
	if expression.Const(2) == expression.Const(2) {
		t.Fatal("distinct node identities collapsed")
	}
	args := []expression.Expression{base}
	call := expression.Call("ABS", args...)
	args[0] = expression.Const(7)
	copy := call.Children()
	copy[0] = expression.Const(9)
	if child, _ := call.Child(0); child != base {
		t.Fatal("call arguments aliased")
	}
	if err := expression.Validate(expression.If(expression.Binary(expression.OpGreater, base, expression.Const(0)), call, expression.Const(0))); err != nil {
		t.Fatal(err)
	}
}

func TestValidationAndWalk(t *testing.T) {
	for _, bad := range []expression.Expression{
		{}, expression.Const(math.NaN()), expression.Const(math.Inf(1)),
		expression.Var(""), expression.Call(" "), expression.Unary(expression.OpAdd, expression.Const(1)),
		expression.Binary(expression.OpNegate, expression.Const(1), expression.Const(2)),
		expression.Add(expression.Expression{}, expression.Const(1)),
	} {
		if expression.Validate(bad) == nil {
			t.Fatal("invalid node accepted", bad.Kind())
		}
	}
	x := expression.Var("X")
	root := expression.Add(x, x)
	count := 0
	if err := expression.Walk(root, func(expression.Expression) error { count++; return nil }); err != nil || count != 2 {
		t.Fatal(count, err)
	}
	stop := errors.New("stop")
	if err := expression.Walk(root, func(expression.Expression) error { return stop }); !errors.Is(err, stop) {
		t.Fatal(err)
	}
	// Shared subtrees must not cause exponential validation or traversal.
	for i := 0; i < 100; i++ {
		root = expression.Add(root, root)
	}
	if err := expression.Validate(root); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < expression.MaxDepth; i++ {
		root = expression.Negate(root)
	}
	if expression.Validate(root) == nil {
		t.Fatal("depth not enforced")
	}
}
