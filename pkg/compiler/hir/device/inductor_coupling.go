package device

import (
	"free-spice/pkg/compiler/hir/reference"
	"free-spice/pkg/compiler/hir/value"
)

// InductorCoupling references coupled inductors rather than electrical nodes.
// Model optionally selects a magnetic model. Coefficient is the coupling factor.
type InductorCoupling struct {
	Header
	Inductors   []reference.Device
	Coefficient value.Numeric
	Model       *reference.Model
}

func (InductorCoupling) device()    {}
func (InductorCoupling) Kind() Kind { return MutualInductance }
func (c InductorCoupling) Clone() Device {
	c.Header = c.Header.clone()
	c.Inductors = append([]reference.Device(nil), c.Inductors...)
	c.Model = cloneModelReference(c.Model)
	return c
}
