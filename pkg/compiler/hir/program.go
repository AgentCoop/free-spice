// Package hir defines the source-independent high-level intermediate
// representation (HIR) of hierarchical, unevaluated circuits. It owns
// declarations, structural traversal, boundary integrity and cloning, not symbol resolution,
// elaboration or simulation.
package hir

// Program is the complete high-level compilation unit: one electrical root,
// separately imported modules. References and visibility are resolved during
// semantic compilation; simulation specifications are separate.
type Program struct {
	// Circuit contains the reusable electrical design.
	Circuit Circuit

	// Modules contains ordered, separately imported reusable definitions.
	Modules []Module
}

// Clone copies a structurally valid program without sharing mutable slices.
func (p Program) Clone() Program {
	p.Circuit = p.Circuit.Clone()
	p.Modules = append([]Module(nil), p.Modules...)
	for i := range p.Modules {
		p.Modules[i] = p.Modules[i].Clone()
	}
	return p
}
