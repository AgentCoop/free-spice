package hir

import (
	"free-spice/pkg/compiler/hir/reference"
	"free-spice/pkg/compiler/hir/value"
)

// InitialCondition requests a node voltage during circuit initialization.
// Interpretation depends on the selected analysis and dialect semantics.
type InitialCondition struct {
	Net   reference.Net
	Value value.Numeric
}

// NodeSet supplies an initial voltage guess for operating-point iteration;
// it is not a permanent constraint or equivalent to an initial condition.
type NodeSet struct {
	Net   reference.Net
	Value value.Numeric
}
