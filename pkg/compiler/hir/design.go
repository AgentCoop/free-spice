package hir

// Design describes the contents of a hierarchical electrical container.
// Circuit and Subcircuit own a Design; a Module contains definitions only.
type Design struct {
	// Scope contains local parameters, functions, models and subcircuit definitions.
	Scope Scope

	// Network contains native devices and subcircuit instances with symbolic connections.
	Network Network

	// InitialConditions contains local node-voltage initialization requests.
	InitialConditions []InitialCondition

	// NodeSets contains local operating-point voltage guesses.
	NodeSets []NodeSet
}

// Clone copies a structurally valid design, including its nested definitions.
func (d Design) Clone() Design {
	d.Scope = d.Scope.Clone()
	d.Network = d.Network.Clone()
	d.InitialConditions = append([]InitialCondition(nil), d.InitialConditions...)
	d.NodeSets = append([]NodeSet(nil), d.NodeSets...)
	return d
}
