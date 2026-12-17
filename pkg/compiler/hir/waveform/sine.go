package waveform

import "free-spice/pkg/compiler/hir/value"

// Sine describes a sinusoidal source. Nil optional settings remain unspecified.
type Sine struct{ Offset, Amplitude, Frequency, Delay, Damping, Phase value.Numeric }

func (Sine) waveform() {}
func (s Sine) fields() []field {
	return []field{field{"Offset", s.Offset, false}, field{"Amplitude", s.Amplitude, false}, field{"Frequency", s.Frequency, true}, field{"Delay", s.Delay, true}, field{"Damping", s.Damping, true}, field{"Phase", s.Phase, true}}
}
func (s Sine) Clone() Waveform { return s }
