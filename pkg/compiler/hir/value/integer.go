package value

// Integer is an exact signed 64-bit constant, without float64 rounding.
type Integer int64

func (Integer) Kind() Kind { return IntegerKind }
func (Integer) value()     {}
func (Integer) numeric()   {}
