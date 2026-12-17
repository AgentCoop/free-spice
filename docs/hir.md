# Circuit definitions (high-level IR)

The HIR package describes the intended circuit before symbol resolution
and elaboration. It has no dependency on netlist AST, lexer, catalog, devices
or numerical solvers. Physical source metadata lives outside the HIR.

## Programmatic circuit

```go
root := &hir.Circuit{
    Name: "RC filter",
    Design: hir.Design{
        Scope: hir.Scope{
            Parameters: []parameter.Parameter{
                parameter.Number("BASE", 1000),
            },
        },
        Network: hir.Network{
            Devices: []device.Device{
                device.IndependentSource{
                    Header: device.Header{Name: "V1"},
                    Output: device.VoltageOutput,
                    Positive: reference.Net{Name: "IN"},
                    Negative: reference.Net{Name: "0"},
                    DC: value.Number(5),
                },
                device.Generic{
                    Header: device.Header{
                        Name: "R1",
                        Parameters: []parameter.Parameter{
                            {Name: "resistance", Value: value.Expression(
                                expression.Multiply(expression.Var("BASE"), expression.Const(2)),
                            )},
                        },
                    },
                    Type: device.Resistor,
                    Terminals: reference.Nets("IN", "OUT"),
                },
                device.Generic{
                    Header: device.Header{
                        Name: "C1",
                        Parameters: []parameter.Parameter{parameter.Number("capacitance", 100e-9)},
                    },
                    Type: device.Capacitor,
                    Terminals: reference.Nets("OUT", "0"),
                },
            },
        },
    },
}
program := &hir.Program{Circuit: *root}
spec := simulation.Specification{
    Analyses: []analysis.Analysis{
        analysis.Transient{
            OutputStep: value.Number(1e-6),
            StopTime: value.Number(10e-3),
        },
    },
}
prepared, err := compiler.New().Prepare(ctx, compiler.Request{Program: program})
```

Preparation validates declaration structure and copies input ownership. It does
not load source, evaluate expressions, bind models, elaborate or simulate.
Preparation.Program() returns a defensive copy of the structured program.
Imported source libraries must first be normalized into modules by the frontend.

## Representation and ownership

Scope contains typed slices of Parameters, Functions, Models and Subcircuits.
Network contains typed slices of Devices and Instances. Design combines Scope,
Network, local initial conditions and node-set hints; Circuit and Subcircuit
each own a Design.
Module owns only Scope, so root electrical components cannot be
represented in a module. Subcircuit.Parameters uses Parameter with optional Value defaults
(nil requires a caller argument); local
declarations live in Subcircuit.Design.Scope.Parameters. Instance.Arguments
holds overrides. Design.Clone implements deep copying. Module.Name is an optional
label. CheckIntegrity uses the structural walker and its containment bound.

Typed slices preserve declaration sequence within each category. The frontend
AST retains the original statement sequence; HIR does not retain a redundant
cross-category order index. Dialect-specific order-dependent semantics must
be normalized explicitly before relying on order-independent symbol binding.
Structural edits only need to maintain the affected collections and remap
their provenance paths when indices change.

Function.Arguments is an ordered slice of FunctionArgument declarations.
Each declares a Name; FunctionArguments("X", "K") is a convenience constructor.
Argument names and duplicates, dialect-specific case folding, call arity,
binding and evaluation are semantic responsibilities. Clones copy the argument slice
while sharing the immutable expression body.

The hir/reference package retains unresolved Net, Device, Branch, Model,
Subcircuit and Parameter names. Use canonical reference types directly. The name "0" denotes the circuit-wide ground reference; reference.Ground and Net.IsGround expose that convention. Dialect-specific ground aliases are a frontend concern.
Numeric values use SI units except explicitly documented temperatures and angles.
The value subpackage (pkg/compiler/hir/value) defines a sealed Value interface
implemented by concrete Number, Integer, Boolean, String, Complex, Expression
and Vector types. A nil interface is missing; Number(0), Integer(0),
Boolean(false) and String("") are valid literals. Expression wraps an immutable
source-independent handle from pkg/expression. NewVector validates and copies
ordered scalar elements; nested vectors are unsupported. Vector and expression
equality compare identity. Value validation rejects pointers and unsupported
embedded implementations; only validated concrete values may be shared by clones.
No source text, parsing or provenance is required. Function bodies use the same
representation. Frontend expression provenance is recorded separately by node identity; HIR
declarations use occurrence paths.

