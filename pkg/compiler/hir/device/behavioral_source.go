package device

import (
	"free-spice/pkg/compiler/hir/reference"
	"free-spice/pkg/expression"
)

// BehavioralSource imposes a voltage or current defined by an unevaluated expression.
type BehavioralSource struct {
	Header
	Output     SourceOutput
	Positive   reference.Net
	Negative   reference.Net
	Expression expression.Expression
}

func (BehavioralSource) device() {}
func (s BehavioralSource) Kind() Kind {
	return s.Output.kind(BehavioralVoltageSource, BehavioralCurrentSource)
}
func (s BehavioralSource) Clone() Device { s.Header = s.Header.clone(); return s }
