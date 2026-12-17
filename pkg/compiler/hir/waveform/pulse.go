package waveform

import "free-spice/pkg/compiler/hir/value"

// Pulse describes a periodic trapezoidal pulse. Nil timing fields remain unspecified.
type Pulse struct{ InitialValue, PulsedValue, Delay, RiseTime, FallTime, Width, Period value.Numeric }

func (Pulse) waveform() {}
func (p Pulse) fields() []field {
	return []field{field{"InitialValue", p.InitialValue, false}, field{"PulsedValue", p.PulsedValue, false}, field{"Delay", p.Delay, true}, field{"RiseTime", p.RiseTime, true}, field{"FallTime", p.FallTime, true}, field{"Width", p.Width, true}, field{"Period", p.Period, true}}
}
func (p Pulse) Clone() Waveform { return p }
