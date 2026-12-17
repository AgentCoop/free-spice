package device

import "free-spice/pkg/compiler/hir/reference"

// SwitchState is a requested initial state, not runtime state.
type SwitchState uint8

const (
	SwitchUnspecified SwitchState = iota
	SwitchOff
	SwitchOn
)

// VoltageSwitch is a switch controlled by a voltage difference.
type VoltageSwitch struct {
	Header
	Positive        reference.Net
	Negative        reference.Net
	ControlPositive reference.Net
	ControlNegative reference.Net
	Model           *reference.Model
	InitialState    SwitchState
}

func (VoltageSwitch) device()    {}
func (VoltageSwitch) Kind() Kind { return VoltageControlledSwitch }
func (s VoltageSwitch) Clone() Device {
	s.Header = s.Header.clone()
	s.Model = cloneModelReference(s.Model)
	return s
}

// CurrentSwitch is a switch controlled by a referenced branch current.
type CurrentSwitch struct {
	Header
	Positive     reference.Net
	Negative     reference.Net
	Control      reference.Branch
	Model        *reference.Model
	InitialState SwitchState
}

func (CurrentSwitch) device()    {}
func (CurrentSwitch) Kind() Kind { return CurrentControlledSwitch }
func (s CurrentSwitch) Clone() Device {
	s.Header = s.Header.clone()
	s.Model = cloneModelReference(s.Model)
	return s
}
