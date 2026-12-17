package analysis

import (
	"free-spice/pkg/compiler/hir/reference"
	"free-spice/pkg/compiler/hir/validation"
)

// Noise requests input-referred and output voltage noise versus frequency.
type Noise struct {
	Positive reference.Net
	Negative reference.Net
	Input    reference.Device
	Sweep    FrequencySweep
}

func (Noise) Kind() Kind { return NoiseKind }
func (Noise) analysis()  {}
func (n Noise) Validate() error {
	if err := validation.At("Name", validation.Name(n.Positive.Name, "reference")); err != nil {
		return at("Positive", err)
	}
	if err := validation.At("Name", validation.Name(n.Negative.Name, "reference")); err != nil {
		return at("Negative", err)
	}
	if err := validation.At("Name", validation.Name(n.Input.Name, "reference")); err != nil {
		return at("Input", err)
	}
	return at("Sweep", n.Sweep.Validate())
}
func (n Noise) Clone() Analysis { return n }
