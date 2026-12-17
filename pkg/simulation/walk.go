package simulation

import (
	"fmt"
	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/simulation/analysis"
)

// Visitor receives borrowed specification occurrences. Do not mutate them.
type Visitor func(validation.Path, interface{}) error

// Walk visits the validated specification and analysis declarations in preorder.
// Paths are relative to the specification, as in Validate.
func Walk(s Specification, visit Visitor) error {
	if visit == nil {
		return fmt.Errorf("nil simulation visitor")
	}
	if err := s.Validate(); err != nil {
		return err
	}
	if err := visit("", s); err != nil {
		return err
	}
	for i, a := range s.Analyses {
		p := validation.Path("").Index("Analyses", i)
		if err := visit(p, a); err != nil {
			return err
		}
		switch x := a.(type) {
		case analysis.AC:
			if err := visit(p.Field("Sweep"), x.Sweep); err != nil {
				return err
			}
		case analysis.Noise:
			if err := visit(p.Field("Positive"), x.Positive); err != nil {
				return err
			}
			if err := visit(p.Field("Negative"), x.Negative); err != nil {
				return err
			}
			if err := visit(p.Field("Input"), x.Input); err != nil {
				return err
			}
			if err := visit(p.Field("Sweep"), x.Sweep); err != nil {
				return err
			}
		case analysis.DC:
			for j, sweep := range x.Sweeps {
				q := p.Index("Sweeps", j)
				if err := visit(q, sweep); err != nil {
					return err
				}
				if err := visit(q.Field("Target"), sweep.Target); err != nil {
					return err
				}
			}
		}
	}
	if err := visit("Conditions", s.Conditions); err != nil {
		return err
	}
	return visit("Solver", s.Solver)
}