CheckIntegrity checks required payloads, concrete interface representations,
finite numeric literals, expression structure, device discriminators, required
references and waveform/coupling shape. It does not enforce declaration names,
duplicate symbols, terminal counts, schema compatibility or evaluated ranges.
Ordinary unresolved names, including invalid or duplicate declarations, can
remain in HIR for future semantic diagnostics. Missing required reference names
are still rejected at the boundary, rather than silently creating unnamed nets.
Walk guards recursive containment depth and unsafe device/waveform interface
dispatch, but does not recursively validate the program. Clone assumes an
integrity-checked input; catalog and compiler boundaries check before cloning.
Callers must not mutate supplied definitions while registration or preparation
is in progress.

Model.Parameters is now []Parameter; the old numeric map and separate
Expressions field were removed. model.Type and device.Kind are extensible strings.
Use model.Diode and other canonical kinds rather than dialect syntax.
Catalog registration retains case-insensitive duplicate-name checks.
Program contains a root circuit and ordered modules. Source normalization
now supports a strict initial subset; full dialect support and numerical implementations remain future work. No EmbeddedProvider is implemented.

See [Shared expressions](expression.md) for construction and ownership.

## Model formulations

Model.Type identifies the physical model family; Model.Formulation identifies
the mathematical formulation. Both are open-ended string types. For example:

```go
m := model.Model{
    Name: "MPOWER",
    Type: model.NMOS,
    Formulation: model.BSIM4Formulation,
}
```

Omitting Formulation leaves it at DefaultFormulation (the empty string).
Default selection, supported type/formulation combinations, version-specific
parameters and implementation availability will be resolved during semantic
compilation and native model selection. No numerical formulation is implemented
by declaring its identifier. The catalog preserves the formulation when copying
and resolving definitions. Model names remain the lookup identity.

## Predefined model types

The canonical model identifiers are declared in model/model.go as model.Type
constants, distinct from model.Formulation. They are not a closed enumeration or a list of implemented
numerical devices. All five original identifiers retain their values.

The initial coverage targets the .MODEL family table in the PSpice Reference
Manual (p. 51), the ngspice model table, plus selected LTspice and mixed-signal
extensions. The following dialect names are orientation only: no dialect
normalization or equation equivalence is implied. In particular VSWITCH and SW
have potentially different mathematical behavior. VDMOS polarity and model
variants remain for semantic normalization. TXL is a lossy-line variant, and
arbitrary XSPICE/Verilog-A/custom model families may use custom model.Type strings.

| Canonical identifier | Example source model code |
|---|---|
| `resistor` | RES / R |
| `capacitor` | CAP / C |
| `inductor` | IND / L |
| `diode` | D |
| `bjt.npn` | NPN |
| `bjt.pnp` | PNP |
| `bjt.lpnp` | LPNP |
| `jfet.n` | NJF |
| `jfet.p` | PJF |
| `mosfet.nmos` | NMOS |
| `mosfet.pmos` | PMOS |
| `mosfet.vdmos` | VDMOS |
| `mesfet.n` | GASFET / NMF |
| `mesfet.p` | PMF |
| `igbt.n` | NIGBT |
| `igbt.p` | PIGBT (LTspice) |
| `switch.voltage` | VSWITCH / SW |
| `switch.current` | ISWITCH / CSW |
| `magnetic.core` | CORE |
| `tline.lossy` | TRN / LTRA |
| `tline.distributed_rc` | URC |
| `tline.coupled` | CPL |
| `digital.input` | DINPUT |
| `digital.output` | DOUTPUT |
| `digital.gate` | UGATE |
| `digital.tristate` | UTGATE |
| `digital.edge_flipflop` | UEFF |
| `digital.gated_flipflop` | UGFF |
| `digital.delay` | UDLY |
| `digital.io` | UIO |
| `mixed.adc` | UADC |
| `mixed.dac` | UDAC |
| `mixed.analog_to_logic` | canonical extension |
| `mixed.logic_to_analog` | canonical extension |

