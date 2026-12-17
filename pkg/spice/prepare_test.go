package spice_test

import (
	"context"
	"testing"

	"free-spice/pkg/compiler"
	"free-spice/pkg/compiler/frontend"
	"free-spice/pkg/compiler/frontend/resolver"
	"free-spice/pkg/compiler/frontend/source"
	"free-spice/pkg/compiler/hir"
	"free-spice/pkg/compiler/hir/device"
	"free-spice/pkg/compiler/hir/model"
	"free-spice/pkg/compiler/hir/reference"
	"free-spice/pkg/compiler/hir/value"
	"free-spice/pkg/simulation"
	"free-spice/pkg/simulation/analysis"
	"free-spice/pkg/spice"
)

func TestSourceAndProgrammaticInputs(t *testing.T) {
	ctx := context.Background()
	env, _ := frontend.NewEnvironment()
	modules := []hir.Module{{Name: "api", Scope: hir.Scope{Models: []model.Model{{Name: "DFAST", Type: model.Diode}}}}}
	src := source.New("main", "D1 IN 0 DFAST\n.OP\n.END")
	r, err := spice.PrepareSource(ctx, env, frontend.Request{Root: src}, modules, nil)
	if err != nil || r.Prepared == nil {
		t.Fatal(r, err)
	}
	if len(r.Simulation.Analyses) != 1 || r.Simulation.Analyses[0].Kind() != analysis.OperatingPointKind {
		t.Fatal("analysis lost", r.Simulation)
	}
	r.Frontend.Simulation.Analyses[0] = analysis.Transient{OutputStep: value.Number(1e-6), StopTime: value.Number(.01)}
	if r.Simulation.Analyses[0].Kind() != analysis.OperatingPointKind {
		t.Fatal("simulation aliases frontend")
	}
	independent := r.Simulation.Clone()
	independent.Solver.Method = simulation.Gear
	independent.Conditions.Temperature = value.Number(50)
	if err := independent.Validate(); err != nil {
		t.Fatal(err)
	}
	if r.Simulation.Solver.Method != "" || r.Simulation.Conditions.Temperature != nil {
		t.Fatal("settings not independent")
	}
	p := r.Prepared.Program()
	if len(p.Modules) != 1 || p.Circuit.Design.Network.Devices[0].(device.Generic).Model.Name != "DFAST" {
		t.Fatal(p)
	}
	// Mixed input in the opposite direction: programmatic root, source library.
	lib, err := env.ParseLibraries(ctx, resolver.LibrarySource{Source: source.New("lib", ".MODEL DFAST D(IS=1n)")})
	if err != nil || lib.Diagnostics.HasErrors() {
		t.Fatal(lib, err)
	}
	program := &hir.Program{Circuit: hir.Circuit{Design: hir.Design{Network: hir.Network{Devices: []device.Device{device.Generic{Header: device.Header{Name: "D1"}, Type: device.Diode, Terminals: reference.Nets("IN", "0"), Model: &reference.Model{Name: "DFAST"}}}}}}, Modules: lib.Modules}
	if _, err := compiler.New().Prepare(ctx, compiler.Request{Program: program}); err != nil {
		t.Fatal(err)
	}
	bad, err := spice.PrepareSource(ctx, env, frontend.Request{Root: source.New("bad", "B1 X 0 V=1\n.END")}, nil, nil)
	if err == nil || bad.Prepared != nil || !bad.Frontend.Diagnostics.HasErrors() {
		t.Fatal(bad, err)
	}
}
