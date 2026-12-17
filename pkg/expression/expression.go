package expression

// Kind identifies the mathematical shape of a node, independently of syntax.
type Kind uint8

const (
	InvalidKind Kind = iota
	NumberKind
	VariableKind
	UnaryKind
	BinaryKind
	CallKind
	ConditionalKind
	VoltageKind
	CurrentKind
	EnvironmentKind
)

// Expression is an immutable, comparable handle to a mathematical node.
// Equality compares node identity, not mathematical equivalence. The zero
// value is invalid. Constructors allocate distinct nodes; subtrees may be
// shared safely across expressions and compilation sessions.
type Expression struct {
	node *node
}

type node struct {
	kind        Kind
	number      float64
	name        string
	op          Operator
	children    []Expression
	positive    string
	negative    string
	terminal    string
	environment EnvironmentQuantity
}

// Kind returns the node kind, or InvalidKind for a zero expression.
func (e Expression) Kind() Kind {
	if e.node == nil {
		return InvalidKind
	}
	return e.node.kind
}

// Number returns the literal value of a numeric node.
func (e Expression) Number() (float64, bool) {
	if e.Kind() != NumberKind {
		return 0, false
	}
	return e.node.number, true
}

// Name returns the unresolved name of a variable or function call.
func (e Expression) Name() (string, bool) {
	if e.Kind() != VariableKind && e.Kind() != CallKind {
		return "", false
	}
	return e.node.name, true
}

// Operator returns the canonical operator of a unary or binary node.
func (e Expression) Operator() (Operator, bool) {
	if e.Kind() != UnaryKind && e.Kind() != BinaryKind {
		return InvalidOperator, false
	}
	return e.node.op, true
}

// Arity returns the number of immediate child expressions.
func (e Expression) Arity() int {
	if e.node == nil {
		return 0
	}
	return len(e.node.children)
}

// Child retrieves a child in operand order without exposing internal storage.
func (e Expression) Child(i int) (Expression, bool) {
	if i < 0 || i >= e.Arity() {
		return Expression{}, false
	}
	return e.node.children[i], true
}

// Children returns a defensive copy in operand order. Conditional children
// are condition, true branch and false branch, respectively.
func (e Expression) Children() []Expression {
	if e.node == nil {
		return nil
	}
	return append([]Expression(nil), e.node.children...)
}
