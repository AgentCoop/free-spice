# Source environment and definition acquisition

The core compiler accepts a structured hir.Program only. Source
acquisition and external provider lookup are separate operations.

## Source input

```go
env, err := frontend.NewEnvironment(
    frontend.WithFilesystem(os.DirFS("/project")),
    frontend.WithLibraryFile("models/diodes.lib"),
    frontend.WithDialect(pspice.New()),
)
// Handle err.
parsed, err := env.Parse(ctx, frontend.Request{Path: "main.cir"})
// Handle err and parsed.Diagnostics.HasErrors().
prepared, err := compiler.New().Prepare(ctx, compiler.Request{
    Program: parsed.Program,
})
```

WithSourceLoader accepts custom, memory or filesystem loaders. WithFilesystem
accepts io/fs, including embed.FS. Paths are relative to the configured FS
root and nested requests resolve relative to their containing file.
FSLoader rejects absolute and lexically escaping paths; os.DirFS does not
prevent symlink escapes, so use a confined filesystem for untrusted input.
There is no implicit filesystem access when no loader is configured.
WithLibrarySource adds a named immutable source directly. WithDialect selects
preprocessing policy; explicit resolution options override its default.

PrepareFile, PrepareSource and Prepare return source graphs for syntax
inspection. Parse additionally normalizes a supported subset into Program.
ParseLibraries normalizes separate library roots into Modules without a dummy
electrical root. A source or normalization error prevents a Program or library
module list from being returned; the graph and diagnostics remain available.

## External definitions

```go
registry := catalog.NewRegistry()
err := registry.Register(catalog.Definition{Model: &model.Model{
    Name: "CUSTOM_DIODE",
    Type: model.Diode,
    Parameters: []parameter.Parameter{
        parameter.Number("IS", 2.5e-9),
    },
}})
// Handle err.
module, err := catalog.ResolveModule(ctx, "custom", []catalog.Query{
    {Kind: catalog.ModelKind, Name: "CUSTOM_DIODE"},
}, registry)
// Handle err.
parsed.Program.Modules = append(parsed.Program.Modules, module)
```

Providers are explicitly ordered and must return catalog.ErrNotFound
(possibly wrapped) to allow fallback. Other errors propagate. Model and
subcircuit catalog namespaces remain separate. ResolveModule retrieves only
explicitly requested definitions; it does not discover transitive symbol
dependencies. Program modules can also be constructed directly. The core
compiler does not access providers or source loaders; semantic visibility,
binding and parameter override application remain future work.

## Source graphs

Each source preparation owns a source manager, a graph of parsed units and
a list of dependency occurrences. Source IDs are session-local; source
positions include them when registered. Keep the corresponding graphs and
provenance tables when composing programs from multiple source sessions.
Table.AppendLibraries rebases module paths and retains immutable source
snapshots, so equal session-local IDs do not identify the wrong source.
IDs alone are not global declaration identities. A changed canonical source
during the same preparation is rejected. Repeated textual includes retain
their edges and expand again, sharing the preprocessed snapshot. Include-only
units have no independent AST.

The resolver supports .INCLUDE/.INC and initial whole-file .LIB inspection.
It detects active dependency cycles, missing sources and excessive depth.
Textual includes are spliced at logical-statement boundaries and can cross
subcircuit syntax boundaries. .LIB section selection, cross-file physical
continuations and library visibility remain unsupported. The strict normalizer
rejects in-deck .LIB directives rather than flattening their scopes.
Additional explicit library roots are normalized as separate Modules. Root
parse options are not applied to dependent library files.

The existing netlist.ParseFile and CLI parse remain single-file syntax
inspection APIs. No numerical compilation or simulation is available yet.
No dedicated EmbeddedProvider is included or planned; use explicit library
sources or custom providers as needed.

See [compiler architecture](compiler-architecture.md) and
[circuit definitions](hir.md).
