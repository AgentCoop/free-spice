// Package waveform defines unevaluated independent-source waveforms.
package waveform

import (
	"fmt"

	"free-spice/pkg/compiler/hir/value"
)

// Waveform describes a source signal without runtime state.
type Waveform interface {
	Clone() Waveform
	waveform()
}
type field struct {
	name     string
	number   value.Numeric
	optional bool
}

func checkType(w Waveform) error {
	switch w.(type) {
	case Pulse, Sine, Exponential, PWL:
		return nil
	}
	return fmt.Errorf("invalid waveform declaration %T", w)
}

// Clone copies a validated waveform and its mutable collections.
func Clone(w Waveform) Waveform {
	switch v := w.(type) {
	case Pulse:
		return v.Clone()
	case Sine:
		return v.Clone()
	case Exponential:
		return v.Clone()
	case PWL:
		return v.Clone()
	default:
		panic("validate waveform before cloning")
	}
}
