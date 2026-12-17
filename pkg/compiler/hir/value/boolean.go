package value

// Boolean is a logical constant. Dialect-specific coercion is not implied.
type Boolean bool

func (Boolean) Kind() Kind { return BooleanKind }
func (Boolean) value()     {}
