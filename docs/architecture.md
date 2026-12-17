# Architecture

## Goals and boundaries

Build an independent PSpice-first engine. The simulation kernel is independent of netlist syntax, UI, transport, and file formats. Unencrypted manufacturer models are a target, not a current capability. Encrypted models and schematic editing are outside the initial scope.

## Data flow

```mermaid
flowchart TD
    CLI --> API
    Server --> API
    API --> Frontend[Netlist and dialect frontend]
    Frontend --> Compiler[Circuit elaboration and topology compiler]
    Compiler --> Circuit[Immutable compiled circuit]
    Circuit --> Session[Per-run simulation session]
    Session --> Analysis[Analysis]
    Analysis --> Assembly[DAE assembly]
    Assembly --> Device[Device models and behavioral expressions]
    Analysis --> Numeric[Numerical algorithms]
    Session <--> Digital[Event scheduler]
    Analysis --> Waveform[Waveform sinks and diagnostics]
```

## Mathematical kernel

Use modified nodal analysis in a differential-algebraic form:

    F(x,t) + dQ(x,t)/dt = B(t)

Device models declare unknowns and nonzero matrix entries, then evaluate F, Q, B and their derivatives. Unknowns include node voltages, branch currents and internal model states. The ground node is not an unknown.

DC solves F-B=0. Transient analysis discretizes Q with implicit integration; AC linearizes around the operating point to obtain JF+j*w*JQ. Keep nonlinear iteration, integration, and linear factorization separable.

## Dependency and state rules

- numeric packages must never import circuit, device, dialect or simulation packages.
- Netlist AST retains source locations; dialect lowering preserves language semantics.
- circuit definitions are editable; compiled topology and stamp handles are immutable after compilation.
- Device setup and sparsity declaration happen before numerical iteration; no string lookups in hot loops.
- Device instance configuration is immutable during a run. Mutable device history and solver scratch belong to a session.
- Device contracts must not import simulation or analysis; use small context types owned by the lower layer.
- Keep parameter binding explicit; topology-changing sweeps require recompilation.
- Trial steps stage history, device state, events and random state; only accepted steps commit.
- Digital scheduling uses stable ordering and analog threshold localization with rollback.
- Expression VM uses typed operations and derivative evaluation; discontinuities need event-aware convergence.
- Sparse LU separates symbolic analysis from numeric factorization; use a dense reference first, optionally KLU through CGO later.
- Use float64 SI units (including seconds) in the numerical core; time.Duration is not sufficient for sub-nanosecond steps.
- Parallelize independent sessions first. Avoid per-device goroutines until profiling justifies batched evaluation.
- Publish accepted samples via streaming sinks; preserve diagnostic hierarchy and source locations.
- Do not silently ignore unsupported netlist constructs.

## Compiler organization

The frontend subtree owns source acquisition, preprocessing, numeric literals,
netlist and expression syntax, dialect policies and initial normalization.
The core compiler consumes only a hir.Program and parameter overrides.
Programmatic construction bypasses parsing but not semantic binding or
elaboration. Physical source locations live in frontend/source; mathematical
nodes live in pkg/expression. The core compiler has no dependency on frontend
packages or providers. The sibling compilation stages (semantic, elaborate,
topology) will produce numerical circuit IR and compiled topology.
pkg/spice orchestrates source acquisition and structured preparation.
Runtime behavioral bytecode remains in pkg/behavior.

## Directory guide

