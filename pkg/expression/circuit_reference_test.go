package expression_test

import (
	"free-spice/pkg/expression"
	"testing"
)

func TestCircuitReferences(t *testing.T) {
	v := expression.VoltageBetween("X1.OUT", "0")
	i := expression.CurrentAt("M1", "drain")
	if p, n, ok := v.VoltageReference(); !ok || p != "X1.OUT" || n != "0" {
		t.Fatal(p, n, ok)
	}
	if d, p, ok := i.CurrentReference(); !ok || d != "M1" || p != "drain" {
		t.Fatal(d, p, ok)
	}
	if q, ok := expression.Time().EnvironmentReference(); !ok || q != expression.TimeQuantity {
		t.Fatal(q, ok)
	}
	for _, e := range []expression.Expression{v, i, expression.Time(), expression.Temperature(), expression.Frequency(), expression.Laplace(), expression.Add(v, i)} {
		if err := expression.Validate(e); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range []expression.Expression{expression.Voltage(""), expression.VoltageBetween("OUT", " "), expression.Current(""), expression.CurrentAt("V1", " "), expression.Environment("invalid")} {
		if expression.Validate(e) == nil {
			t.Fatal("invalid reference accepted")
		}
	}
	if _, _, ok := v.CurrentReference(); ok {
		t.Fatal("incorrect reference kind")
	}
}
