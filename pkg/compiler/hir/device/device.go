// Package device defines unevaluated native device declarations.
package device

import (
	"fmt"
	"free-spice/pkg/compiler/hir/parameter"
)

// Device is the closed family of native device declarations. Use concrete
// values, not pointers. Numerical implementations belong outside HIR.
type Device interface {
	Kind() Kind
	DeviceName() string
	DeviceParameters() []parameter.Parameter
	Clone() Device
	device()
}

// checkType prevents invoking methods on unsupported or typed-nil values.
func checkType(d Device) error {
	switch d.(type) {
	case Generic, IndependentSource, VoltageControlledSource, CurrentControlledSource, BehavioralSource, InductorCoupling, VoltageSwitch, CurrentSwitch:
		return nil
	default:
		return fmt.Errorf("invalid device declaration %T; use concrete device values", d)
	}
}

// Clone copies a validated device without sharing owned mutable data.
func Clone(d Device) Device {
	switch v := d.(type) {
	case Generic, IndependentSource, VoltageControlledSource, CurrentControlledSource, BehavioralSource, InductorCoupling, VoltageSwitch, CurrentSwitch:
		return v.Clone()
	default:
		panic("invalid device declaration; validate before cloning")
	}
}

// Kind identifies the electrical component family independently of
// netlist syntax and model formulation. The predefined kinds are not an
// exhaustive list of native implementations; custom kinds are permitted.
// Declaring a kind does not imply parser, schema or solver support.
type Kind string

const (
	// Passive components.
	Resistor  Kind = "resistor"
	Capacitor Kind = "capacitor"
	Inductor  Kind = "inductor"

	// Semiconductor components.
	Diode     Kind = "diode"
	BJT       Kind = "bjt"
	MOSFET    Kind = "mosfet"
	JFET      Kind = "jfet"
	MESFET    Kind = "mesfet"
	IGBT      Kind = "igbt"
	HEMT      Kind = "hemt"
	Thyristor Kind = "thyristor"
	TRIAC     Kind = "triac"
	Memristor Kind = "memristor"

	// Independent sources.
	VoltageSource Kind = "voltage_source"
	CurrentSource Kind = "current_source"

	// Controlled sources.
	VCVS Kind = "vcvs"
	VCCS Kind = "vccs"
	CCVS Kind = "ccvs"
	CCCS Kind = "cccs"

	// Behavioral sources.
	BehavioralVoltageSource Kind = "behavioral_voltage"
	BehavioralCurrentSource Kind = "behavioral_current"

	// Switching components.
	VoltageControlledSwitch Kind = "switch.voltage"
	CurrentControlledSwitch Kind = "switch.current"

	// Magnetic components and coupling.
	MutualInductance Kind = "mutual_inductance"
	MagneticCore     Kind = "magnetic.core"

	// Distributed components.
	TransmissionLine         Kind = "tline"
	LosslessTransmissionLine Kind = "tline.lossless"
	LossyTransmissionLine    Kind = "tline.lossy"
	CoupledTransmissionLine  Kind = "tline.coupled"
	TransmissionLineCoupling Kind = "tline.coupling"
	DistributedRC            Kind = "tline.distributed_rc"

	// Digital primitives.
	DigitalGate              Kind = "digital.gate"
	DigitalTristateGate      Kind = "digital.tristate"
	DigitalBuffer            Kind = "digital.buffer"
	DigitalInverter          Kind = "digital.inverter"
	DigitalEdgeFlipFlop      Kind = "digital.edge_flipflop"
	DigitalGatedFlipFlop     Kind = "digital.gated_flipflop"
	DigitalLatch             Kind = "digital.latch"
	DigitalDelay             Kind = "digital.delay"
	DigitalTransferGate      Kind = "digital.transfer_gate"
	DigitalPullup            Kind = "digital.pullup"
	DigitalPulldown          Kind = "digital.pulldown"
	DigitalRAM               Kind = "digital.ram"
	DigitalROM               Kind = "digital.rom"
	DigitalPLA               Kind = "digital.pla"
	DigitalStimulus          Kind = "digital.stimulus"
	DigitalFileStimulus      Kind = "digital.file_stimulus"
	DigitalLogicExpression   Kind = "digital.logic_expression"
	DigitalPinToPinDelay     Kind = "digital.pin_to_pin_delay"
	DigitalConstraintChecker Kind = "digital.constraint_checker"
	DigitalClock             Kind = "digital.clock"
	DigitalMultiplexer       Kind = "digital.multiplexer"
	DigitalDemultiplexer     Kind = "digital.demultiplexer"
	DigitalCounter           Kind = "digital.counter"
	DigitalRegister          Kind = "digital.register"
	DigitalBusResolver       Kind = "digital.bus_resolver"

	// Mixed-signal devices and interfaces.
	DigitalInput        Kind = "digital.input"
	DigitalOutput       Kind = "digital.output"
	ADC                 Kind = "mixed.adc"
	DAC                 Kind = "mixed.dac"
	AnalogToLogic       Kind = "mixed.analog_to_logic"
	LogicToAnalog       Kind = "mixed.logic_to_analog"
	BidirectionalBridge Kind = "mixed.bidirectional_bridge"

	// Extensible native primitives.
	AnalogCodeModel      Kind = "code_model.analog"
	DigitalCodeModel     Kind = "code_model.digital"
	MixedSignalCodeModel Kind = "code_model.mixed_signal"
	NumericalDevice      Kind = "numerical_device"
)
