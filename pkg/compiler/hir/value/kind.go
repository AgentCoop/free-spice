package value

// Kind identifies the concrete payload, not the result type of an expression.
type Kind uint8

const (
	InvalidKind Kind = iota
	NumberKind
	StringKind
	ExpressionKind
	IntegerKind
	BooleanKind
	ComplexKind
	VectorKind
)
