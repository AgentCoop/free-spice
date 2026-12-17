package frontend_test

import (
	"context"
	"testing"

	"free-spice/pkg/compiler"
	"free-spice/pkg/compiler/frontend"
	"free-spice/pkg/compiler/frontend/resolver"
	"free-spice/pkg/compiler/frontend/source"
	"free-spice/pkg/compiler/hir/device"
	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/diagnostic"
	"free-spice/pkg/simulation"
)

func TestOccurrenceProvenance(t *testing.T) {
	ctx := context.Background()
	env, _ := frontend.NewEnvironment()
	r, err := env.Parse(ctx, frontend.Request{Root: source.New("deck", ".PARAM A=1 B=2\nD1 OUT 0 MD\nX1 OUT 0 S PARAMS: X=2\n.OP\n.TRAN 1u 10m\n.GLOBAL OUT\n.END")})
	if err != nil || r.Program == nil {
		t.Fatal(r.Diagnostics, err)
	}
	cases := []struct {
		path validation.Path
		want string
	}{
		{validation.CircuitPath.Design().ScopeParameter(0), "A=1"},
		{validation.CircuitPath.Design().ScopeParameter(1), "B=2"},
		{validation.CircuitPath.Design().Device(0).Terminal(0), "OUT"},
		{validation.CircuitPath.Design().Device(0).Field("Model"), "MD"},
		{validation.CircuitPath.Design().Instance(0).Field("Target"), "S"},
		{validation.CircuitPath.Design().Instance(0).Argument(0), "X=2"},
		{simulation.AnalysisPath(1).Field("StopTime"), "10m"},
		{validation.CircuitPath.GlobalNet(0), "OUT"},
	}
	for _, c := range cases {
		loc, ok := r.Provenance.Lookup(c.path)
		if !ok || loc.Source == nil {
			t.Fatal(c.path, loc)
		}
		if got := loc.Source.Text()[loc.Span.Start.Offset:loc.Span.End.Offset]; got != c.want {
			t.Fatal(c.path, got, c.want)
		}
	}
	// Core cloning preserves ordered occurrence paths without copying metadata.
	prep, err := compiler.New().Prepare(ctx, compiler.Request{Program: r.Program})
	if err != nil || prep.Program().Circuit.Design.Network.Devices[0].(device.Generic).Model.Name != "MD" {
		t.Fatal(err)
	}
	d := diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "undefined-model", Message: "missing MD", Subject: validation.CircuitPath.Design().Device(0).Field("Model")}
	if got := r.Provenance.Enrich(d); got.Span.Start.Line != 2 || got.Span.Start.Column != 10 {
		t.Fatal(got)
	}
	lib, err := env.ParseLibraries(ctx, resolver.LibrarySource{Source: source.New("lib", ".SUBCKT S A B\nR1 A B 1k\n.ENDS")})
	if err != nil || lib.Diagnostics.HasErrors() {
		t.Fatal(lib.Diagnostics, err)
	}
	offset := len(r.Program.Modules)
	if err := r.Provenance.AppendLibraries(offset, lib.Provenance); err != nil {
		t.Fatal(err)
	}
	r.Program.Modules = append(r.Program.Modules, lib.Modules...)
	loc, ok := r.Provenance.Lookup(validation.ModulePath(offset).Subcircuit(0).Design().Device(0).Parameter(0))
	if !ok || loc.Source == nil || loc.Source.Name() != "lib" || loc.Span.Start.Line != 2 {
		t.Fatal(loc)
	}
}
