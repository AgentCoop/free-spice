package simulation

import (
	"errors"
	"free-spice/pkg/compiler/hir/reference"
	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/compiler/hir/value"
	"free-spice/pkg/expression"
	"free-spice/pkg/simulation/analysis"
	"testing"
)

func TestAnalysisValidationPaths(t *testing.T) {
	for _, tc := range []struct {
		a    analysis.Analysis
		path validation.Path
	}{
		{nil, "Analyses[0]"},
		{(*analysis.AC)(nil), "Analyses[0]"},
		{&analysis.OperatingPoint{}, "Analyses[0]"},
		{analysis.AC{}, "Analyses[0].Sweep.Mode"},
		{analysis.Transient{OutputStep: value.Number(1e-6)}, "Analyses[0].StopTime"},
	} {
		p := Specification{Analyses: []analysis.Analysis{tc.a}}
		var e *validation.ValidationError
		if err := p.Validate(); !errors.As(err, &e) || e.Path != tc.path {
			t.Fatal(err, tc.path)
		}
	}
}

func TestSpecificationAnalysisClone(t *testing.T) {
	start := value.Number(0)
	max := value.Number(1e-5)
	p := Specification{Analyses: []analysis.Analysis{
		analysis.OperatingPoint{},
		analysis.Transient{OutputStep: value.Number(1e-6), StopTime: value.Number(1e-2), StartTime: start, MaxStep: max},
		analysis.OperatingPoint{},
	}}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	cp := p.Clone()
	tr := cp.Analyses[1].(analysis.Transient)
	tr.StartTime = value.Number(2e-6)
	tr.MaxStep = value.Number(3e-6)
	cp.Analyses[0] = tr
	cp.Analyses[1] = tr
	original := p.Analyses[1].(analysis.Transient)
	if original.StartTime != value.Number(0) || original.MaxStep != value.Number(1e-5) || p.Analyses[0].Kind() != analysis.OperatingPointKind || p.Analyses[2].Kind() != analysis.OperatingPointKind {
		t.Fatal("analysis clone aliases original or loses order")
	}
	empty := Specification{}
	if err := empty.Validate(); err != nil {
		t.Fatal(err)
	}
	if empty.Clone().Analyses != nil {
		t.Fatal("unexpected analysis declarations")
	}
}

func TestIndependentSimulationSettings(t *testing.T) {
	n := value.Number(1)
	temperature := value.Expression(expression.Var("TEMP_SETTING"))
	s := Specification{
		Analyses:   []analysis.Analysis{analysis.DC{Sweeps: []analysis.DCSweep{{Target: analysis.DCSweepTarget{Source: &reference.Device{Name: "V1"}}, Start: value.Number(0), Stop: n, Step: n}}}},
		Conditions: OperatingConditions{Temperature: temperature},
		Solver:     SolverOptions{RelativeTolerance: value.Number(.001), Method: Gear},
	}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	cp := s.Clone()
	cp.Analyses[0].(analysis.DC).Sweeps[0].Target.Source.Name = "V2"
	cp.Conditions.Temperature = value.Number(60)
	cp.Solver.Method = Trapezoidal
	if s.Analyses[0].(analysis.DC).Sweeps[0].Target.Source.Name != "V1" || s.Conditions.Temperature != temperature || s.Solver.Method != Gear {
		t.Fatal("simulation snapshot aliases original")
	}
	for _, tc := range []struct {
		s    Specification
		path validation.Path
	}{
		{Specification{Conditions: OperatingConditions{Temperature: (*value.Number)(nil)}}, "Conditions.Temperature"},
		{Specification{Solver: SolverOptions{Method: "invalid"}}, "Solver.Method"},
		{Specification{Solver: SolverOptions{RelativeTolerance: (*value.Number)(nil)}}, "Solver.RelativeTolerance"},
	} {
		var e *validation.ValidationError
		if err := tc.s.Validate(); !errors.As(err, &e) || e.Path != tc.path {
			t.Fatal(err, tc.path)
		}
	}
	paths := map[validation.Path]bool{}
	if err := Walk(s, func(p validation.Path, v interface{}) error { paths[p] = true; return nil }); err != nil {
		t.Fatal(err)
	}
	for _, p := range []validation.Path{"", "Analyses[0]", "Analyses[0].Sweeps[0].Target", "Conditions", "Solver"} {
		if !paths[p] {
			t.Fatal("missing", p)
		}
	}
	stop := errors.New("stop")
	if err := Walk(s, func(validation.Path, interface{}) error { return stop }); !errors.Is(err, stop) {
		t.Fatal(err)
	}
	if AnalysisPath(0) != "Simulation.Analyses[0]" {
		t.Fatal(AnalysisPath(0))
	}
}
