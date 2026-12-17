package expression

// Operator identifies an operation, not a dialect-specific token spelling.
// Lexical spelling and precedence belong to the frontend dialect policies.
type Operator string

const (
	InvalidOperator Operator = ""
	OpPositive      Operator = "positive"
	OpNegate        Operator = "negate"
	OpNot           Operator = "not"
	OpAdd           Operator = "add"
	OpSubtract      Operator = "subtract"
	OpMultiply      Operator = "multiply"
	OpDivide        Operator = "divide"
	OpPower         Operator = "power"
	OpEqual         Operator = "equal"
	OpNotEqual      Operator = "not_equal"
	OpLess          Operator = "less"
	OpLessEqual     Operator = "less_equal"
	OpGreater       Operator = "greater"
	OpGreaterEqual  Operator = "greater_equal"
	OpAnd           Operator = "and"
	OpOr            Operator = "or"
)

// Arity reports the operand count of a supported operator, or zero if unknown.
func (o Operator) Arity() int {
	switch o {
	case OpPositive, OpNegate, OpNot:
		return 1
	case OpAdd, OpSubtract, OpMultiply, OpDivide, OpPower, OpEqual, OpNotEqual, OpLess, OpLessEqual, OpGreater, OpGreaterEqual, OpAnd, OpOr:
		return 2
	default:
		return 0
	}
}
