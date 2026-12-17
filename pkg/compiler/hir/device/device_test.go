package device_test

import (
	"free-spice/pkg/compiler/hir"
	"free-spice/pkg/compiler/hir/device"

	"errors"
	"testing"

	"free-spice/pkg/compiler/hir/parameter"
	"free-spice/pkg/compiler/hir/reference"
	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/compiler/hir/value"
	"free-spice/pkg/compiler/hir/waveform"
	"free-spice/pkg/expression"
)

func TestDeviceFamilies(t *testing.T) {
	n := value.Number(1)
	header := device.Header{Name: "D", Parameters: []parameter.Parameter{parameter.Number("test", 1)}}
	pos, neg := reference.Net{Name: "OUT"}, reference.Net{Name: "0"}
	ctrl := reference.Net{Name: "IN"}
	branch := reference.Branch{Device: reference.Device{Name: "V1"}}
	model := &reference.Model{Name: "M"}
	source := device.IndependentSource{Header: header, Output: device.VoltageOutput, Positive: pos, Negative: neg, DC: n, AC: &device.ACExcitation{Magnitude: n}, Waveform: waveform.PWL{Points: []waveform.Point{{Time: value.Number(0), Value: n}}}}
	vctrl := device.VoltageControlledSource{Header: header, Output: device.VoltageOutput, Positive: pos, Negative: neg, ControlPositive: ctrl, ControlNegative: neg, Gain: n}
	ictrl := device.CurrentControlledSource{Header: header, Output: device.VoltageOutput, Positive: pos, Negative: neg, Control: branch, Gain: n}
	behavior := device.BehavioralSource{Header: header, Output: device.VoltageOutput, Positive: pos, Negative: neg, Expression: expression.Voltage("IN")}
	coupling := device.InductorCoupling{Header: header, Inductors: []reference.Device{{Name: "L1"}, {Name: "L2"}}, Coefficient: n, Model: model}
	vs := device.VoltageSwitch{Header: header, Positive: pos, Negative: neg, ControlPositive: ctrl, ControlNegative: neg, Model: model, InitialState: device.SwitchOn}
	cs := device.CurrentSwitch{Header: header, Positive: pos, Negative: neg, Control: branch, Model: model, InitialState: device.SwitchOff}
	generic := device.Generic{Header: header, Type: device.Resistor, Terminals: []reference.Net{{Name: "IN"}, {Name: "0"}}, Model: model}
	for _, tc := range []struct {
		d    device.Device
		kind device.Kind
	}{
		{generic, device.Resistor},
		{source, device.VoltageSource}, {vctrl, device.VCVS}, {ictrl, device.CCVS}, {behavior, device.BehavioralVoltageSource},
		{coupling, device.MutualInductance}, {vs, device.VoltageControlledSwitch}, {cs, device.CurrentControlledSwitch},
	} {
		if err := checkDevice(tc.d); err != nil {
			t.Fatal(err)
		}
		if tc.d.Kind() != tc.kind || tc.d.DeviceName() != "D" {
			t.Fatal(tc.d)
		}
		cp := device.Clone(tc.d)
		if err := checkDevice(cp); err != nil || cp.Kind() != tc.kind {
			t.Fatal(err, cp)
		}
	}
	source.Output = device.CurrentOutput
	vctrl.Output = device.CurrentOutput
	ictrl.Output = device.CurrentOutput
	behavior.Output = device.CurrentOutput
	for _, tc := range []struct {
		d    device.Device
		kind device.Kind
	}{{source, device.CurrentSource}, {vctrl, device.VCCS}, {ictrl, device.CCCS}, {behavior, device.BehavioralCurrentSource}} {
		if err := checkDevice(tc.d); err != nil || tc.d.Kind() != tc.kind {
			t.Fatal(err, tc.d)
		}
	}
	g := device.Clone(generic).(device.Generic)
	g.Parameters[0].Value = value.Number(2)
	g.Terminals[0].Name = "changed"
	g.Model.Name = "changed"
	sc := device.Clone(source).(device.IndependentSource)
	sc.AC.Magnitude = value.Number(2)
	sc.Waveform.(waveform.PWL).Points[0].Value = value.Number(3)
	cc := device.Clone(coupling).(device.InductorCoupling)
	cc.Inductors[0].Name = "changed"
	cc.Model.Name = "changed"
	sw := device.Clone(vs).(device.VoltageSwitch)
	sw.Model.Name = "changed"
	cw := device.Clone(cs).(device.CurrentSwitch)
	cw.Model.Name = "changed"
	if header.Parameters[0].Value != n || generic.Terminals[0].Name != "IN" || model.Name != "M" || source.AC.Magnitude != n || source.Waveform.(waveform.PWL).Points[0].Value != n || coupling.Inductors[0].Name != "L1" {
		t.Fatal("clone aliases original")
	}

	// Specialized devices cannot be represented using device.Generic.
	for _, k := range []device.Kind{device.VoltageSource, device.CurrentSource, device.VCVS, device.VCCS, device.CCVS, device.CCCS, device.BehavioralVoltageSource, device.BehavioralCurrentSource, device.MutualInductance, device.VoltageControlledSwitch, device.CurrentControlledSwitch} {
		var e *validation.ValidationError
		if err := checkDevice(device.Generic{Header: header, Type: k}); !errors.As(err, &e) || e.Path != validation.CircuitPath.Design().Device(0).Field("Type") {
			t.Fatal(k, err)
		}
	}
	if err := checkDevice(device.Generic{Header: header, Type: "custom.native"}); err != nil {
		t.Fatal(err)
	}
	badOutput := source
	badOutput.Output = device.InvalidOutput
	badWave := source
	badWave.Waveform = (*waveform.Pulse)(nil)
	badPWL := source
	badPWL.Waveform = waveform.PWL{Points: []waveform.Point{{Time: n}}}
	badNode := source
	badNode.Positive = reference.Net{}
	badControl := ictrl
	badControl.Control = reference.Branch{}
	badVoltage := vctrl
	badVoltage.ControlNegative = reference.Net{}
	badExpr := behavior
	badExpr.Expression = expression.Expression{}
	badCoupling := coupling
	badCoupling.Inductors = nil
	badSwitch := cs
	badSwitch.InitialState = device.SwitchState(255)
	for _, tc := range []struct {
		d    device.Device
		path validation.Path
	}{
		{badOutput, "Output"}, {badWave, "Waveform"}, {badPWL, "Waveform.Points[0].Value"},
		{badNode, "Positive.Name"}, {badControl, "Control.Device.Name"}, {badVoltage, "ControlNegative.Name"},
		{badExpr, "Expression"}, {badCoupling, "Inductors"}, {badSwitch, "InitialState"},
	} {
		var e *validation.ValidationError
		if err := checkDevice(tc.d); !errors.As(err, &e) || e.Path != validation.CircuitPath.Design().Device(0).Field(string(tc.path)) {
			t.Fatal(err, tc.path)
		}
	}
	type embedded struct{ device.Device }
	for _, d := range []device.Device{nil, (*device.IndependentSource)(nil), &source, embedded{source}} {
		var e *validation.ValidationError
		if err := checkDevice(d); !errors.As(err, &e) || e.Path != validation.CircuitPath.Design().Device(0) {
			t.Fatal(err)
		}
	}
}

