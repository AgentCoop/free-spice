package frontend

import (
	"context"
	"fmt"

	"free-spice/pkg/compiler/frontend/diagnostic"
	"free-spice/pkg/compiler/frontend/normalize"
	"free-spice/pkg/compiler/frontend/provenance"
	"free-spice/pkg/compiler/frontend/resolver"
	"free-spice/pkg/compiler/hir"
	"free-spice/pkg/simulation"
)

// Result carries independent circuit and simulation specifications plus source inspection data.
// On source or normalization errors Program is nil and Simulation is empty.
type Result struct {
	Program     *hir.Program
	Simulation  simulation.Specification
	Graph       *resolver.Graph
	Diagnostics diagnostic.List
	Provenance  *provenance.Table
}

func (e *Environment) Parse(ctx context.Context, req Request) (Result, error) {
	g, err := e.Prepare(ctx, req)
	if err != nil {
		return Result{}, err
	}
	return Normalize(ctx, g)
}

// Normalize converts an existing prepared graph without reloading source.
func Normalize(ctx context.Context, g *resolver.Graph) (Result, error) {
	if g == nil || g.Root == 0 {
		return Result{}, fmt.Errorf("root source graph required")
	}
	n, err := normalize.Graph(ctx, g)
	if err != nil {
		return Result{}, err
	}
	r := Result{Graph: g, Diagnostics: n.Diagnostics, Provenance: n.Provenance}
	if n.Circuit != nil && !n.Diagnostics.HasErrors() {
		r.Program = &hir.Program{Circuit: *n.Circuit, Modules: n.Modules}
		r.Simulation = n.Simulation
	}
	return r, nil
}

// LibraryResult contains reusable declarations without an electrical root.
type LibraryResult struct {
	Modules     []hir.Module
	Graph       *resolver.Graph
	Diagnostics diagnostic.List
	Provenance  *provenance.Table
}

func (e *Environment) ParseLibraries(ctx context.Context, libs ...resolver.LibrarySource) (LibraryResult, error) {
	g, err := e.PrepareLibraries(ctx, libs...)
	if err != nil {
		return LibraryResult{}, err
	}
	n, err := normalize.Graph(ctx, g)
	if err != nil {
		return LibraryResult{}, err
	}
	return LibraryResult{Modules: n.Modules, Graph: g, Diagnostics: n.Diagnostics, Provenance: n.Provenance}, nil
}
