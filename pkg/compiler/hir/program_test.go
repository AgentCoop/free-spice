package hir

import (
	"testing"

	"free-spice/pkg/compiler/hir/model"
)

func TestProgramModules(t *testing.T) {
	p := Program{Modules: []Module{{Name: "a", Scope: Scope{Models: []model.Model{{Name: "M", Type: model.Diode}}}}, {Name: "b", Scope: Scope{Models: []model.Model{{Name: "M", Type: model.Diode}}}}}}
	if err := CheckIntegrity(p); err != nil {
		t.Fatal(err)
	}
	cp := p.Clone()
	cp.Modules[0].Name = "changed"
	cp.Modules[0].Scope.Models[0].Name = "changed"
	if p.Modules[0].Name != "a" || p.Modules[0].Scope.Models[0].Name != "M" {
		t.Fatal("module ownership")
	}
	// Module labels are optional metadata, and names are bound semantically.
	if err := CheckIntegrity(Program{Modules: []Module{{}, {Scope: Scope{Subcircuits: []Subcircuit{{}}}}}}); err != nil {
		t.Fatal(err)
	}
	if err := CheckIntegrity(Program{Modules: []Module{{Scope: Scope{Models: []model.Model{{}}}}}}); err == nil {
		t.Fatal("missing model type accepted")
	}
}
