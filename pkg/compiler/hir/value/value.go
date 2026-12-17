// Package value represents immutable, source-independent HIR parameter values.
// Parameter schemas, expression evaluation and source parsing belong elsewhere.
package value

// Value is the closed family of HIR value payloads. A nil interface is missing.
// Use concrete values, not pointers. Validate checks that contract.
type Value interface {
	Kind() Kind
	value()
}
