package hir

import "free-spice/pkg/compiler/hir/reference"

// Circuit is the root high-level description. It can be built directly by
// clients or produced by netlist normalization.
type Circuit struct {
	// Name identifies the circuit for display and diagnostics; it may be empty.
	Name string

	// Design contains the root symbolic declarations and electrical network.
	Design Design

	// GlobalNets declares named nets shared across hierarchical instances.
	// Their electrical identities are resolved during compilation.
	GlobalNets []reference.Net
}
