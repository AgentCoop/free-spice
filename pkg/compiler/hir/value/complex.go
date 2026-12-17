package value

// Complex is a complex constant; it is not a real Numeric.
type Complex complex128

func (Complex) Kind() Kind { return ComplexKind }
func (Complex) value()     {}
