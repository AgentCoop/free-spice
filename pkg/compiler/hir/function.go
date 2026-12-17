package hir

import "free-spice/pkg/expression"

// Function declares a reusable mathematical expression with named formal
// arguments. It belongs to a declaration scope and is referenced by name
// from expression calls. Binding, argument checks and evaluation are deferred
// to later compilation stages.
type Function struct {
	// Name identifies the function within its declaring scope.
	Name string

	// Arguments contains the ordered declarations of formal parameters. Their
	// positions correspond to the operands supplied by a function call.
	// An empty slice declares a function with no arguments.
	Arguments []FunctionArgument

	// Body is the immutable, unevaluated expression defining the result.
	// It may reference formal arguments, visible symbols and other functions;
	// those references are resolved during semantic compilation.
	Body expression.Expression
}

// FunctionArgument declares a named formal argument of a mathematical function.
type FunctionArgument struct {
	// Name identifies the argument within the function body.
	Name string
}

// FunctionArguments constructs ordered formal argument declarations from names.
func FunctionArguments(names ...string) []FunctionArgument {
	out := make([]FunctionArgument, len(names))
	for i, n := range names {
		out[i] = FunctionArgument{Name: n}
	}
	return out
}
