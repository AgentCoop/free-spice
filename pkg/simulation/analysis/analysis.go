// Package analysis defines source-independent analysis declarations.
// It does not evaluate expressions, configure solvers or execute simulations.
package analysis

// Analysis is a declarative analysis configuration. Use concrete values,
// not pointers, in a program. Validate must be called at API boundaries.
type Analysis interface {
	Kind() Kind
	Validate() error
	Clone() Analysis
	analysis()
}
