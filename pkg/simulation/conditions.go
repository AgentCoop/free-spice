package simulation

import (
	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/compiler/hir/value"
)

// OperatingConditions describes physical conditions for a simulation run.
// Temperature is in degrees Celsius; nil leaves the temperature unspecified.
// Parameter overrides remain compiler.Request inputs until run preparation exists.
type OperatingConditions struct {
	Temperature value.Numeric
}

func (c OperatingConditions) Validate() error {
	if c.Temperature == nil {
		return nil
	}
	return validation.At("Temperature", value.ValidateNumeric(c.Temperature))
}
