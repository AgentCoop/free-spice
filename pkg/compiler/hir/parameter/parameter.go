// Package parameter defines shared named symbolic values.
package parameter

import "free-spice/pkg/compiler/hir/value"

// Parameter is a named value, formal subcircuit parameter or instance argument.
type Parameter struct {
	// Name identifies the parameter within its containing declaration.
	Name string

	// Value is the declared value or formal default. Nil is permitted only
	// in Subcircuit.Parameters, where it requires a caller-supplied argument.
	Value value.Value
}

// Number is a convenience for common programmatic declarations.
func Number(name string, v float64) Parameter {
	return Parameter{Name: name, Value: value.Number(v)}
}
