package spice

import (
	"context"

	"free-spice/pkg/compiler"
	"free-spice/pkg/compiler/frontend"
	"free-spice/pkg/compiler/hir"
	"free-spice/pkg/compiler/hir/parameter"
	"free-spice/pkg/simulation"
)

// SourcePreparation keeps frontend inspection results outside the compiler.
type SourcePreparation struct {
	Frontend frontend.Result
	Prepared *compiler.Preparation
	// Simulation is an independent validated snapshot of the requested analyses and settings.
	Simulation simulation.Specification
}

// PrepareSource orchestrates source parsing, structured module composition
// and core preparation. No compiled circuit is produced yet.
func PrepareSource(ctx context.Context, env *frontend.Environment, req frontend.Request, modules []hir.Module, parameters []parameter.Parameter) (SourcePreparation, error) {
	if env == nil {
		env, _ = frontend.NewEnvironment()
	}
	parsed, err := env.Parse(ctx, req)
	r := SourcePreparation{Frontend: parsed}
	if err != nil {
		return r, err
	}
	if parsed.Diagnostics.HasErrors() {
		return r, parsed.Diagnostics
	}
	program := *parsed.Program
	program.Modules = append(append([]hir.Module(nil), program.Modules...), modules...)
	r.Prepared, err = compiler.New().Prepare(ctx, compiler.Request{Program: &program, Parameters: parameters})
	if err == nil {
		r.Simulation = parsed.Simulation.Clone()
	}
	return r, err
}
