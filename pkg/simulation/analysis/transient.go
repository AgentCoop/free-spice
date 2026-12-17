package analysis

import "free-spice/pkg/compiler/hir/value"

// Transient requests time-domain analysis. OutputStep is the requested
// output interval, not necessarily the solver's integration time step.
// Nil StartTime and MaxStep leave those settings unspecified.
type Transient struct {
	OutputStep value.Numeric
	StopTime   value.Numeric
	StartTime  value.Numeric
	MaxStep    value.Numeric
	// UseInitialConditions requests initialization without the usual DC operating point.
	UseInitialConditions bool
}

func (Transient) Kind() Kind { return TransientKind }
func (Transient) analysis()  {}
func (a Transient) Validate() error {
	if err := value.ValidateNumeric(a.OutputStep); err != nil {
		return at("OutputStep", err)
	}
	if err := value.ValidateNumeric(a.StopTime); err != nil {
		return at("StopTime", err)
	}
	if a.StartTime != nil {
		if err := value.ValidateNumeric(a.StartTime); err != nil {
			return at("StartTime", err)
		}
	}
	if a.MaxStep != nil {
		if err := value.ValidateNumeric(a.MaxStep); err != nil {
			return at("MaxStep", err)
		}
	}
	return nil
}
func (a Transient) Clone() Analysis { return a }
