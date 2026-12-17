package expression

// Constructors preserve symbolic structure without evaluation or parsing.
// Validate checks structural correctness at compiler/API boundaries.
func Const(v float64) Expression { return Expression{node: &node{kind: NumberKind, number: v}} }
func Var(name string) Expression { return Expression{node: &node{kind: VariableKind, name: name}} }
func Unary(op Operator, operand Expression) Expression {
	return Expression{node: &node{kind: UnaryKind, op: op, children: []Expression{operand}}}
}
func Binary(op Operator, left, right Expression) Expression {
	return Expression{node: &node{kind: BinaryKind, op: op, children: []Expression{left, right}}}
}

// Call retains an unresolved function name and ordered arguments.
func Call(name string, args ...Expression) Expression {
	return Expression{node: &node{kind: CallKind, name: name, children: append([]Expression(nil), args...)}}
}

// If represents a conditional with separate branches. Evaluation policy is
// the responsibility of the later evaluator or behavioral compiler.
func If(condition, whenTrue, whenFalse Expression) Expression {
	return Expression{node: &node{kind: ConditionalKind, children: []Expression{condition, whenTrue, whenFalse}}}
}
func Positive(v Expression) Expression    { return Unary(OpPositive, v) }
func Negate(v Expression) Expression      { return Unary(OpNegate, v) }
func Not(v Expression) Expression         { return Unary(OpNot, v) }
func Add(a, b Expression) Expression      { return Binary(OpAdd, a, b) }
func Subtract(a, b Expression) Expression { return Binary(OpSubtract, a, b) }
func Multiply(a, b Expression) Expression { return Binary(OpMultiply, a, b) }
func Divide(a, b Expression) Expression   { return Binary(OpDivide, a, b) }
func Power(a, b Expression) Expression    { return Binary(OpPower, a, b) }
