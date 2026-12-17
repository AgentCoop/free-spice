# Compilation pipeline

The compiler is developed in independently verifiable stages. Dialect selection
is configuration shared across stages, not a transformation of the source.
Diagnostics retain physical source locations and can be accumulated throughout.

| Stage | Package | Input | Output | Status |
|---|---|---|---|---|
| 0. Configure source environment | frontend, frontend/dialect | Loaders, libraries, preprocessing options | Reusable source configuration | Implemented |
| 1. Load source | frontend/source | File or text | Managed source snapshot | Implemented |
| 2. Preprocess | frontend/preprocessor | Source snapshot | Logical lines with physical source mapping | Implemented, single file |
| 2a. Expand textual includes | frontend/resolver | Logical statements | Contextual source stream | Initial implementation |
| 3. Tokenize | frontend/netlist/lexer | Logical line | Field tokens | Initial implementation |
| 4. Parse netlist | frontend/netlist/parser, ast | Field tokens | Hierarchical netlist AST | Initial implementation |
| 5. Parse expressions | frontend/expr | Expression fragments with source mapping | Expression AST | Reserved |
| 6a. Discover source dependencies | frontend/resolver | Logical statements and source loader | Contextual ASTs and source graph | Initial implementation |
| 6b. Normalize and compose | frontend/normalize, compiler/catalog | Contextual ASTs and API definitions | hir.Program | Initial strict subset |
| 6c. Prepare | compiler | Program and parameter overrides | Validated owned snapshot | Implemented |
| 6d. Resolve symbols | compiler/semantic | Structured program | Resolved definitions and references | Reserved |
| 7. Elaborate | compiler/elaborate | Resolved definitions | Instantiated hierarchy and bound parameters | Reserved |
| 8. Lower | compiler/elaborate | Elaborated instances | Dialect-independent circuit IR | Reserved |
| 9. Compile topology | compiler/topology | Circuit IR | Unknowns, sparsity, stamp bindings | Reserved |

Source dependency resolution is shown as a separate step, but recursively invokes
source loading, preprocessing and parsing on included files before semantic
analysis. File inclusion is distinct from subcircuit instantiation. Dialect
rules determine library selection, visibility and inclusion semantics.

## Stage 2: preprocessing

The standalone entry point is `preprocessor.Process(ctx, src, options)`.
It returns the original source snapshot, an optional deck title, logical lines
and diagnostics. The compatibility helper `Lines(src, skipTitle)` is retained.

`Policy` configures full-line and inline single-byte ASCII comment markers,
the continuation marker and whether continuation markers must occur in physical
column one. A nil policy selects the original default. A nonnil zero policy
disables comment removal and continuation folding. These are configurable
lexical rules, not complete simulator dialect implementations.

The implementation separates physical scanning, comment state, logical-line
assembly and source mapping. `Line.SourceMap()` returns an immutable,
segment-based map. `Segments()` returns a defensive copy; inserted separator
spaces are marked synthetic and map to the physical continuation marker.
`Span(start,end)` returns a physical enclosing span, including gaps for
ranges spanning multiple physical lines. The map also retains source identity.

The parser accepts either raw source via `netlist.Parse` or already processed
input via `netlist.ParsePreprocessed(ctx, result, requireEnd)`.
The resolver applies the same `PreprocessorPolicy` to root and dependent
files, but applies root-only title and .END requirements only to the root.
Frontend environment options snapshot the supplied policy.

The preprocessor still does not evaluate expressions, expand subcircuits,
splice includes or resolve library files; textual expansion belongs to the resolver. Source loading and recursive
dependency discovery remain independent stages. Next: refine the netlist
lexer and pass mapped expression fragments into the expression parser.

## Boundaries

Keep the preprocessor independent of netlist AST, expression AST, circuit
models and numerical algorithms. Do not silently drop unsupported syntax.
A valid AST is not evidence that a circuit can be simulated.

See [Compilation environment](compiler-environment.md) for the public API, source graph and external definition provider contracts.

See [Revised compiler architecture](compiler-architecture.md) for the updated source, request and HIR boundaries.
