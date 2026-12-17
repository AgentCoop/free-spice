package expression

import "strings"

// EnvironmentQuantity identifies a symbolic simulation-context input.
type EnvironmentQuantity string

const (
	TimeQuantity        EnvironmentQuantity = "time"
	TemperatureQuantity EnvironmentQuantity = "temperature"
	FrequencyQuantity   EnvironmentQuantity = "frequency"
	LaplaceQuantity     EnvironmentQuantity = "laplace"
)

func (q EnvironmentQuantity) valid() bool {
	switch q {
	case TimeQuantity, TemperatureQuantity, FrequencyQuantity, LaplaceQuantity:
		return true
	}
	return false
}
func validReferenceName(s string) bool { return s != "" && strings.TrimSpace(s) == s }

// Voltage references a node relative to the canonical reference node "0".
func Voltage(net string) Expression { return VoltageBetween(net, "0") }

// VoltageBetween references an ordered voltage difference without binding nodes.
func VoltageBetween(positive, negative string) Expression {
	return Expression{node: &node{kind: VoltageKind, positive: positive, negative: negative}}
}

// Current references a branch current of a named device.
func Current(device string) Expression { return CurrentAt(device, "") }

// CurrentAt optionally identifies a current-bearing terminal of a device.
func CurrentAt(device, terminal string) Expression {
	return Expression{node: &node{kind: CurrentKind, name: device, terminal: terminal}}
}

// Environment references a simulation input, not a local parameter.
func Environment(q EnvironmentQuantity) Expression {
	return Expression{node: &node{kind: EnvironmentKind, environment: q}}
}
func Time() Expression        { return Environment(TimeQuantity) }
func Temperature() Expression { return Environment(TemperatureQuantity) }
func Frequency() Expression   { return Environment(FrequencyQuantity) }
func Laplace() Expression     { return Environment(LaplaceQuantity) }

// VoltageReference returns unresolved positive and negative node names.
func (e Expression) VoltageReference() (string, string, bool) {
	if e.Kind() != VoltageKind {
		return "", "", false
	}
	return e.node.positive, e.node.negative, true
}

// CurrentReference returns unresolved device and optional terminal names.
func (e Expression) CurrentReference() (string, string, bool) {
	if e.Kind() != CurrentKind {
		return "", "", false
	}
	return e.node.name, e.node.terminal, true
}

// EnvironmentReference returns the simulation-context quantity.
func (e Expression) EnvironmentReference() (EnvironmentQuantity, bool) {
	if e.Kind() != EnvironmentKind {
		return "", false
	}
	return e.node.environment, true
}
