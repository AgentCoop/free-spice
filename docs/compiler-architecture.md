# Revised compiler architecture

SPICE source and programmatic input converge on hir.Program. The core
compiler has no direct or transitive dependency on frontend, source loading,
catalog providers or source graphs.

| Component | Responsibility |
|---|---|
| frontend.Environment | Reusable loaders, source libraries, preprocessing policies |
| frontend.Request | Root path or source snapshot, per-run source libraries |
| frontend.Prepare | Source graph and contextual AST inspection |
| frontend.Parse | Graph preparation and strict subset AST normalization |
| frontend.ParseLibraries | Library-only normalization |
| frontend/source | Snapshots, mapped fragments and source manager |
| frontend/resolver | Textual includes and separate source library roots |
| frontend/netlist | Lexical and syntax analysis |
| frontend/expr | Expression syntax and full parser reserved |
| frontend/normalize | AST to high-level definitions for supported syntax |
| frontend/provenance | Optional HIR occurrence and expression attribution |
| frontend/diagnostic | Source-enriched diagnostics |
| pkg/diagnostic | Source-independent diagnostics and HIR subjects |
| pkg/expression | Immutable source-independent mathematical nodes |
| hir/value | Immutable number, string and expression values |
| hir.Program | Root electrical circuit and ordered external modules |
| catalog | Explicit external provider lookup and module acquisition |
| compiler.Request | Program plus parameter overrides |
| compiler.Prepare | Structural validation and owned input snapshot |
| semantic | Future scopes and symbol binding |
| elaborate | Future instantiation, parameter evaluation and IR lowering |
| topology | Future unknown allocation and stamp compilation |
| pkg/spice | High-level source-to-core orchestration |

## Input workflows

```go
env, err := frontend.NewEnvironment(
    frontend.WithFilesystem(os.DirFS("/project")),
)
parsed, err := env.Parse(ctx, frontend.Request{Path: "main.cir"})
// Handle errors and diagnostics before using parsed.Program.
prepared, err := compiler.New().Prepare(ctx, compiler.Request{
    Program: parsed.Program,
})
```

A programmatically constructed hir.Program uses exactly the same core
Prepare API. Program.Modules keeps each imported library or programmatic
collection separate rather than flattening their declarations. Module names
do not establish namespaces automatically. The future semantic stage will
define visibility, precedence and duplicate handling. Modules contain reusable
parameters, functions, models and subcircuits, not root electrical instances.
Catalog.ResolveModule retrieves explicitly requested declarations into modules.
The core compiler will not load missing declarations on demand.

SourcePreparation in pkg/spice orchestrates source parsing and optional
additional modules before invoking compiler.Prepare. Frontend diagnostics,
source graph and unified declaration/expression provenance remain outside the compiler.

## Source expansion and provenance

A managed source is preprocessed once per preparation. Textual includes are
expanded at logical-statement boundaries before final syntax parsing; they may
open or close surrounding subcircuits. An include-only unit has Prepared but
no Document. Root and whole-file library imports have contextual Documents.
Repeated include occurrences expand again. Dependency edges record traversal
occurrences. Graph.Libraries lists explicitly supplied library roots; in-deck
library directives remain in the containing AST and are represented by graph
edges. In-deck .LIB is currently rejected by normalization until visibility
rules can be represented faithfully.

source.Fragment retains normalized text and an immutable segment map.
Fragment.Slice preserves provenance, including synthetic continuation spaces.
Tokens and netlist expressions retain mapped fragments in memory; JSON
inspection exposes text and enclosing physical span only. Each fragment maps
to one physical source; expanded streams retain separate fragments for each
source. Physical location types belong to frontend/source. HIR declarations
contain no origins or physical spans. The frontend stores optional source
attribution in frontend/provenance.Table, keyed by validation.Path and immutable
expression handles. Structural validation errors carry source-independent paths.

## Normalization scope

The initial normalizer accepts R/C/L with one value, simple DC V/I sources,
D/M/J with a single model reference, X instances, .PARAM, .SUBCKT, a limited
set of .MODEL families with simple name=value assignments, .GLOBAL, .TITLE,
.OP, .TRAN (without UIC), .AC, and .END. Values support numeric literals and
single braced symbols/numbers. Explicit source library roots remain separate.
Unsupported syntax, model LEVEL/VERSION selection, general arithmetic,
behavioral/waveform sources, in-deck .LIB and other directives produce errors
instead of silent omission. The full expression lexer/parser and comprehensive
dialect normalization remain pending. Syntax inspection is more permissive.

Core preparation is not numerical compilation: no symbol binding, parameter
evaluation, semantic options, device registry or topology compilation exists.
Compiler environment/options will be introduced when a consuming stage requires
them. No EmbeddedProvider is implemented.

The simulation/analysis package owns polymorphic analysis declarations and reusable
frequency sweeps. It depends on leaf HIR value, reference and validation
packages, not on the parent HIR or numerical analysis packages.

HIR uses typed Scope and Network collections instead of heterogeneous Body
slices. Circuit and Subcircuit share a named Design field containing Scope
and Network; Module retains only Scope. Cloning is implemented by Design. Structural integrity is checked at input
boundaries through hir.CheckIntegrity, reusing the declaration walker. Design paths include the explicit Design
field, while circuit metadata and subcircuit ports/formals remain on their
respective owners. Typed slices preserve within-category sequence. Original
cross-category statement order stays in the frontend AST, not HIR. Any
dialect-specific order-dependent semantics must be represented explicitly
during normalization or semantic binding. Paths refer directly to typed
collection occurrences.

Program contains only Circuit and Modules. Analysis declarations belong to
simulation.Specification, alongside operating conditions and solver options.
Frontend.Result carries the two independent outputs. Core preparation accepts
only the circuit program; SourcePreparation.Simulation retains a detached
specification. Analysis provenance uses Simulation.Analyses[0].StopTime;
specification validation paths are relative to the specification.


Shared hir/validation and hir/reference packages support independent HIR
subpackages. hir/device owns polymorphic native device declarations, including
device.Generic and specialized source, coupling and switch families. Shared
parameters live in hir/parameter; models live in hir/model. Canonical subpackage types are used directly.
Device declarations depend only on leaf packages, never on root HIR;
hir/waveform represents unevaluated source waveforms. The expression package
supports unresolved voltage/current and simulation-context nodes independently
of HIR. Design owns local initial conditions and node-set hints. The simulation
package owns conditions, solver options and analysis declarations (OP, AC,
transient, DC, noise). Subcircuit formal defaults use Parameter.Value; nil requires a caller argument. Walk visits HIR
declarations by structural occurrence. These are representation features,
not a semantic analyzer or numerical implementation. Full normalization of
the new structures remains future work.

Device inspection exposes parameters and ordered connections. HIR expression
traversal enumerates field occurrences across all currently represented declarations.
Hierarchical reference resolution and device/model schemas remain semantic work.


HIR declarations do not expose per-object Validate methods. CheckIntegrity
checks representation invariants at frontend, compiler and catalog admission
boundaries. Traversal does not repeat those checks; it retains only guards
needed for safe traversal. Declaration names, duplicates, binding, schema
compatibility and evaluated constraints are deferred to semantic compilation.
Catalog Query identifies the key; registration and external provider admission
check definition payloads, and cloning owned catalog entries does not revalidate
them. No semantic compiler has been introduced by this refactor.
