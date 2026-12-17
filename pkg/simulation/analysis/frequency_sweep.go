package analysis

import (
	"fmt"
	"free-spice/pkg/compiler/hir/value"
)

// FrequencySweep describes reusable frequency sampling. Points is the total
// count for LIN or the count per decade/octave for DEC/OCT. Numeric settings
// may be unresolved expressions.
type FrequencySweep struct {
	Mode           SweepMode
	Points         value.Numeric
	StartFrequency value.Numeric
	StopFrequency  value.Numeric
}

// Validate checks structural correctness. Numerical constraints are checked
// after parameter evaluation.
func (s FrequencySweep) Validate() error {
	if !s.Mode.Valid() {
		return at("Mode", fmt.Errorf("invalid frequency sweep mode %d", s.Mode))
	}
	for _, f := range []struct {
		name string
		v    value.Numeric
	}{
		{"Points", s.Points}, {"StartFrequency", s.StartFrequency}, {"StopFrequency", s.StopFrequency},
	} {
		if err := value.ValidateNumeric(f.v); err != nil {
			return at(f.name, err)
		}
	}
	return nil
}
