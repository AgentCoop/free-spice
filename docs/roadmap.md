# Roadmap

The initial single-file netlist frontend is implemented. Semantic elaboration, full dialect support and numerical simulation remain unimplemented.

1. Dense MNA, DC operating point, resistor and independent sources; voltage-divider analytical test.
2. Capacitors, inductors, backward Euler, trapezoidal integration, adaptive stepping; RC/RLC tests.
3. Newton iteration, semiconductor models, junction limiting, source/GMIN stepping, BDF2.
4. Netlist parser, subcircuit elaboration, parameter scoping, model and library resolution.
5. PSpice behavioral expressions, derivatives, tables, switches, controlled sources and breakpoints.
6. Laplace, delays, mixed-signal scheduling, transactional state, manufacturer model verification.
7. Sparse LU, profiling, structured diagnostics, parameter sweeps and statistical analysis.
8. Optional gRPC service, waveform viewer, KiCad integration and schematic frontend.

Validate against analytical solutions first, then independent simulator reference runs. Do not equate successful parsing with compatibility.