References: [PSpice Reference Manual](https://rincon-mora.gatech.edu/spice/pspice.pdf#page=51),
[ngspice model types](https://nmg.gitlab.io/ngspice-manual/circuitdescription/modeldevicemodels.html),
[LTspice model types](https://ltwiki.org/files/LTspiceHelp.chm/html/DotModel.htm).

## Compilation unit

Program combines one Circuit and ordered Modules. Module bodies contain
reusable Parameter, Function, Model and Subcircuit declarations. Module
boundaries are preserved; symbol scope is not yet resolved.

## Predefined device kinds

device.Kind is an open-ended canonical identifier of an electrical primitive,
not a model formulation or netlist designator. The 67 predefined kinds in
`device/device.go` cover the main analog device families listed by the PSpice
and ngspice references, common digital primitives and selected extensions.
Arbitrary native code-model families may also use custom device.Kind strings.
The original eight identifiers remain unchanged.

### Passive components

`Resistor` (`resistor`), `Capacitor` (`capacitor`), `Inductor` (`inductor`).

### Semiconductor components

`Diode` (`diode`), `BJT` (`bjt`), `MOSFET` (`mosfet`), `JFET` (`jfet`), `MESFET` (`mesfet`), `IGBT` (`igbt`), `HEMT` (`hemt`), `Thyristor` (`thyristor`), `TRIAC` (`triac`), `Memristor` (`memristor`).

### Independent sources

`VoltageSource` (`voltage_source`), `CurrentSource` (`current_source`).

### Controlled sources

`VCVS` (`vcvs`), `VCCS` (`vccs`), `CCVS` (`ccvs`), `CCCS` (`cccs`).

### Behavioral sources

`BehavioralVoltageSource` (`behavioral_voltage`), `BehavioralCurrentSource` (`behavioral_current`).

### Switching components

`VoltageControlledSwitch` (`switch.voltage`), `CurrentControlledSwitch` (`switch.current`).

### Magnetic components and coupling

`MutualInductance` (`mutual_inductance`), `MagneticCore` (`magnetic.core`).

### Distributed components

`TransmissionLine` (`tline`), `LosslessTransmissionLine` (`tline.lossless`), `LossyTransmissionLine` (`tline.lossy`), `CoupledTransmissionLine` (`tline.coupled`), `TransmissionLineCoupling` (`tline.coupling`), `DistributedRC` (`tline.distributed_rc`).

### Digital primitives

`DigitalGate` (`digital.gate`), `DigitalTristateGate` (`digital.tristate`), `DigitalBuffer` (`digital.buffer`), `DigitalInverter` (`digital.inverter`), `DigitalEdgeFlipFlop` (`digital.edge_flipflop`), `DigitalGatedFlipFlop` (`digital.gated_flipflop`), `DigitalLatch` (`digital.latch`), `DigitalDelay` (`digital.delay`), `DigitalTransferGate` (`digital.transfer_gate`), `DigitalPullup` (`digital.pullup`), `DigitalPulldown` (`digital.pulldown`), `DigitalRAM` (`digital.ram`), `DigitalROM` (`digital.rom`), `DigitalPLA` (`digital.pla`), `DigitalStimulus` (`digital.stimulus`), `DigitalFileStimulus` (`digital.file_stimulus`), `DigitalLogicExpression` (`digital.logic_expression`), `DigitalPinToPinDelay` (`digital.pin_to_pin_delay`), `DigitalConstraintChecker` (`digital.constraint_checker`), `DigitalClock` (`digital.clock`), `DigitalMultiplexer` (`digital.multiplexer`), `DigitalDemultiplexer` (`digital.demultiplexer`), `DigitalCounter` (`digital.counter`), `DigitalRegister` (`digital.register`), `DigitalBusResolver` (`digital.bus_resolver`).

### Mixed-signal devices and interfaces

`DigitalInput` (`digital.input`), `DigitalOutput` (`digital.output`), `ADC` (`mixed.adc`), `DAC` (`mixed.dac`), `AnalogToLogic` (`mixed.analog_to_logic`), `LogicToAnalog` (`mixed.logic_to_analog`), `BidirectionalBridge` (`mixed.bidirectional_bridge`).

### Extensible native primitives

`AnalogCodeModel` (`code_model.analog`), `DigitalCodeModel` (`code_model.digital`), `MixedSignalCodeModel` (`code_model.mixed_signal`), `NumericalDevice` (`numerical_device`).


The device kind is independent of model type (e.g. MOSFET vs model.NMOS or
model.PMOS) and formulation (e.g. MOS1 vs BSIM4). Device schema validation
and model compatibility are future semantic-stage responsibilities. Gate
logic, source waveforms (DC, AC, PULSE, SIN, PWL), behavioral functions
(TABLE, LAPLACE, POLY) and technology-specific equation variants are not
separate device kinds. DigitalGate is the general gate family; the
buffer/inverter entries are explicit unary primitives. TransmissionLine
is a general family; specialized line kinds distinguish explicit line
interfaces and representations. A subcircuit call remains hir.Instance,
not device.Device. Coupling elements need device references, not fake nets.
MagneticCore identifies a modeled magnetic primitive; a CORE model attached
to mutual inductance does not itself instantiate a separate device.
model.DigitalIO is reusable I/O configuration, not a mandatory I/O device.
HEMT, thyristor, TRIAC, memristor and additional logic primitives are
canonical extensions, not claims of native PSpice support.

The HIR now supports control branch references and structured analog
configuration. Digital domains, timing/I/O model references and other
primitive-specific configurations remain future work. The enumeration is vocabulary only; it does not extend the
normalizer or numerical engine. The existing JFET normalizer now uses the
predefined JFET constant instead of constructing the same string manually.

References: [ngspice circuit elements](https://nmg.gitlab.io/ngspice-manual/circuitdescription/generalstructureandconventions/circuitelements_deviceinstances.html),
[PSpice Reference Guide](https://studylib.net/doc/18068975/pspice-reference-guide),
analog device summary and digital primitive sections.


## Occurrence paths and diagnostics

HIR contains no Origin fields or source location types. Path is a comparable
structural occurrence identifier within one ordered program snapshot:

    Circuit.Design.Network.Devices[2].Terminals[0]
    Modules[0].Scope.Subcircuits[1].Design.Network.Devices[3].Parameters[0].Value

Use CircuitPath.Design() or a subcircuit occurrence followed by Design()
to address its contents. Module scopes remain directly under their module
paths. Clone preserves paths. Reordering or inserting declarations can invalidate
them; paths are not global device or symbol IDs. ValidationError carries a
relative path for standalone checks, and a rooted path for hir.CheckIntegrity.
Core diagnostics use a HIR subject without physical source locations.

The frontend provenance.Table records exact spans at normalized occurrence
paths, and separate expression-node occurrences. Lookup retrieves an exact
location; Resolve falls back through ancestors; Enrich attaches source
locations to core diagnostics. Source snapshots are retained in locations.
Programs built directly need no provenance table. For library-only results
append modules in order and call AppendLibraries with the destination module
offset to rebase paths and retain source attribution. Metadata is mutable
during construction and must not be changed concurrently with readers.
Elaboration-to-HIR mapping remains future work.

## Independent simulation specifications

The simulation analysis subpackage (pkg/simulation/analysis) defines a sealed
Analysis interface with Kind, Validate and Clone methods. Specification.Analyses
is an ordered
slice of analysis.Analysis values. The supported concrete declarations are
analysis.OperatingPoint, analysis.AC, analysis.Transient, analysis.DC and
analysis.Noise. No generic
parameter slice, redundant kind field or Declaration conversion is needed.

```go
analyses := []analysis.Analysis{
    analysis.OperatingPoint{},
    analysis.AC{
        Sweep: analysis.FrequencySweep{
            Mode:           analysis.DecadeSweep,
            Points:         value.Number(100),
            StartFrequency: value.Number(10),
            StopFrequency:  value.Number(1e6),
        },
    },
    analysis.Transient{
        OutputStep: value.Number(1e-6),
        StopTime:   value.Number(10e-3),
    },
}
```

Analysis quantities use the sealed value.Numeric interface, implemented by
Number, Integer and Expression. Strings, booleans, complex constants and
vectors cannot be assigned directly to numeric fields. Numeric values are
already Value values; narrowing uses a type assertion and structural validation.
Parameter declarations continue to use general value.Value. The frontend still
normalizes only real literals and simple numerical expressions; additional
concrete types are available to programmatic callers pending schema-aware
normalization.

FrequencySweep is shared by AC and Noise. LIN, DEC and OCT map
case-insensitively to typed SweepMode values. Points is the total count for
LIN or the count per decade/octave for DEC/OCT. Transient StartTime and
MaxStep are optional Numeric interfaces; nil means omitted, distinct from an
explicit zero. Clone copies the interface values and shares immutable expression
handles. Numerical range checks, integer counts and evaluation remain future
semantic work. DC supports ordered nested linear sweeps over a source,
parameter or temperature. Noise specifies differential output nodes, an input
source and frequency sweep. Transient.UseInitialConditions represents UIC.
DC, Noise and UIC are not yet normalized from netlists or executed.

Use concrete values rather than pointers. analysis.Validate checks the concrete
type before dispatching, including rejecting nil and typed-nil pointers.
analysis.Clone expects validated declarations. HIR and simulation declarations share validation.ValidationError and validation.Path;
Specification.Validate prefixes relative errors with analysis, Conditions or Solver paths.
The frontend prefixes simulation errors with Simulation. Provenance remains external. Examples:
Simulation.Analyses[0].Sweep.Mode, Simulation.Analyses[0].Sweep.StopFrequency,
Simulation.Analyses[1].StopTime. String values remain available for genuinely
textual parameters, not analysis options.


## Polymorphic device declarations

Native device declarations live in pkg/compiler/hir/device; shared named
values live in pkg/compiler/hir/parameter. The device package depends on
parameter, reference, validation, value, waveform and expression, never on
root HIR. Model definitions live in hir/model and are owned by Scope;
devices refer to them through reference.Model. Shared named values live in
hir/parameter. All callers use canonical subpackage types directly. Root HIR
retains only the hierarchy and formal port declarations.


Network.Devices is an ordered slice of the sealed device.Device interface, whose
methods are Kind, DeviceName, DeviceParameters and Clone. Use concrete values
rather than pointers. device.Walk and device.Clone dispatch only to supported
concrete types. hir.CheckIntegrity checks device-specific invariants centrally.

device.Header contains the common name and instance parameters. device.Generic
represents schema-driven passive, semiconductor and custom devices using Type,
ordered Terminals and an optional Model. CheckIntegrity rejects generic
declarations of kinds that have a dedicated structural representation.

IndependentSource declares output polarity, DC/AC excitation and a waveform.
VoltageControlledSource and CurrentControlledSource distinguish node-pair
control from branch-current control without mutually exclusive pointers.
BehavioralSource contains an unevaluated expression. InductorCoupling owns
inductor references and a coupling coefficient, without electrical terminals.
VoltageSwitch and CurrentSwitch contain their required control references,
optional model references and requested initial state.

The source output enum determines the canonical device kind. Other specialized
devices have fixed kinds. Device schemas still determine valid parameter names,
model compatibility, numerical ranges and defaults. Electrical references
remain unresolved. The concrete families describe declarations, not numerical
device implementations.

The frontend stores simple DC sources in IndependentSource.DC and their nodes
in Positive and Negative. Their provenance uses Devices[i].DC, Positive and
Negative rather than configuration fields or indexed terminals. device.Generic
retains indexed terminal paths. Header fields are promoted, so names and
parameter paths remain unchanged.

The hir/waveform package provides Pulse, Sine, Exponential and PWL. Use
concrete waveform values rather than pointers. Optional numeric fields are
nil when unspecified, not zero. PWL preserves point sequence and may contain
symbolic quantities; evaluation, ordering constraints and interpolation belong
to later stages. Device and waveform cloning copies owned slices and pointers.

Design.InitialConditions and Design.NodeSets contain separate node-voltage
requests and operating-point guesses. Device initial conditions can remain
named parameters subject to the device schema. Simulation settings are separate from Program: simulation.Specification owns
Analyses, Conditions (physical temperature) and Solver (requested tolerances,
minimum conductance and integration method). No solver is implemented.

hir.Walk visits declaration containers and occurrences without a validation prepass
with their paths in deterministic category order, including nested designs,
specialized device declarations and their structural dependencies. Device traversal
is delegated to device.Walk. simulation.Walk independently visits specification
and analysis declarations. Each visitor borrows values and must
not mutate reachable data. It does not expand instances, bind symbols or walk
expression nodes; use expression.Walk for immutable expression trees.

Programmatic construction supports the new representations now. The netlist
frontend still recognizes only its previous supported subset, with simple DC
sources represented by IndependentSource and formal defaults represented by Parameter.Value.
Full expression parsing, waveform and control-source normalization, initial
condition and options normalization, and analysis execution are pending.
Frontend.Result.Simulation holds normalized OP, AC and TRAN requests separately
from Program. SourcePreparation.Simulation is an independent validated clone.
Unsupported directives still produce errors; no settings are silently dropped.


## Device inspection and expression occurrence traversal

DeviceParameters returns a detached parameter slice. ConnectedDevice is an
optional capability exposing Connections: ordered net references with relative
occurrence paths and known roles. Generic terminal roles are empty until
resolved by a schema. Inductor coupling has no direct net attachment;
branch-current controls are references rather than connections.

Walk visits all numeric and expression fields as well as declaration containers.
Missing required payloads are visited as nil, while absent optional fields are skipped. hir.WalkExpressions visits every expression root with its field
path, including scope/model/device parameters, vector elements, function
bodies, instance arguments, source excitation, waveform timing and samples,
controlled-source gain, behavioral expressions, magnetic coupling coefficients,
initial conditions and node sets. Shared expression identity does not collapse
distinct declaration occurrences. Vector expression paths use Value.Elements[i].
A nil optional field has no expression occurrence. Device and waveform
packages also expose their own WalkExpressions helpers. These APIs visit
expression roots, not every child node; use expression.Child or
expression.Walk for tree/DAG inspection. Binding is still a semantic-stage
responsibility.
