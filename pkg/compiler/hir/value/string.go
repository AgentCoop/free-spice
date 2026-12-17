package value

// String is a textual constant. An empty string is valid.
type String string

func (String) Kind() Kind { return StringKind }
func (String) value()     {}
