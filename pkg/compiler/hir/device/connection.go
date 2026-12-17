package device

import (
	"free-spice/pkg/compiler/hir/reference"
	"free-spice/pkg/compiler/hir/validation"
)

// Connection identifies one direct electrical node attachment. Path is
// relative to the device declaration. Role is empty for schema-defined
// generic terminals; their order is preserved.
type Connection struct {
	Role string
	Net  reference.Net
	Path validation.Path
}

// ConnectedDevice is a device with direct electrical node attachments.
// Branch control and coupled-device references are not node attachments.
type ConnectedDevice interface {
	Device
	Connections() []Connection
}

// Connections returns a detached slice of a generic device's ordered terminals.
func (d Generic) Connections() []Connection {
	out := make([]Connection, len(d.Terminals))
	for i, n := range d.Terminals {
		out[i] = Connection{Net: n, Path: validation.Path("").Terminal(i)}
	}
	return out
}
func pairConnections(p, n reference.Net) []Connection {
	return []Connection{{Role: "positive", Net: p, Path: "Positive"}, {Role: "negative", Net: n, Path: "Negative"}}
}
func controlledConnections(p, n, cp, cn reference.Net) []Connection {
	return append(pairConnections(p, n), Connection{Role: "control_positive", Net: cp, Path: "ControlPositive"}, Connection{Role: "control_negative", Net: cn, Path: "ControlNegative"})
}
func (s IndependentSource) Connections() []Connection { return pairConnections(s.Positive, s.Negative) }
func (s VoltageControlledSource) Connections() []Connection {
	return controlledConnections(s.Positive, s.Negative, s.ControlPositive, s.ControlNegative)
}
func (s CurrentControlledSource) Connections() []Connection {
	return pairConnections(s.Positive, s.Negative)
}
func (s BehavioralSource) Connections() []Connection { return pairConnections(s.Positive, s.Negative) }
func (s VoltageSwitch) Connections() []Connection {
	return controlledConnections(s.Positive, s.Negative, s.ControlPositive, s.ControlNegative)
}
func (s CurrentSwitch) Connections() []Connection { return pairConnections(s.Positive, s.Negative) }
