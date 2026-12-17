// Package reference defines unresolved electrical and declaration references.
package reference

// Net identifies a symbolic electrical node. Names are not numerical node IDs.
type Net struct{ Name string }

// Device identifies a native device declaration or hierarchical occurrence.
type Device struct{ Name string }

// Branch identifies a current-bearing branch. Terminal is optional for devices
// with multiple branch currents. Names and orientation are bound later.
type Branch struct {
	Device   Device
	Terminal string
}

// Model identifies a reusable model definition.
type Model struct{ Name string }

// Parameter identifies a symbolic parameter declaration.
type Parameter struct{ Name string }

// Subcircuit identifies a reusable subcircuit definition.
type Subcircuit struct{ Name string }

// GroundName is the canonical HIR reference node. Frontends normalize dialect aliases.
const GroundName = "0"

// Ground returns the circuit-wide reference node.
func Ground() Net { return Net{Name: GroundName} }

// IsGround identifies the canonical ground reference.
func (n Net) IsGround() bool { return n.Name == GroundName }

// Nets constructs an ordered list of symbolic net references.
func Nets(names ...string) []Net {
	out := make([]Net, len(names))
	for i, n := range names {
		out[i] = Net{Name: n}
	}
	return out
}
