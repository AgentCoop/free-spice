package hir

import (
	"errors"
	"testing"

	"free-spice/pkg/compiler/hir/device"
	"free-spice/pkg/compiler/hir/parameter"
	"free-spice/pkg/compiler/hir/validation"
)

func TestOccurrencePaths(t *testing.T) {
	p := validation.ModulePath(3).Subcircuit(1).Design().Device(2).Parameter(0).Field("Value")
	if p != "Modules[3].Scope.Subcircuits[1].Design.Network.Devices[2].Parameters[0].Value" {
		t.Fatal(p)
	}
	if p.Parent() != validation.ModulePath(3).Subcircuit(1).Design().Device(2).Parameter(0) {
		t.Fatal(p.Parent())
	}
	if n, ok := p.ModuleIndex(); !ok || n != 3 {
		t.Fatal(n, ok)
	}
	if got, ok := p.RebaseModule(10); !ok || got != "Modules[10].Scope.Subcircuits[1].Design.Network.Devices[2].Parameters[0].Value" {
		t.Fatal(got, ok)
	}
	for _, bad := range []validation.Path{"", "Circuit", "Modules[01]", "Modules[-1]", "Modules[2]x", "Modules[]"} {
		if _, ok := bad.ModuleIndex(); ok {
			t.Fatal(bad)
		}
	}
}
func TestValidationPath(t *testing.T) {
	p := Program{Modules: []Module{{Name: "lib", Scope: Scope{Subcircuits: []Subcircuit{{Name: "S", Design: Design{Network: Network{Devices: []device.Device{device.Generic{Header: device.Header{Name: "R1", Parameters: []parameter.Parameter{{Name: "resistance"}}}, Type: device.Resistor}}}}}}}}}}
	err := CheckIntegrity(p)
	var v *validation.ValidationError
	want := validation.ModulePath(0).Subcircuit(0).Design().Device(0).Parameter(0).Field("Value")
	if !errors.As(err, &v) || v.Path != want {
		t.Fatal(err, want)
	}
}
