# Shared mathematical expressions

The expression package is independent of source, parsing, compiler stages and
numerical simulation. A mathematical expression can be constructed directly:

```go
tree := expression.Add(
    expression.Multiply(expression.Var("BASE"), expression.Const(2)),
    expression.Const(100),
)
p := parameter.Parameter{
    Name: "resistance",
    Value: value.Expression(tree),
}
```

Expression is an immutable comparable handle with private node storage. Equality
compares identity, not mathematical equivalence. Constructors allocate fresh
nodes; subtrees can be shared. Children returns a defensive copy; Child allows
indexed traversal. Kind, Number, Name and Operator expose node information.
Supported shapes are constants, variable references, unary and binary operations,
unresolved function calls, conditional expressions, voltage and branch-current
references, and simulation-context quantities (time, temperature, frequency,
Laplace variable). VoltageBetween and CurrentAt preserve unresolved names
without importing HIR; semantic binding resolves their electrical identity.

Validate checks structure, finite constants, operator arity, names and a maximum
depth of 256. It does not resolve variables, check function arity or evaluate
mathematical domains. Walk visits each distinct node identity once in preorder.
The HIR and catalog clone operations share immutable expression handles.

Source provenance lives in frontend/provenance.Table, an optional session-owned
mapping from node identity to physical source spans. It supports multiple spans
for a shared node. A future parser should create fresh nodes for separate
syntactic occurrences and populate this table from mapped source fragments.
Programmatically constructed expressions have no source dependency. Netlist AST
still retains raw mapped expression text for future parsing.

The lexer, expression parser, symbol binding, evaluator and behavioral bytecode
compiler are not implemented by this refactor. Canonical operators do not imply
a particular SPICE dialect spelling or precedence. Circuit-reference binding and function semantics will be addressed with semantic
compilation.