func TestWalk(t *testing.T) {
	d := device.IndependentSource{Header: device.Header{Name: "V1", Parameters: []parameter.Parameter{parameter.Number("x", 1)}}, Output: device.VoltageOutput, Positive: reference.Net{Name: "IN"}, Negative: reference.Net{Name: "0"}, Waveform: waveform.PWL{Points: []waveform.Point{{Time: value.Number(0), Value: value.Number(5)}}}}
	root := validation.Path("Devices[2]")
	var paths []validation.Path
	if err := device.Walk(d, root, func(p validation.Path, v interface{}) error { paths = append(paths, p); return nil }); err != nil {
		t.Fatal(err)
	}
	want := []validation.Path{root, root.Parameter(0), root.Parameter(0).Field("Value"), root.Field("Positive"), root.Field("Negative"), root.Field("Waveform"), root.Field("Waveform").Index("Points", 0), root.Field("Waveform").Index("Points", 0).Field("Time"), root.Field("Waveform").Index("Points", 0).Field("Value")}
	if len(paths) != len(want) {
		t.Fatal(paths)
	}
	for i, p := range want {
		if paths[i] != p {
			t.Fatal(paths, want)
		}
	}
	stop := errors.New("stop")
	if err := device.Walk(d, root, func(validation.Path, interface{}) error { return stop }); !errors.Is(err, stop) {
		t.Fatal(err)
	}
	if device.Walk(d, root, nil) == nil {
		t.Fatal("nil visitor accepted")
	}
	// Walk permits incomplete but safely traversable declarations.
	d.Positive = reference.Net{}
	if err := device.Walk(d, root, func(validation.Path, interface{}) error { return nil }); err != nil {
		t.Fatal(err)
	}
	var e *validation.ValidationError
	if err := device.Walk((*device.IndependentSource)(nil), root, func(validation.Path, interface{}) error { t.Fatal("invalid dynamic device visited"); return nil }); !errors.As(err, &e) || e.Path != root {
		t.Fatal(err)
	}
}

func checkDevice(d device.Device) error {
	return hir.CheckIntegrity(hir.Program{Circuit: hir.Circuit{Design: hir.Design{Network: hir.Network{Devices: []device.Device{d}}}}})
}
