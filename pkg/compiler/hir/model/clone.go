package model

import "free-spice/pkg/compiler/hir/parameter"

// Clone copies mutable parameter storage.
func (m Model) Clone() Model { m.Parameters = parameter.Clone(m.Parameters); return m }
