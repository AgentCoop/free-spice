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
	"free-spice/pkg/compiler/hir/waveform"
	"free-spice/pkg/expression"
)

func TestWalkExpressions(t *testing.T) {
	shared := expression.Var("X")
	v := value.Expression(shared)
	vec, err := value.NewVector(value.Number(1), v, v)
	if err != nil {
		t.Fatal(err)
	}
	pos, neg := reference.Net{Name: "OUT"}, reference.Ground()
	ctrl := reference.Net{Name: "IN"}
	branch := reference.Branch{Device: reference.Device{Name: "V1"}}
	header := device.Header{Name: "D", Parameters: []parameter.Parameter{{Name: "P", Value: v}}}
	p := Program{Circuit: Circuit{Design: Design{
		Scope: Scope{
			Parameters:  []parameter.Parameter{{Name: "X", Value: v}, {Name: "VEC", Value: vec}},
			Functions:   []Function{{Name: "F", Body: shared}},
			Models:      []model.Model{{Name: "M", Type: model.Diode, Parameters: []parameter.Parameter{{Name: "IS", Value: v}}}},
			Subcircuits: []Subcircuit{{Name: "S", Parameters: []parameter.Parameter{{Name: "REQUIRED"}, {Name: "X", Value: v}}, Design: Design{Scope: Scope{Parameters: []parameter.Parameter{{Name: "LOCAL", Value: v}}}}}},
		},
		Network: Network{
			Devices: []device.Device{
				device.Generic{Header: header, Type: device.Resistor, Terminals: reference.Nets("IN", "0")},
				device.IndependentSource{Header: header, Output: device.VoltageOutput, Positive: pos, Negative: neg, DC: v, AC: &device.ACExcitation{Magnitude: v, Phase: v}, Waveform: waveform.Pulse{InitialValue: v, PulsedValue: v, Delay: v, RiseTime: v, FallTime: v, Width: v, Period: v}},
				device.IndependentSource{Header: header, Output: device.CurrentOutput, Positive: pos, Negative: neg, Waveform: waveform.Sine{Offset: v, Amplitude: v, Frequency: v, Delay: v, Damping: v, Phase: v}},
				device.IndependentSource{Header: header, Output: device.VoltageOutput, Positive: pos, Negative: neg, Waveform: waveform.Exponential{InitialValue: v, PulsedValue: v, RiseDelay: v, RiseTimeConstant: v, FallDelay: v, FallTimeConstant: v}},
				device.IndependentSource{Header: header, Output: device.VoltageOutput, Positive: pos, Negative: neg, Waveform: waveform.PWL{Points: []waveform.Point{{Time: v, Value: v}, {Time: v, Value: v}}}},
				device.VoltageControlledSource{Header: header, Output: device.VoltageOutput, Positive: pos, Negative: neg, ControlPositive: ctrl, ControlNegative: neg, Gain: v},
				device.CurrentControlledSource{Header: header, Output: device.CurrentOutput, Positive: pos, Negative: neg, Control: branch, Gain: v},
				device.BehavioralSource{Header: header, Output: device.VoltageOutput, Positive: pos, Negative: neg, Expression: shared},
				device.InductorCoupling{Header: header, Inductors: []reference.Device{{Name: "L1"}, {Name: "L2"}}, Coefficient: v},
				device.VoltageSwitch{Header: header, Positive: pos, Negative: neg, ControlPositive: ctrl, ControlNegative: neg},
				device.CurrentSwitch{Header: header, Positive: pos, Negative: neg, Control: branch},
			},
			Instances: []Instance{{Name: "X1", Target: reference.Subcircuit{Name: "S"}, Arguments: []parameter.Parameter{{Name: "REQUIRED", Value: v}}}},
		},
		InitialConditions: []InitialCondition{{Net: pos, Value: v}}, NodeSets: []NodeSet{{Net: pos, Value: v}},
	}}, Modules: []Module{{Name: "lib", Scope: Scope{Parameters: []parameter.Parameter{{Name: "X", Value: v}}}}}}
	root := validation.CircuitPath.Design()
	want := map[validation.Path]bool{}
	add := func(path validation.Path) { want[path] = true }
	add(root.ScopeParameter(0).Field("Value"))
	add(root.ScopeParameter(1).Field("Value").Index("Elements", 1))
	add(root.ScopeParameter(1).Field("Value").Index("Elements", 2))
	add(root.Function(0).Field("Body"))
	add(root.Model(0).Parameter(0).Field("Value"))
	add(root.Subcircuit(0).Parameter(1).Field("Value"))
	add(root.Subcircuit(0).Design().ScopeParameter(0).Field("Value"))
	for i := range p.Circuit.Design.Network.Devices {
		add(root.Device(i).Parameter(0).Field("Value"))
	}
	for _, f := range []string{"DC", "AC.Magnitude", "AC.Phase"} {
		add(root.Device(1).Field(f))
	}
	for _, tc := range []struct {
		i      int
		fields []string
	}{
		{1, []string{"InitialValue", "PulsedValue", "Delay", "RiseTime", "FallTime", "Width", "Period"}},
		{2, []string{"Offset", "Amplitude", "Frequency", "Delay", "Damping", "Phase"}},
		{3, []string{"InitialValue", "PulsedValue", "RiseDelay", "RiseTimeConstant", "FallDelay", "FallTimeConstant"}},
	} {
		for _, f := range tc.fields {
			add(root.Device(tc.i).Field("Waveform").Field(f))
		}
	}
	for i := 0; i < 2; i++ {
		for _, f := range []string{"Time", "Value"} {
			add(root.Device(4).Field("Waveform").Index("Points", i).Field(f))
		}
	}
	add(root.Device(5).Field("Gain"))
	add(root.Device(6).Field("Gain"))
	add(root.Device(7).Field("Expression"))
	add(root.Device(8).Field("Coefficient"))
	add(root.Instance(0).Argument(0).Field("Value"))
	add(root.Index("InitialConditions", 0).Field("Value"))
	add(root.Index("NodeSets", 0).Field("Value"))
	add(validation.ModulePath(0).ScopeParameter(0).Field("Value"))
	seen := map[validation.Path]bool{}
	if err := WalkExpressions(p, func(path validation.Path, e expression.Expression) error {
		if !want[path] || seen[path] || e != shared {
			t.Fatalf("unexpected occurrence %s", path)
		}
		seen[path] = true
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for path := range want {
		if !seen[path] {
			t.Errorf("missing expression at %s", path)
		}
	}
	stop := errors.New("stop")
	if err := WalkExpressions(p, func(validation.Path, expression.Expression) error { return stop }); !errors.Is(err, stop) {
		t.Fatal(err)
	}
	if WalkExpressions(p, nil) == nil {
		t.Fatal("nil visitor accepted")
	}
	p.Circuit.Design.Network.Devices = append(p.Circuit.Design.Network.Devices, nil)
	if err := WalkExpressions(p, func(validation.Path, expression.Expression) error { return nil }); err == nil {
		t.Fatal("invalid program accepted")
	}
}