| Package | Responsibility |
|---|---|
| `pkg/spice` | Public embedding API, configuration, and simulation entry points. |
| `pkg/compiler/frontend/netlist` | Source documents, diagnostics, and netlist parsing facade. |
| `pkg/compiler/frontend/preprocessor` | Configurable logical-line normalization and segment-based source maps; library expansion is separate. |
| `pkg/compiler/frontend/netlist/lexer` | Netlist tokenization and source spans. |
| `pkg/compiler/frontend/netlist/parser` | Netlist grammar and directive parsing. |
| `pkg/compiler/frontend/netlist/ast` | Source-level syntax tree and directive nodes. |
| `pkg/compiler/frontend/dialect` | Dialect selection and semantic policy contracts. |
| `pkg/compiler/frontend/dialect/pspice` | PSpice syntax and behavioral semantics. |
| `pkg/compiler/frontend/dialect/spice3` | SPICE3 syntax and semantics. |
| `pkg/compiler/frontend/dialect/ltspice` | LTspice-specific syntax and semantics. |
| `pkg/circuit` | Circuit definitions, compiled topology, symbols, and unknowns. |
| `pkg/device` | Device contracts and model registration. |
| `pkg/device/passive` | Resistors, capacitors, inductors, and coupling. |
| `pkg/device/semiconductor` | Diodes, BJTs, JFETs, and MOSFET models. |
| `pkg/device/source` | Independent and controlled voltage and current sources. |
| `pkg/device/behavioral` | Behavioral devices contributing equations to the DAE. |
| `pkg/device/switching` | Voltage- and current-controlled switches. |
| `pkg/device/digital` | Digital primitives and analog/digital bridges. |
| `pkg/behavior` | Behavioral expression compilation and evaluation facade. |
| `pkg/compiler/frontend/expr/lexer` | Behavioral expression tokenization. |
| `pkg/compiler/frontend/expr/parser` | Expression parsing and precedence. |
| `pkg/expression` | Source-independent immutable mathematical expression tree and traversal. |
| `pkg/behavior/compiler` | Expression lowering and bytecode generation. |
| `pkg/behavior/bytecode` | Instruction definitions and compiled programs. |
| `pkg/behavior/vm` | Allocation-conscious expression execution. |
| `pkg/behavior/functions` | Dialect-aware expression functions. |
| `pkg/behavior/autodiff` | Expression-specific derivative evaluation. |
| `pkg/behavior/table` | Piecewise interpolation and table semantics. |
| `pkg/behavior/laplace` | Transfer functions and state-space realizations. |
| `pkg/behavior/delay` | Delay and history-based behavioral operators. |
| `pkg/simulation` | Simulation sessions, orchestration, and options. |
| `pkg/analysis` | Analysis contracts and shared configuration. |
| `pkg/analysis/op` | DC operating point. |
| `pkg/analysis/dc` | DC sweeps. |
| `pkg/analysis/ac` | Small-signal AC analysis. |
| `pkg/analysis/transient` | Transient DAE analysis. |
| `pkg/analysis/noise` | Small-signal noise analysis. |
| `pkg/analysis/tf` | Small-signal transfer function analysis. |
| `pkg/analysis/fourier` | Fourier postprocessing. |
| `pkg/analysis/sweep` | Parameter sweeps. |
| `pkg/analysis/montecarlo` | Statistical circuit analysis. |
| `pkg/analysis/sensitivity` | Sensitivity analysis. |
| `pkg/numeric` | Electronics-independent numerical primitives. |
| `pkg/numeric/matrix` | Matrix contracts and shared types. |
| `pkg/numeric/matrix/dense` | Dense matrix storage. |
| `pkg/numeric/matrix/sparse` | Sparse patterns and matrix contracts. |
| `pkg/numeric/matrix/sparse/coo` | Coordinate sparse storage. |
| `pkg/numeric/matrix/sparse/csr` | Compressed sparse row storage. |
| `pkg/numeric/matrix/sparse/csc` | Compressed sparse column storage. |
| `pkg/numeric/linear` | Linear solver contracts. |
| `pkg/numeric/linear/lu` | Dense reference and native sparse LU backends. |
| `pkg/numeric/linear/klu` | Optional SuiteSparse KLU backend. |
| `pkg/numeric/linear/ordering` | Sparse ordering and symbolic analysis. |
| `pkg/numeric/nonlinear` | Nonlinear solver contracts and tolerances. |
| `pkg/numeric/nonlinear/newton` | Newton iterations and convergence tests. |
| `pkg/numeric/nonlinear/linesearch` | Damping and line search. |
| `pkg/numeric/nonlinear/continuation` | Generic homotopy and continuation algorithms. |
| `pkg/numeric/integration` | Time integration contracts and error control. |
| `pkg/numeric/integration/backwardeuler` | First-order implicit integration. |
| `pkg/numeric/integration/trapezoidal` | Second-order trapezoidal integration. |
| `pkg/numeric/integration/bdf` | Backward differentiation formulas. |
| `pkg/numeric/autodiff` | Reusable automatic differentiation primitives. |
| `pkg/numeric/interpolation` | General interpolation algorithms. |
| `pkg/numeric/roots` | Root finding and event localization. |
| `pkg/digital` | Logic values, event scheduling, and digital simulation. |
| `pkg/digital/event` | Deterministic event queue and cancellation. |
| `pkg/digital/logic` | Logic states and resolution. |
| `pkg/waveform` | Waveform data and streaming sink contracts. |
| `pkg/waveform/csv` | CSV waveform export. |
| `pkg/waveform/raw` | SPICE RAW waveform formats. |
| `pkg/diagnostic` | Source-independent structured diagnostics and subjects. |
| `pkg/compiler` | Public compiler environment and frontend preparation API. |
| `pkg/compiler/semantic` | Symbol resolution, scopes and validation (reserved). |
| `pkg/compiler/elaborate` | Hierarchy expansion, parameter binding and circuit IR lowering (reserved). |
| `pkg/compiler/topology` | Numerical unknowns, sparsity and stamp binding (reserved). |
| `pkg/compiler/frontend` | Language-processing namespace. |
| `pkg/compiler/frontend/source` | Physical source locations, managed snapshots and loaders. |
| `pkg/compiler/frontend/resolver` | Textual include expansion, separate library imports and dependency graph. |
| `pkg/compiler/hir` | Source-independent normalized declarations. |
| `pkg/compiler/frontend/netlist/token` | Mapped field tokens independent of lexer. |
| `pkg/compiler/catalog` | External model definitions and on-demand providers. |
| `pkg/compiler/frontend/literal` | Shared SPICE numeric literal conversion. |
| `pkg/compiler/frontend/expr` | Frontend expression syntax; parsing reserved. |
| `pkg/compiler/frontend/expr/evaluator` | Constant expression evaluation (reserved). |
| `internal/assembly` | Residual and Jacobian assembly with precomputed stamps. |
| `internal/runtime` | Per-session state, history, and transactional stepping. |
| `internal/cli` | Command-line argument handling. |
| `internal/server` | Future remote simulation service implementation. |

See [Revised compiler architecture](compiler-architecture.md).

See [Circuit definitions](hir.md) for the public high-level IR.
