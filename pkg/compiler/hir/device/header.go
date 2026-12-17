package device

import (
	"free-spice/pkg/compiler/hir/parameter"
	"free-spice/pkg/compiler/hir/reference"
)

// Header contains the naming and instance parameters shared by native
// device declarations. It does not describe connections or model selection.
type Header struct {
	Name       string
	Parameters []parameter.Parameter
}

func (h Header) DeviceName() string { return h.Name }

// DeviceParameters returns a detached copy of the named instance parameters.
func (h Header) DeviceParameters() []parameter.Parameter { return parameter.Clone(h.Parameters) }

func (h Header) clone() Header { h.Parameters = parameter.Clone(h.Parameters); return h }

func cloneModelReference(m *reference.Model) *reference.Model {
	if m == nil {
		return nil
	}
	c := *m
	return &c
}
