package hir

import (
	"errors"
	"testing"

	"free-spice/pkg/compiler/hir/device"
	"free-spice/pkg/compiler/hir/model"
	"free-spice/pkg/compiler/hir/parameter"
	"free-spice/pkg/compiler/hir/reference"
	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/compiler/hir/value"
	"free-spice/pkg/expression"
)

func TestCategorizedDeclarationsAndClone(t *testing.T) {
	c := Circuit{Name: "test", Design: Design{Scope: Scope{
		Parameters: []parameter.Parameter{parameter.Number("BASE", 1000), parameter.Number("LATER", 3)},
		Subcircuits: []Subcircuit{{Name: "FILTER", Ports: Ports("IN", "OUT"), Parameters: []parameter.Parameter{{Name: "R", Value: value.Number(1000)}},
			Design: Design{Scope: Scope{Models: []model.Model{{Name: "DFAST", Type: model.Diode, Parameters: []parameter.Parameter{parameter.Number("IS", 1e-9)}}}},
				Network: Network{Devices: []device.Device{
					device.Generic{Header: device.Header{Name: "R1", Parameters: []parameter.Parameter{{Name: "resistance", Value: value.Expression(expression.Var("R"))}}}, Type: device.Resistor, Terminals: reference.Nets("IN", "OUT")},
					device.Generic{Header: device.Header{Name: "D1"}, Type: device.Diode, Terminals: reference.Nets("OUT", "0"), Model: &reference.Model{Name: "DFAST"}},
				}}},
		}},
	}, Network: Network{Instances: []Instance{{Name: "X1", Target: reference.Subcircuit{Name: "FILTER"}, Terminals: reference.Nets("A", "B"), Arguments: []parameter.Parameter{parameter.Number("R", 2000)}}}}},
		GlobalNets: reference.Nets("0")}

	if err := CheckIntegrity(Program{Circuit: c}); err != nil {
		t.Fatal(err)
	}
	cp := c.Clone()
	sub := cp.Design.Scope.Subcircuits[0]
	sub.Ports[0].Name = "changed"
	model := sub.Design.Scope.Models[0]
	model.Parameters[0].Value = value.Number(9)
	dev := sub.Design.Network.Devices[1].(device.Generic)
	dev.Model.Name = "other"
	dev.Terminals[0].Name = "other"
	cp.GlobalNets[0].Name = "other"
	original := c.Design.Scope.Subcircuits[0]
	if original.Ports[0].Name != "IN" || original.Design.Network.Devices[1].(device.Generic).Model.Name != "DFAST" || original.Design.Network.Devices[1].(device.Generic).Terminals[0].Name != "OUT" || c.GlobalNets[0].Name != "0" {
		t.Fatal("clone aliases original")
	}
	if n, _ := value.AsNumber(original.Design.Scope.Models[0].Parameters[0].Value); n != 1e-9 {
		t.Fatal("model clone aliases original")
	}
}

func TestStructuralValidation(t *testing.T) {
	cyclic := make([]Subcircuit, 1)
	cyclic[0] = Subcircuit{Name: "cycle", Design: Design{Scope: Scope{Subcircuits: cyclic}}}
	for _, c := range []Circuit{
		{Design: Design{Network: Network{Devices: []device.Device{device.Generic{Header: device.Header{Name: "R1"}, Type: device.Resistor, Terminals: reference.Nets("")}}}}},
		{Design: Design{Network: Network{Instances: []Instance{{Name: "X"}}}}},
		{Design: Design{Scope: Scope{Subcircuits: cyclic}}},
	} {
		if CheckIntegrity(Program{Circuit: c}) == nil {
			t.Fatal("invalid circuit accepted")
		}
	}
	// Undefined symbols and duplicates are semantic concerns.
	c := Circuit{Design: Design{Scope: Scope{Parameters: []parameter.Parameter{parameter.Number("X", 1), parameter.Number("X", 2)}}, Network: Network{Instances: []Instance{{Name: "X", Target: reference.Subcircuit{Name: "NOT_YET_BOUND"}}}}}}
	if err := CheckIntegrity(Program{Circuit: c}); err != nil {
		t.Fatal(err)
	}
}

func TestNetworkRejectsInvalidDevice(t *testing.T) {
	for _, d := range []device.Device{nil, (*device.Generic)(nil), &device.Generic{Header: device.Header{Name: "R1"}, Type: device.Resistor}} {
		var e *validation.ValidationError
		if err := CheckIntegrity(Program{Circuit: Circuit{Design: Design{Network: Network{Devices: []device.Device{d}}}}}); !errors.As(err, &e) || e.Path != validation.CircuitPath.Design().Device(0) {
			t.Fatal(err)
		}
	}
}
