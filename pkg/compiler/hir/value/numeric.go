package value

// Numeric restricts a value to real numbers, integers and unresolved numerical
// expressions. Integer-to-real conversion and expression result checks are
// semantic concerns. Complex values are deliberately excluded.
type Numeric interface {
	Value
	numeric()
}
