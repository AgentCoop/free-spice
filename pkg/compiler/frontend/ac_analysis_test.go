package frontend_test

import (
	"context"
	"free-spice/pkg/compiler/hir/value"
	"free-spice/pkg/simulation"
	"testing"

	"free-spice/pkg/compiler/frontend"
	"free-spice/pkg/compiler/frontend/source"
	"free-spice/pkg/expression"
	"free-spice/pkg/simulation/analysis"
)

func TestNormalizeACModes(t *testing.T) {
	env, _ := frontend.NewEnvironment()
	for _, tc := range []struct {
		keyword string
		mode    analysis.SweepMode
	}{
		{"LIN", analysis.LinearSweep}, {"dEc", analysis.DecadeSweep}, {"oct", analysis.OctaveSweep},
	} {
		r, err := env.Parse(context.Background(), frontend.Request{Root: source.New("deck", ".AC "+tc.keyword+" 100 10 {FMAX}\n.END")})
		if err != nil || r.Program == nil {
			t.Fatal(err, r.Diagnostics)
		}
		a, ok := r.Simulation.Analyses[0].(analysis.AC)
		if !ok || a.Kind() != analysis.ACKind || a.Sweep.Mode != tc.mode {
			t.Fatal(a)
		}
		if n, ok := value.AsNumber(a.Sweep.Points); !ok || n != 100 {
			t.Fatal(n, ok)
		}
		if n, ok := value.AsNumber(a.Sweep.StartFrequency); !ok || n != 10 {
			t.Fatal(n, ok)
		}
		expr, ok := value.AsExpression(a.Sweep.StopFrequency)
		if !ok || expr.Kind() != expression.VariableKind {
			t.Fatal(expr)
		}
		p := simulation.AnalysisPath(0).Field("Sweep")
		for _, c := range []struct {
			field string
			want  string
		}{{"Mode", tc.keyword}, {"Points", "100"}, {"StartFrequency", "10"}, {"StopFrequency", "{FMAX}"}} {
			l, ok := r.Provenance.Lookup(p.Field(c.field))
			if !ok || l.Source == nil || l.Source.Text()[l.Span.Start.Offset:l.Span.End.Offset] != c.want {
				t.Fatal(c.field, l)
			}
		}
		if len(r.Provenance.Spans(expr)) != 1 {
			t.Fatal("missing expression provenance")
		}
	}
}
func TestInvalidACSweepMode(t *testing.T) {
	env, _ := frontend.NewEnvironment()
	r, err := env.Parse(context.Background(), frontend.Request{Root: source.New("deck", ".AC INVALID 100 10 1MEG\n.END")})
	if err != nil || r.Program != nil || !r.Diagnostics.HasErrors() {
		t.Fatal(r, err)
	}
	if r.Diagnostics[0].Span.Start.Column != 5 {
		t.Fatal(r.Diagnostics)
	}
}
