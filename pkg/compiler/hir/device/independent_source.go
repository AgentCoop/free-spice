package device

import (
	"free-spice/pkg/compiler/hir/reference"
	"free-spice/pkg/compiler/hir/value"
	"free-spice/pkg/compiler/hir/waveform"
)

// SourceOutput identifies whether a source imposes voltage or current.
type SourceOutput uint8

const (
	InvalidOutput SourceOutput = iota
	VoltageOutput
	CurrentOutput
)

func (o SourceOutput) kind(voltage, current Kind) Kind {
	switch o {
	case VoltageOutput:
		return voltage
	case CurrentOutput:
		return current
	default:
		return ""
	}
}

// ACExcitation specifies small-signal magnitude and phase in degrees.
type ACExcitation struct {
	Magnitude value.Numeric
	Phase     value.Numeric
}

// IndependentSource describes DC, AC and transient excitation between two
// ordered nodes. Nil excitation values leave the corresponding defaults unspecified.
type IndependentSource struct {
	Header
	Output   SourceOutput
	Positive reference.Net
	Negative reference.Net
	DC       value.Numeric
	AC       *ACExcitation
	Waveform waveform.Waveform
}

func (IndependentSource) device()      {}
func (s IndependentSource) Kind() Kind { return s.Output.kind(VoltageSource, CurrentSource) }
func (s IndependentSource) Clone() Device {
	s.Header = s.Header.clone()
	if s.AC != nil {
		a := *s.AC
		s.AC = &a
	}
	if s.Waveform != nil {
		s.Waveform = waveform.Clone(s.Waveform)
	}
	return s
}
