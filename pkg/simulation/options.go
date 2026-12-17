package simulation

import (
	"fmt"
	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/compiler/hir/value"
)

// IntegrationMethod is a requested integration algorithm. Empty means unspecified.
type IntegrationMethod string

const (
	Trapezoidal   IntegrationMethod = "trapezoidal"
	Gear          IntegrationMethod = "gear"
	BackwardEuler IntegrationMethod = "backward_euler"
)

// SolverOptions contains requested numerical settings, not effective solver state.
// Nil numeric values and an empty Method leave defaults unspecified.
type SolverOptions struct {
	RelativeTolerance        value.Numeric
	AbsoluteCurrentTolerance value.Numeric
	AbsoluteVoltageTolerance value.Numeric
	MinimumConductance       value.Numeric
	Method                   IntegrationMethod
}

// Validate checks representation only. Numerical ranges are checked later.
func (o SolverOptions) Validate() error {
	for _, f := range []struct {
		name string
		v    value.Numeric
	}{
		{"RelativeTolerance", o.RelativeTolerance}, {"AbsoluteCurrentTolerance", o.AbsoluteCurrentTolerance}, {"AbsoluteVoltageTolerance", o.AbsoluteVoltageTolerance}, {"MinimumConductance", o.MinimumConductance},
	} {
		if f.v != nil {
			if err := value.ValidateNumeric(f.v); err != nil {
				return validation.At(validation.Path(f.name), err)
			}
		}
	}
	switch o.Method {
	case "", Trapezoidal, Gear, BackwardEuler:
		return nil
	default:
		return validation.At("Method", fmt.Errorf("unknown integration method %q", o.Method))
	}
}
