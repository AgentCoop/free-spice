# Netlist frontend

The initial frontend parses one source snapshot into a source-located AST. It is not a simulator or a semantic compiler.

```go
// import "free-spice/pkg/compiler/frontend/netlist"
result, err := netlist.ParseFile(ctx, "circuit.cir", netlist.Options{
    RequireEnd: true,
})
// Handle I/O/context errors, then result.Diagnostics.HasErrors().
```

By default the first line is parsed as a statement (comment lines are skipped).
Set FirstLineIsTitle for conventional SPICE decks whose first physical line is a title.
Libraries and snippets can omit .END.

All frontend packages live under `pkg/compiler/frontend`. Pipeline: source -> preprocessor -> netlist/lexer -> netlist/parser -> netlist/ast. Shared numeric conversion is provided by `literal.ParseNumber`.
The standalone preprocessor.Process API supports configurable comment and continuation policies, with segment-based source maps. netlist.ParsePreprocessed accepts its result directly.
The preprocessor folds '+' continuations and strips full-line '*' comments and top-level semicolon comments, retaining physical byte locations.
The lexer scans top-level fields, keeping balanced expression groups intact.
The parser recognizes nested .SUBCKT/.ENDS, .PARAM, .MODEL, X instances, include/library directives, common element prefixes and analysis directives.
Other known directives retain raw arguments; unknown directives/elements retain extension nodes and produce warnings.
Expressions, device-specific fields, model parameter groups and library directives remain unevaluated. Syntax coverage is intentionally partial: no expression grammar, full dialect-specific semantics, symbol resolution or topology compilation yet. Textual include expansion is available through frontend preparation, not standalone netlist parsing. Multi-file dependency discovery is available separately through frontend.Environment.PrepareFile and frontend/resolver.
Use the diagnostic list before compiling; a partial AST is returned for inspection even on syntax errors.

## CLI

```sh
free-spice parse --require-end examples/rc/charging.cir
```

The CLI emits a JSON AST with source spans and diagnostics. Syntax errors return status 1; warnings alone do not fail parsing. Unknown syntax is retained for later dialect validation.
