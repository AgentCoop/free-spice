package hir

import (
	"errors"
	"math"
	"testing"

	"free-spice/pkg/compiler/hir/device"
	"free-spice/pkg/compiler/hir/model"
	"free-spice/pkg/compiler/hir/parameter"
	"free-spice/pkg/compiler/hir/reference"
	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/compiler/hir/value"
	"free-spice/pkg/expression"
)

func TestIntegrityRequiredPayloads(t *testing.T) {
	pos, neg := reference.Net{Name: "IN"}, reference.Ground()
	root := validation.CircuitPath.Design()
	for _, tc := range []struct {
		design Design
		path   validation.Path
	}{
		{Design{Scope: Scope{Parameters: []parameter.Parameter{{Name: "P"}}}}, root.ScopeParameter(0).Field("Value")},
		{Design{Scope: Scope{Models: []model.Model{{Type: model.Diode, Parameters: []parameter.Parameter{{Name: "IS"}}}}}}, root.Model(0).Parameter(0).Field("Value")},
		{Design{Scope: Scope{Functions: []Function{{Name: "F"}}}}, root.Function(0).Field("Body")},
		{Design{Scope: Scope{Subcircuits: []Subcircuit{{Parameters: []parameter.Parameter{{Name: "P", Value: (*value.Number)(nil)}}}}}}, root.Subcircuit(0).Parameter(0).Field("Value")},
		{Design{Network: Network{Devices: []device.Device{device.Generic{Type: device.Resistor, Header: device.Header{Parameters: []parameter.Parameter{{Name: "R"}}}}}}}, root.Device(0).Parameter(0).Field("Value")},
		{Design{Network: Network{Devices: []device.Device{device.VoltageControlledSource{Output: device.VoltageOutput, Positive: pos, Negative: neg, ControlPositive: pos, ControlNegative: neg}}}}, root.Device(0).Field("Gain")},
		{Design{Network: Network{Devices: []device.Device{device.CurrentControlledSource{Output: device.CurrentOutput, Positive: pos, Negative: neg, Control: reference.Branch{Device: reference.Device{Name: "V1"}}}}}}, root.Device(0).Field("Gain")},
		{Design{Network: Network{Devices: []device.Device{device.IndependentSource{Output: device.VoltageOutput, Positive: pos, Negative: neg, AC: &device.ACExcitation{}}}}}, root.Device(0).Field("AC.Magnitude")},
		{Design{Network: Network{Devices: []device.Device{device.InductorCoupling{Inductors: []reference.Device{{Name: "L1"}, {Name: "L2"}}}}}}, root.Device(0).Field("Coefficient")},
		{Design{Network: Network{Instances: []Instance{{Target: reference.Subcircuit{Name: "S"}, Arguments: []parameter.Parameter{{Name: "P"}}}}}}, root.Instance(0).Argument(0).Field("Value")},
		{Design{InitialConditions: []InitialCondition{{Net: pos}}}, root.Index("InitialConditions", 0).Field("Value")},
		{Design{NodeSets: []NodeSet{{Net: pos, Value: value.Number(math.Inf(1))}}}, root.Index("NodeSets", 0).Field("Value")},
	} {
		var e *validation.ValidationError
		if err := CheckIntegrity(Program{Circuit: Circuit{Design: tc.design}}); !errors.As(err, &e) || e.Path != tc.path {
			t.Errorf("want %s, got %v", tc.path, err)
		}
	}
}

func TestIntegrityDefersSemanticRules(t *testing.T) {
	p := Program{Modules: []Module{{Scope: Scope{
		Parameters:  []parameter.Parameter{parameter.Number(" P ", 1), parameter.Number(" P ", 2)},
		Functions:   []Function{{Name: "", Arguments: FunctionArguments("X", "X"), Body: expression.Var("UNBOUND")}},
		Models:      []model.Model{{Name: "", Type: "custom.model", Formulation: "custom.formulation"}},
		Subcircuits: []Subcircuit{{Name: "", Ports: Ports("P", "P"), Parameters: []parameter.Parameter{{Name: "X"}, {Name: "X"}}}},
	}}}}
	if err := CheckIntegrity(p); err != nil {
		t.Fatal(err)
	}
	// Traversal can inspect missing mandatory data rather than performing a validation prepass.
	p.Circuit.Design.Scope.Parameters = []parameter.Parameter{{Name: "R"}}
	seen := false
	want := validation.CircuitPath.Design().ScopeParameter(0).Field("Value")
	if err := Walk(p, func(path validation.Path, node interface{}) error {
		if path == want {
			seen = true
			if node != nil {
				t.Fatal("missing value not exposed")
			}
		}
		return nil
	}); err != nil || !seen {
		t.Fatal(err, seen)
	}
	if CheckIntegrity(p) == nil {
		t.Fatal("missing parameter accepted at boundary")
	}
}

func TestWalkContainmentLimit(t *testing.T) {
	subs := make([]Subcircuit, 1)
	subs[0].Design.Scope.Subcircuits = subs
	p := Program{Circuit: Circuit{Design: Design{Scope: Scope{Subcircuits: subs}}}}
	if err := Walk(p, func(validation.Path, interface{}) error { return nil }); err == nil {
		t.Fatal("cyclic containment accepted")
	}
	if CheckIntegrity(p) == nil {
		t.Fatal("cyclic containment accepted at boundary")
	}
}
