package frontend_test

import (
	"context"
	"testing"

	"free-spice/pkg/compiler/frontend"
	"free-spice/pkg/compiler/frontend/resolver"
	"free-spice/pkg/compiler/frontend/source"
	"free-spice/pkg/compiler/hir/device"
	"free-spice/pkg/compiler/hir/model"
	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/compiler/hir/value"
	"free-spice/pkg/expression"
)

func TestNormalizeSource(t *testing.T) {
	ctx := context.Background()
	env, err := frontend.NewEnvironment(frontend.WithSourceLoader(source.NewMemoryLoader(map[string]string{
		"main.cir":   ".INCLUDE values.inc\nV1 IN 0 DC 5\nR1 IN OUT {BASE}\nC1 OUT 0 100n\nX1 OUT 0 FILTER PARAMS: RVAL=2k\n.OP\n.TRAN 1u 10m\n.AC DEC 10 1 1MEG\n.END\n",
		"values.inc": ".PARAM BASE=1k\n",
		"models.lib": ".MODEL DFAST D(IS=1n N=1.5)\n.SUBCKT FILTER P N PARAMS: RVAL=1k\nR1 P N {RVAL}\nD1 P N DFAST\n.ENDS\n",
	})))
	if err != nil {
		t.Fatal(err)
	}
	r, err := env.Parse(ctx, frontend.Request{Path: "main.cir", Libraries: []resolver.LibrarySource{{Path: "models.lib"}}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Program == nil || r.Diagnostics.HasErrors() {
		t.Fatal(r.Diagnostics)
	}
	c := r.Program.Circuit
	if len(c.Design.Scope.Parameters) != 1 || len(c.Design.Network.Devices) != 3 || len(c.Design.Network.Instances) != 1 || len(r.Simulation.Analyses) != 3 || len(r.Program.Modules) != 1 {
		t.Fatal(c, r.Program.Modules)
	}
	src, ok := c.Design.Network.Devices[0].(device.IndependentSource)
	if !ok || src.DC != value.Number(5) {
		t.Fatal("DC source configuration lost", src)
	}
	if loc, ok := r.Provenance.Lookup(validation.CircuitPath.Design().Device(0).Field("DC")); !ok || loc.Source == nil {
		t.Fatal("source DC provenance lost")
	}
	base := c.Design.Scope.Parameters[0]
	if l, ok := r.Provenance.Lookup(validation.CircuitPath.Design().ScopeParameter(0)); !ok || l.Span.Start.File != "values.inc" || l.Source == nil {
		t.Fatal("include origin lost")
	}
	if v, _ := value.AsNumber(base.Value); v != 1000 {
		t.Fatal(v)
	}
	res := c.Design.Network.Devices[1].(device.Generic)
	e, ok := value.AsExpression(res.Parameters[0].Value)
	if !ok || e.Kind() != expression.VariableKind {
		t.Fatal("expression lost")
	}
	if spans := r.Provenance.Spans(e); len(spans) != 1 || spans[0].Start.File != "main.cir" {
		t.Fatal(spans)
	}
	md := r.Program.Modules[0].Scope.Models[0]
	if md.Type != model.Diode || len(md.Parameters) != 2 {
		t.Fatal(md)
	}
	if v, _ := value.AsNumber(md.Parameters[0].Value); v != 1e-9 {
		t.Fatal(v)
	}
	sub := r.Program.Modules[0].Scope.Subcircuits[0]
	if len(sub.Design.Network.Devices) != 2 || len(sub.Parameters) != 1 {
		t.Fatal(sub)
	}
	if sub.Parameters[0].Value != value.Number(1000) {
		t.Fatal("formal default lost", sub.Parameters)
	}
	if loc, ok := r.Provenance.Lookup(validation.ModulePath(0).Subcircuit(0).Parameter(0).Field("Value")); !ok || loc.Source == nil {
		t.Fatal("formal default provenance lost")
	}

	x := c.Design.Network.Instances[0]
	if x.Target.Name != "FILTER" || len(x.Arguments) != 1 {
		t.Fatal(x)
	}
}

func TestNormalizationRejectsUnsupportedSyntax(t *testing.T) {
	env, _ := frontend.NewEnvironment()
	for _, deck := range []string{
		"V1 A 0 PULSE(0 5 0 1n 1n 1 2)\n.END",
		"R1 A 0 {BASE*2}\n.END",
		".MODEL M1 NMOS (LEVEL=3 VTO=0.7)\n.END",
		".OPTIONS RELTOL=0.001\n.END",
		".TRAN 1u 10m UIC\n.END",
		".UNKNOWN X\n.END",
	} {
		r, err := env.Parse(context.Background(), frontend.Request{Root: source.New("bad", deck)})
		if err != nil {
			t.Fatal(err)
		}
		if r.Program != nil || !r.Diagnostics.HasErrors() {
			t.Fatal("unsupported syntax accepted", deck)
		}
	}
}

func TestParseLibraries(t *testing.T) {
	env, _ := frontend.NewEnvironment()
	r, err := env.ParseLibraries(context.Background(), resolver.LibrarySource{Source: source.New("lib", ".SUBCKT FILTER P N\nR1 P N 1k\n.ENDS")})
	if err != nil || r.Diagnostics.HasErrors() || len(r.Modules) != 1 || r.Graph.Root != 0 {
		t.Fatal(r, err)
	}
	bad, err := env.ParseLibraries(context.Background(), resolver.LibrarySource{Source: source.New("bad", "R1 P N 1k")})
	if err != nil || !bad.Diagnostics.HasErrors() || len(bad.Modules) != 0 {
		t.Fatal(bad, err)
	}
}
