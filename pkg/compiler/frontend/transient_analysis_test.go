package frontend_test

import (
	"context"
	"free-spice/pkg/compiler/frontend"
	"free-spice/pkg/compiler/frontend/source"
	"free-spice/pkg/compiler/hir/value"
	"free-spice/pkg/simulation"
	"free-spice/pkg/simulation/analysis"
	"testing"
)

func TestNormalizeTransientAndOP(t *testing.T) {
	env, _ := frontend.NewEnvironment()
	r, err := env.Parse(context.Background(), frontend.Request{Root: source.New("deck", ".OP\n.TRAN 1u 10m 0 {MAX}\n.TRAN 2u 20m\n.END")})
	if err != nil || r.Program == nil {
		t.Fatal(err, r.Diagnostics)
	}
	a := r.Simulation.Analyses
	if len(a) != 3 {
		t.Fatal(a)
	}
	if _, ok := a[0].(analysis.OperatingPoint); !ok {
		t.Fatal(a[0])
	}
	tr, ok := a[1].(analysis.Transient)
	if !ok || tr.StartTime == nil || tr.MaxStep == nil {
		t.Fatal(tr)
	}
	if n, _ := value.AsNumber(tr.StartTime); n != 0 {
		t.Fatal(n)
	}
	if e, ok := value.AsExpression(tr.MaxStep); !ok || len(r.Provenance.Spans(e)) != 1 {
		t.Fatal(e)
	}
	short := a[2].(analysis.Transient)
	if short.StartTime != nil || short.MaxStep != nil {
		t.Fatal(short)
	}
	for _, c := range []struct{ field, want string }{
		{"OutputStep", "1u"}, {"StopTime", "10m"}, {"StartTime", "0"}, {"MaxStep", "{MAX}"},
	} {
		l, ok := r.Provenance.Lookup(simulation.AnalysisPath(1).Field(c.field))
		if !ok || l.Source == nil || l.Source.Text()[l.Span.Start.Offset:l.Span.End.Offset] != c.want {
			t.Fatal(c.field, l)
		}
	}
}

func TestAnalysesRestrictedToProgramRoot(t *testing.T) {
	env, _ := frontend.NewEnvironment()
	for _, deck := range []string{
		".SUBCKT S A B\n.OP\n.ENDS\n.END",
		".OP\n.TRAN 1u 10m UIC\n.END",
	} {
		r, err := env.Parse(context.Background(), frontend.Request{Root: source.New("bad", deck)})
		if err != nil || r.Program != nil || len(r.Simulation.Analyses) != 0 || !r.Diagnostics.HasErrors() {
			t.Fatal(r, err)
		}
	}
}
