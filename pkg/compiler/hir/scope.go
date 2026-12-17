package hir

import (
	"free-spice/pkg/compiler/hir/model"
	"free-spice/pkg/compiler/hir/parameter"
)

// Scope contains reusable symbolic declarations. It does not resolve names
// or impose uniqueness; those policies belong to semantic compilation.
type Scope struct {
	Parameters  []parameter.Parameter
	Functions   []Function
	Models      []model.Model
	Subcircuits []Subcircuit
}

func (s Scope) Clone() Scope {
	s.Parameters = parameter.Clone(s.Parameters)
	s.Functions = append([]Function(nil), s.Functions...)
	for i := range s.Functions {
		s.Functions[i] = s.Functions[i].Clone()
	}
	s.Models = append([]model.Model(nil), s.Models...)
	for i := range s.Models {
		s.Models[i] = s.Models[i].Clone()
	}
	s.Subcircuits = append([]Subcircuit(nil), s.Subcircuits...)
	for i := range s.Subcircuits {
		s.Subcircuits[i] = s.Subcircuits[i].Clone()
	}
	return s
}
