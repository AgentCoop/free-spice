# Simulation specification

The circuit compiler accepts a source-independent hir.Program containing Circuit
and Modules. Simulation requests are not part of that compilation input.

Package simulation defines Specification with three independent concerns:

- Analyses: ordered declarations from pkg/simulation/analysis (OP, AC, transient,
  DC and noise). These are not numerical implementations in pkg/analysis.
- Conditions: OperatingConditions, currently an optional temperature in Celsius.
- Solver: SolverOptions, including optional tolerances, minimum conductance and
  integration method. Nil and an empty method leave defaults unspecified.

All numeric declarations may be unevaluated value.Numeric expressions. Validate
checks structural correctness only. Symbol binding, numerical range checks,
dialect defaults and effective run preparation are future work. Clone copies
mutable analysis data while sharing immutable numeric expressions. Walk visits
the specification independently of hir.Walk.

The frontend returns Program and Simulation in frontend.Result. Existing OP, AC
and TRAN normalization is preserved, including analysis order and expression
provenance. SourcePreparation.Simulation is a detached snapshot of these
requests. The core compiler neither imports nor stores simulation settings.

Specification validation and walking use relative paths such as
Analyses[0].StopTime, Conditions.Temperature and Solver.Method. Frontend
provenance prefixes these paths with Simulation; simulation.AnalysisPath
constructs an analysis provenance path.

Circuit-local initial conditions, node-set hints and source waveforms remain
part of HIR. Parameter overrides remain compiler.Request parameters until a
run-preparation API exists. Temperature and parameter changes may eventually
require re-evaluation of dependent circuit coefficients or elaboration.

The separation does not implement a numerical simulator or additional netlist
syntax. In particular .OPTIONS, .TEMP, DC/Noise normalization and UIC still
require frontend implementation; unsupported statements fail explicitly.
