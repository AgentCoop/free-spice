package compiler

import (
	"free-spice/pkg/compiler/hir"
	"free-spice/pkg/compiler/hir/parameter"
)

// Preparation owns a validated input snapshot, not an executable circuit.
type Preparation struct {
	program    hir.Program
	parameters []parameter.Parameter
}

// Program returns a defensive copy of the complete compilation input.
func (p *Preparation) Program() *hir.Program {
	if p == nil {
		return nil
	}
	v := p.program.Clone()
	return &v
}

// Parameters returns unevaluated overrides for future semantic binding.
func (p *Preparation) Parameters() []parameter.Parameter {
	if p == nil {
		return nil
	}
	return parameter.Clone(p.parameters)
}
