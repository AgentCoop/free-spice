package analysis

import (
	"errors"
	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/compiler/hir/value"
	"free-spice/pkg/expression"
	"math"
	"testing"
)

func validSweep() FrequencySweep {
	return FrequencySweep{Mode: DecadeSweep, Points: value.Number(100), StartFrequency: value.Number(10), StopFrequency: value.Expression(expression.Var("FMAX"))}
}
func TestAnalysisKinds(t *testing.T) {
	for _, c := range []struct {
		a Analysis
		k Kind
	}{
		{OperatingPoint{}, OperatingPointKind},
		{AC{Sweep: validSweep()}, ACKind},
		{Transient{OutputStep: value.Number(1e-6), StopTime: value.Number(1e-3)}, TransientKind},
	} {
		if err := Validate(c.a); err != nil {
			t.Fatal(err)
		}
		if c.a.Kind() != c.k || Clone(c.a).Kind() != c.k {
			t.Fatal(c.a)
		}
	}
	for _, a := range []Analysis{nil, (*AC)(nil), &AC{Sweep: validSweep()}, (*Transient)(nil), &Transient{}, &OperatingPoint{}} {
		if Validate(a) == nil {
			t.Fatalf("accepted non-value declaration %T", a)
		}
	}
}
func TestFrequencySweep(t *testing.T) {
	for _, mode := range []SweepMode{LinearSweep, DecadeSweep, OctaveSweep} {
		s := validSweep()
		s.Mode = mode
		if err := Validate(AC{Sweep: s}); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		edit  func(*FrequencySweep)
		field string
	}{
		{func(s *FrequencySweep) { s.Mode = InvalidSweepMode }, "Mode"},
		{func(s *FrequencySweep) { s.Mode = SweepMode(255) }, "Mode"},
		{func(s *FrequencySweep) { s.Points = value.Number(math.NaN()) }, "Points"},
		{func(s *FrequencySweep) { s.StartFrequency = nil }, "StartFrequency"},
		{func(s *FrequencySweep) { s.StopFrequency = value.Expression(expression.Expression{}) }, "StopFrequency"},
	} {
		s := validSweep()
		c.edit(&s)
		var e *validation.ValidationError
		if err := Validate(AC{Sweep: s}); !errors.As(err, &e) || e.Path != validation.Path("Sweep."+c.field) {
			t.Fatal(err)
		}
	}
}
func TestTransientCloneAndValidation(t *testing.T) {
	start, max := value.Number(0), value.Expression(expression.Var("MAXSTEP"))
	a := Transient{OutputStep: value.Number(1e-6), StopTime: value.Number(1e-3), StartTime: start, MaxStep: max}
	if err := Validate(a); err != nil {
		t.Fatal(err)
	}
	b := Clone(a).(Transient)
	if b.StartTime != a.StartTime || b.MaxStep != a.MaxStep {
		t.Fatal("immutable payloads changed")
	}
	b.StartTime = value.Number(2)
	b.MaxStep = value.Number(3)
	if n, _ := value.AsNumber(a.StartTime); n != 0 {
		t.Fatal(n)
	}
	if e, _ := value.AsExpression(a.MaxStep); e.Kind() != expression.VariableKind {
		t.Fatal(e)
	}
	for _, c := range []struct {
		edit  func(*Transient)
		field string
	}{
		{func(a *Transient) { a.OutputStep = nil }, "OutputStep"},
		{func(a *Transient) { a.StopTime = value.Number(math.Inf(1)) }, "StopTime"},
		{func(a *Transient) { a.StartTime = (*value.Number)(nil) }, "StartTime"},
		{func(a *Transient) { a.MaxStep = value.Expression(expression.Var("")) }, "MaxStep"},
	} {
		b := a
		c.edit(&b)
		var e *validation.ValidationError
		if err := Validate(b); !errors.As(err, &e) || e.Path != validation.Path(c.field) {
			t.Fatal(err)
		}
	}
}
