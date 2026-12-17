package device

import (
	"free-spice/pkg/compiler/hir/reference"
	"free-spice/pkg/compiler/hir/value"
)

// VoltageControlledSource describes a linear source controlled by a voltage
// difference. Output determines whether this is a VCVS or VCCS.
type VoltageControlledSource struct {
	Header
	Output          SourceOutput
	Positive        reference.Net
	Negative        reference.Net
	ControlPositive reference.Net
	ControlNegative reference.Net
	Gain            value.Numeric
}

func (VoltageControlledSource) device()         {}
func (s VoltageControlledSource) Kind() Kind    { return s.Output.kind(VCVS, VCCS) }
func (s VoltageControlledSource) Clone() Device { s.Header = s.Header.clone(); return s }

// CurrentControlledSource describes a linear source controlled by a branch
// current. Output determines whether this is a CCVS or CCCS.
type CurrentControlledSource struct {
	Header
	Output   SourceOutput
	Positive reference.Net
	Negative reference.Net
	Control  reference.Branch
	Gain     value.Numeric
}

func (CurrentControlledSource) device()         {}
func (s CurrentControlledSource) Kind() Kind    { return s.Output.kind(CCVS, CCCS) }
func (s CurrentControlledSource) Clone() Device { s.Header = s.Header.clone(); return s }
