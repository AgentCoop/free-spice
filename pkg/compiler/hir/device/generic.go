package device

import "free-spice/pkg/compiler/hir/reference"

// Generic represents schema-driven components whose structure consists
// of ordered terminals, an optional model, and named instance parameters.
// Specialized kinds must use their dedicated declaration types.
type Generic struct {
	Header
	Type      Kind
	Terminals []reference.Net
	Model     *reference.Model
}

func (Generic) device()      {}
func (d Generic) Kind() Kind { return d.Type }
func (d Generic) Clone() Device {
	d.Header = d.Header.clone()
	d.Terminals = append([]reference.Net(nil), d.Terminals...)
	d.Model = cloneModelReference(d.Model)
	return d
}
