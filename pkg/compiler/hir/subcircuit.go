package hir

import (
	"free-spice/pkg/compiler/hir/parameter"
	"free-spice/pkg/compiler/hir/reference"
)

// Subcircuit declares a reusable template. Parameters declare formal inputs and optional defaults;
// local parameter declarations live in Design.Scope.
type Subcircuit struct {
	Name       string
	Ports      []Port
	Parameters []parameter.Parameter
	Design     Design
}

// Instance instantiates a subcircuit template. Terminal order is significant.
type Instance struct {
	Name      string
	Target    reference.Subcircuit
	Terminals []reference.Net
	Arguments []parameter.Parameter
}
