package value

// Number is a real constant. Zero is a valid number.
type Number float64

func (Number) Kind() Kind { return NumberKind }
func (Number) value()     {}
func (Number) numeric()   {}
