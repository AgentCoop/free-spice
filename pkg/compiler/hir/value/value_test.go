package value

import (
	"math"
	"testing"

	"free-spice/pkg/expression"
)

type embeddedValue struct{ Value }
type embeddedNumeric struct{ Numeric }

func TestValueKinds(t *testing.T) {
	tree := expression.Multiply(expression.Var("BASE"), expression.Const(2))
	vec, err := NewVector(Number(1), Expression(tree))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		v       Value
		k       Kind
		numeric bool
	}{
		{Number(0), NumberKind, true},
		{Integer(1<<60 + 1), IntegerKind, true},
		{String(""), StringKind, false},
		{Boolean(false), BooleanKind, false},
		{Complex(1 + 2i), ComplexKind, false},
		{Expression(tree), ExpressionKind, true},
		{vec, VectorKind, false},
	} {
		if tc.v.Kind() != tc.k || Validate(tc.v) != nil {
			t.Fatal(tc)
		}
		n, ok := tc.v.(Numeric)
		if ok != tc.numeric {
			t.Fatal("numeric membership", tc)
		}
		if ok && ValidateNumeric(n) != nil {
			t.Fatal("numeric validation", tc)
		}
		if _, ok := AsNumber(tc.v); ok != (tc.k == NumberKind) {
			t.Fatal("number accessor", tc)
		}
		if e, ok := AsExpression(tc.v); ok != (tc.k == ExpressionKind) || (ok && e != tree) {
			t.Fatal("expression accessor", tc)
		}
	}
	if n := Integer(1<<60 + 1); int64(n) != 1<<60+1 {
		t.Fatal("integer precision lost")
	}
	if Expression(tree) != Expression(tree) {
		t.Fatal("expression identity lost")
	}
	var missing Value
	if missing == Number(0) || missing == Boolean(false) || missing == String("") {
		t.Fatal("zero literal confused with absence")
	}
}

func TestInvalidValues(t *testing.T) {
	num := Number(1)
	for _, v := range []Value{nil, Number(math.NaN()), Number(math.Inf(1)), Number(math.Inf(-1)), Complex(complex(math.Inf(1), 0)), Complex(complex(0, math.NaN())), Expression(expression.Expression{}), Expression(expression.Var("")), Vector{}, (*Number)(nil), &num, embeddedValue{Number(1)}, embeddedNumeric{Number(1)}} {
		if Validate(v) == nil {
			t.Fatalf("invalid value accepted: %T", v)
		}
	}
	for _, v := range []Numeric{nil, Number(math.NaN()), Expression(expression.Expression{}), (*Number)(nil), &num, embeddedNumeric{Number(1)}} {
		if ValidateNumeric(v) == nil {
			t.Fatalf("invalid numeric accepted: %T", v)
		}
	}
}

func TestVector(t *testing.T) {
	items := []Value{Number(1), Integer(2), Boolean(false), String("text"), Complex(1 + 2i), Expression(expression.Var("X"))}
	v, err := NewVector(items...)
	if err != nil || Validate(v) != nil || v.Len() != 6 {
		t.Fatal(v, err)
	}
	items[0] = Number(9)
	detached := v.Values()
	detached[0] = Number(8)
	if got, ok := v.At(0); !ok || got != Number(1) {
		t.Fatal("vector aliases external storage")
	}
	for _, i := range []int{-1, v.Len()} {
		if _, ok := v.At(i); ok {
			t.Fatal("out of range")
		}
	}
	if (Vector{}).Len() != 0 || (Vector{}).Values() != nil {
		t.Fatal("invalid vector access")
	}
	if empty, err := NewVector(); err != nil || Validate(empty) != nil || empty.Len() != 0 {
		t.Fatal("explicit empty vector", err)
	}
	for _, bad := range []Value{nil, (*Number)(nil), Number(math.NaN()), v, Vector{}} {
		if _, err := NewVector(bad); err == nil {
			t.Fatal("accepted invalid or nested element")
		}
	}
	if v != v {
		t.Fatal("vector identity")
	}
}
