package compiler_test

import (
	"context"
	"testing"

	"free-spice/pkg/compiler"
	"free-spice/pkg/compiler/hir"
	"free-spice/pkg/compiler/hir/device"
	"free-spice/pkg/compiler/hir/model"
	"free-spice/pkg/compiler/hir/parameter"
	"free-spice/pkg/compiler/hir/reference"
	"free-spice/pkg/compiler/hir/value"
)

func TestPrepareProgram(t *testing.T) {
	ctx := context.Background()
	c := compiler.New()
	program := &hir.Program{
		Circuit: hir.Circuit{Name: "RC", Design: hir.Design{Network: hir.Network{Devices: []device.Device{
			device.Generic{Header: device.Header{Name: "R1", Parameters: []parameter.Parameter{parameter.Number("resistance", 1000)}}, Type: device.Resistor, Terminals: reference.Nets("IN", "OUT")},
		}}}},
		Modules: []hir.Module{{Name: "models", Scope: hir.Scope{Models: []model.Model{
			{Name: "DFAST", Type: model.Diode, Parameters: []parameter.Parameter{parameter.Number("IS", 1e-9)}},
		}}}},
	}
	p, err := c.Prepare(ctx, compiler.Request{Program: program})
	if err != nil {
		t.Fatal(err)
	}
	program.Circuit.Design.Network.Devices[0] = device.Generic{Header: device.Header{Name: "REPLACED"}, Type: device.Capacitor}
	program.Modules[0].Scope.Models[0].Parameters[0].Value = value.Number(2)
	cp := p.Program()
	cp.Circuit.Design.Network.Devices[0].(device.Generic).Terminals[0].Name = "changed"
	cp.Modules[0].Scope.Models[0].Parameters[0].Value = value.Number(3)
	again := p.Program()
	if again.Circuit.Design.Network.Devices[0].(device.Generic).Terminals[0].Name != "IN" {
		t.Fatal("circuit aliases caller")
	}
	if n, _ := value.AsNumber(again.Modules[0].Scope.Models[0].Parameters[0].Value); n != 1e-9 {
		t.Fatal("module aliases caller")
	}
	if _, err := c.Prepare(ctx, compiler.Request{}); err == nil {
		t.Fatal("missing program accepted")
	}
	if _, err := c.Prepare(ctx, compiler.Request{Program: &hir.Program{Circuit: hir.Circuit{Design: hir.Design{Network: hir.Network{Devices: []device.Device{device.Generic{}}}}}}}); err == nil {
		t.Fatal("invalid circuit accepted")
	}
}
