// Package model defines reusable, unevaluated device model declarations.
package model

import "free-spice/pkg/compiler/hir/parameter"

// Model describes a reusable device model, not an electrical instance.
// Devices reference models by name; model selection and parameter resolution
// are performed during semantic compilation.
type Model struct {
	// Name identifies the model within its declaring scope. Devices may
	// refer to this name through reference.Model.
	Name string

	// Type identifies the physical model family and, where applicable,
	// its polarity or category independently of netlist syntax.
	Type Type

	// Formulation optionally selects a mathematical model variant within
	// the model family. DefaultFormulation defers selection to compilation.
	Formulation Formulation

	// Parameters contains named model-level values and expressions
	// defining the characteristics of the reusable device model.
	//
	// Supported parameters, defaults and possible device-level
	// overrides are determined by the selected model formulation
	// and device schema during semantic compilation.
	Parameters []parameter.Parameter
}

// Type identifies a device model family independently of dialect syntax.
// The predefined identifiers cover common analog, digital and mixed-signal
// model families. The type is open-ended for custom native implementations.
// Declaration of an identifier does not imply simulator support.
type Type string

const (
	// Passive components.
	Resistor  Type = "resistor"
	Capacitor Type = "capacitor"
	Inductor  Type = "inductor"

	// Semiconductor diodes.
	Diode Type = "diode"

	// Bipolar junction transistors.
	NPN  Type = "bjt.npn"
	PNP  Type = "bjt.pnp"
	LPNP Type = "bjt.lpnp"

	// Junction field-effect transistors.
	NJFET Type = "jfet.n"
	PJFET Type = "jfet.p"

	// Metal-oxide-semiconductor field-effect transistors.
	NMOS  Type = "mosfet.nmos"
	PMOS  Type = "mosfet.pmos"
	VDMOS Type = "mosfet.vdmos"

	// Metal-semiconductor field-effect transistors.
	NMESFET Type = "mesfet.n"
	PMESFET Type = "mesfet.p"

	// Insulated-gate bipolar transistors.
	NIGBT Type = "igbt.n"
	PIGBT Type = "igbt.p"

	// Controlled switches.
	VoltageSwitch Type = "switch.voltage"
	CurrentSwitch Type = "switch.current"

	// Magnetic components.
	MagneticCore Type = "magnetic.core"

	// Distributed and transmission-line components.
	LossyLine     Type = "tline.lossy"
	DistributedRC Type = "tline.distributed_rc"
	CoupledLine   Type = "tline.coupled"

	// Digital timing and interface models.
	DigitalInput         Type = "digital.input"
	DigitalOutput        Type = "digital.output"
	DigitalGate          Type = "digital.gate"
	DigitalTristate      Type = "digital.tristate"
	DigitalEdgeFlipFlop  Type = "digital.edge_flipflop"
	DigitalGatedFlipFlop Type = "digital.gated_flipflop"
	DigitalDelay         Type = "digital.delay"
	DigitalIO            Type = "digital.io"

	// Mixed-signal models.
	ADC           Type = "mixed.adc"
	DAC           Type = "mixed.dac"
	AnalogToLogic Type = "mixed.analog_to_logic"
	LogicToAnalog Type = "mixed.logic_to_analog"
)

// Formulation identifies the mathematical formulation of a device model.
// It is open-ended for custom native implementations. A formulation identifier
// does not imply that a numerical implementation is available.
type Formulation string

const (
	// DefaultFormulation leaves formulation selection to semantic compilation
	// and the native model registry. It does not identify a particular algorithm.
	DefaultFormulation Formulation = ""

	// Diode formulations.
	ShockleyFormulation Formulation = "shockley"

	// Bipolar transistor formulations.
	EbersMollFormulation  Formulation = "ebers_moll"
	GummelPoonFormulation Formulation = "gummel_poon"
	VBICFormulation       Formulation = "vbic"
	HICUMFormulation      Formulation = "hicum"

	// MOSFET formulations.
	MOS1Formulation    Formulation = "mos1"
	MOS2Formulation    Formulation = "mos2"
	MOS3Formulation    Formulation = "mos3"
	BSIM1Formulation   Formulation = "bsim1"
	BSIM2Formulation   Formulation = "bsim2"
	BSIM3Formulation   Formulation = "bsim3"
	BSIM4Formulation   Formulation = "bsim4"
	BSIMSOIFormulation Formulation = "bsimsoi"
	BSIMCMGFormulation Formulation = "bsimcmg"
	EKVFormulation     Formulation = "ekv"
	HiSIMFormulation   Formulation = "hisim"
)
