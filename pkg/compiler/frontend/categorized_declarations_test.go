package frontend_test

import (
	"context"
	"free-spice/pkg/compiler/hir"
	"testing"

	"free-spice/pkg/compiler/frontend"
	"free-spice/pkg/compiler/frontend/source"
	"free-spice/pkg/compiler/hir/device"
	"free-spice/pkg/compiler/hir/reference"
	"free-spice/pkg/compiler/hir/validation"
)

func TestCategorizedDeclarations(t *testing.T) {
	env, _ := frontend.NewEnvironment()
	r, err := env.Parse(context.Background(), frontend.Request{Root: source.New("deck", "R1 A 0 1k\n.PARAM A=1 B=2\n.MODEL M D(IS=1n)\n.SUBCKT S P N\nR2 P N 2k\n.PARAM R=3k\n.ENDS\nX1 A 0 S\n.PARAM A=3\nD1 A 0 M\n.END")})
	if err != nil || r.Program == nil {
		t.Fatal(err, r.Diagnostics)
	}
	d := r.Program.Circuit.Design
	if len(d.Scope.Parameters) != 3 || len(d.Scope.Models) != 1 || len(d.Scope.Subcircuits) != 1 || len(d.Network.Devices) != 2 || len(d.Network.Instances) != 1 {
		t.Fatal("declarations lost", d)
	}
	if d.Scope.Parameters[0].Name != "A" || d.Scope.Parameters[1].Name != "B" || d.Scope.Parameters[2].Name != "A" || d.Network.Devices[0].DeviceName() != "R1" || d.Network.Devices[1].DeviceName() != "D1" {
		t.Fatal("within-category sequence or duplicates lost")
	}
	sub := d.Scope.Subcircuits[0].Design
	if len(sub.Network.Devices) != 1 || len(sub.Scope.Parameters) != 1 {
		t.Fatal("nested declarations lost", sub)
	}
	root := validation.CircuitPath.Design()
	nested := root.Subcircuit(0).Design()
	for _, tc := range []struct {
		path validation.Path
		line int
	}{
		{root.Device(0), 1},
		{root.ScopeParameter(0), 2},
		{root.ScopeParameter(1), 2},
		{root.Model(0), 3},
		{root.Subcircuit(0), 4},
		{nested.Device(0), 5},
		{nested.ScopeParameter(0), 6},
		{root.Instance(0), 8},
		{root.ScopeParameter(2), 9},
		{root.Device(1), 10},
	} {
		loc, ok := r.Provenance.Lookup(tc.path)
		if !ok || loc.Source == nil || loc.Span.Start.Line != tc.line {
			t.Fatal("incorrect provenance", tc.path, loc)
		}
	}
	cp := r.Program.Clone()
	cp.Circuit.Design.Scope.Parameters[0].Name = "changed"
	changed := cp.Circuit.Design.Scope.Subcircuits[0].Design.Network.Devices[0].(device.Generic)
	changed.Name = "changed"
	cp.Circuit.Design.Scope.Subcircuits[0].Design.Network.Devices[0] = changed
	if d.Scope.Parameters[0].Name != "A" || sub.Network.Devices[0].DeviceName() != "R2" {
		t.Fatal("clone aliases declarations")
	}
	// Programmatic edits no longer require a separate index update.
	cp.Circuit.Design.Network.Devices = append(cp.Circuit.Design.Network.Devices, device.Generic{Header: device.Header{Name: "R3"}, Type: device.Resistor, Terminals: reference.Nets("A", "0")})
	if err := hir.CheckIntegrity(cp); err != nil {
		t.Fatal(err)
	}
}
