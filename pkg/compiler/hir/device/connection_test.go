package device

import (
	"free-spice/pkg/compiler/hir/parameter"
	"free-spice/pkg/compiler/hir/reference"
	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/compiler/hir/value"
	"testing"
)

func TestInspection(t *testing.T) {
	h := Header{Name: "D", Parameters: []parameter.Parameter{parameter.Number("R", 1)}}
	p, n, c := reference.Net{Name: "OUT"}, reference.Ground(), reference.Net{Name: "IN"}
	b := reference.Branch{Device: reference.Device{Name: "V1"}}
	for _, tc := range []struct {
		d     Device
		paths []validation.Path
	}{
		{Generic{Header: h, Type: Resistor, Terminals: reference.Nets("OUT", "0")}, []validation.Path{"Terminals[0]", "Terminals[1]"}},
		{IndependentSource{Header: h, Positive: p, Negative: n}, []validation.Path{"Positive", "Negative"}},
		{VoltageControlledSource{Header: h, Positive: p, Negative: n, ControlPositive: c, ControlNegative: n}, []validation.Path{"Positive", "Negative", "ControlPositive", "ControlNegative"}},
		{CurrentControlledSource{Header: h, Positive: p, Negative: n, Control: b}, []validation.Path{"Positive", "Negative"}},
		{BehavioralSource{Header: h, Positive: p, Negative: n}, []validation.Path{"Positive", "Negative"}},
		{VoltageSwitch{Header: h, Positive: p, Negative: n, ControlPositive: c, ControlNegative: n}, []validation.Path{"Positive", "Negative", "ControlPositive", "ControlNegative"}},
		{CurrentSwitch{Header: h, Positive: p, Negative: n, Control: b}, []validation.Path{"Positive", "Negative"}},
		{InductorCoupling{Header: h}, nil},
	} {
		ps := tc.d.DeviceParameters()
		ps[0].Value = value.Number(99)
		if tc.d.DeviceParameters()[0].Value != value.Number(1) {
			t.Fatal("parameters aliased")
		}
		d, ok := tc.d.(ConnectedDevice)
		if !ok {
			if len(tc.paths) != 0 {
				t.Fatal("missing connection capability")
			}
			continue
		}
		cs := d.Connections()
		if len(cs) != len(tc.paths) {
			t.Fatal(cs, tc.paths)
		}
		for i, path := range tc.paths {
			if cs[i].Path != path {
				t.Fatal(cs)
			}
			if _, ok := d.(Generic); ok && cs[i].Role != "" {
				t.Fatal("generic role invented")
			}
		}
		cs[0].Net.Name = "changed"
		if d.Connections()[0].Net.Name != "OUT" {
			t.Fatal("connections aliased")
		}
	}
}
