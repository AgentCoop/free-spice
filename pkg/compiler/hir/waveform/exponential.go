package waveform

import "free-spice/pkg/compiler/hir/value"

// Exponential describes rising and falling exponential transitions.
type Exponential struct{ InitialValue, PulsedValue, RiseDelay, RiseTimeConstant, FallDelay, FallTimeConstant value.Numeric }

func (Exponential) waveform() {}
func (e Exponential) fields() []field {
	return []field{field{"InitialValue", e.InitialValue, false}, field{"PulsedValue", e.PulsedValue, false}, field{"RiseDelay", e.RiseDelay, true}, field{"RiseTimeConstant", e.RiseTimeConstant, true}, field{"FallDelay", e.FallDelay, true}, field{"FallTimeConstant", e.FallTimeConstant, true}}
}
func (e Exponential) Clone() Waveform { return e }
