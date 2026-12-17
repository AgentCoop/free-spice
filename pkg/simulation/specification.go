// Package simulation defines simulation requests independently of circuit HIR.
// Numerical preparation, execution and session state are future stages.
package simulation

import (
	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/simulation/analysis"
)

// Specification describes requested analyses and settings for an independently
// compiled circuit. All numerical expressions remain unevaluated.
type Specification struct {
	Analyses   []analysis.Analysis
	Conditions OperatingConditions
	Solver     SolverOptions
}

// Path identifies a simulation specification within frontend provenance.
const Path validation.Path = "Simulation"

// AnalysisPath identifies an analysis within frontend provenance.
func AnalysisPath(index int) validation.Path { return Path.Index("Analyses", index) }

// Validate checks structural correctness, not symbol binding or numerical ranges.
// Error paths are relative to the specification.
func (s Specification) Validate() error {
	for i, a := range s.Analyses {
		if err := analysis.Validate(a); err != nil {
			return validation.At(validation.Path("").Index("Analyses", i), err)
		}
	}
	if err := s.Conditions.Validate(); err != nil {
		return validation.At("Conditions", err)
	}
	return validation.At("Solver", s.Solver.Validate())
}

// Clone copies a valid specification without sharing mutable analysis data.
// Symbolic numeric values are immutable and can be shared.
func (s Specification) Clone() Specification {
	s.Analyses = append([]analysis.Analysis(nil), s.Analyses...)
	for i, a := range s.Analyses {
		s.Analyses[i] = analysis.Clone(a)
	}
	return s
}
