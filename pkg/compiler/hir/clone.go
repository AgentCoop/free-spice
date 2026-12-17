package hir

import (
	"free-spice/pkg/compiler/hir/parameter"
	"free-spice/pkg/compiler/hir/reference"
)

// Clone methods copy owned slices and references. Immutable values and expression
// handles are shared by value. Call CheckIntegrity before cloning untrusted trees.
func (f Function) Clone() Function {
	f.Arguments = append([]FunctionArgument(nil), f.Arguments...)
	return f
}
func (i Instance) Clone() Instance {
	i.Terminals = append([]reference.Net(nil), i.Terminals...)
	i.Arguments = parameter.Clone(i.Arguments)
	return i
}
func (s Subcircuit) Clone() Subcircuit {
	s.Ports = append([]Port(nil), s.Ports...)
	s.Parameters = parameter.Clone(s.Parameters)
	s.Design = s.Design.Clone()
	return s
}
func (c Circuit) Clone() Circuit {
	c.Design = c.Design.Clone()
	c.GlobalNets = append([]reference.Net(nil), c.GlobalNets...)
	return c
}
