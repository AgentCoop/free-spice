package value

import "fmt"

// Vector is an immutable ordered collection of scalar values. Mixed scalar
// kinds are allowed structurally; schemas determine acceptable element types.
// The zero Vector is invalid; an explicitly constructed empty vector is valid.
// Equality compares vector identity, not element-wise equality.
type Vector struct{ data *vectorData }
type vectorData struct{ values []Value }

// NewVector validates and copies scalar elements. Nested vectors are not
// supported; use domain-specific structures for matrices and tables.
func NewVector(values ...Value) (Vector, error) {
	for i, v := range values {
		if err := validateScalar(v); err != nil {
			return Vector{}, fmt.Errorf("vector element %d: %w", i, err)
		}
	}
	return Vector{data: &vectorData{values: append([]Value(nil), values...)}}, nil
}

func (Vector) Kind() Kind { return VectorKind }
func (Vector) value()     {}
func (v Vector) Len() int {
	if v.data == nil {
		return 0
	}
	return len(v.data.values)
}
func (v Vector) At(i int) (Value, bool) {
	if i < 0 || i >= v.Len() {
		return nil, false
	}
	return v.data.values[i], true
}

// Values returns a detached copy of the ordered scalar elements.
func (v Vector) Values() []Value {
	if v.data == nil {
		return nil
	}
	return append([]Value(nil), v.data.values...)
}
