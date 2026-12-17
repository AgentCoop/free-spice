package normalize

import (
	"strings"

	"free-spice/pkg/compiler/frontend/netlist/ast"
	"free-spice/pkg/compiler/hir"
	"free-spice/pkg/compiler/hir/device"
	"free-spice/pkg/compiler/hir/parameter"
	"free-spice/pkg/compiler/hir/reference"
	"free-spice/pkg/compiler/hir/validation"
)

func (n *normalizer) elementProvenance(s ast.Statement, path validation.Path) {
	e := s.Element
	if len(s.Tokens) > 0 {
		n.provenance.Set(path.Field("Name"), s.Tokens[0].Span)
	}
	for i := range e.Nodes {
		if i+1 < len(s.Tokens) {
			n.provenance.Set(path.Terminal(i), s.Tokens[i+1].Span)
		}
	}

}

func (n *normalizer) instance(s ast.Statement, path validation.Path) hir.Instance {
	n.elementProvenance(s, path)
	e := s.Element

	if i := len(e.Nodes) + 1; i < len(s.Tokens) {
		n.provenance.Set(path.Field("Target"), s.Tokens[i].Span)
	}
	return hir.Instance{Name: e.Name, Target: reference.Subcircuit{Name: e.Target}, Terminals: reference.Nets(e.Nodes...), Arguments: n.parameters(e.Parameters, path, "Arguments")}
}

func (n *normalizer) device(s ast.Statement, path validation.Path) (device.Device, bool) {
	e, span := s.Element, s.Span
	if e.Prefix != "V" && e.Prefix != "I" {
		n.elementProvenance(s, path)
	} else if len(s.Tokens) > 0 {
		n.provenance.Set(path.Field("Name"), s.Tokens[0].Span)
	}
	d := device.Generic{Header: device.Header{Name: e.Name}, Terminals: reference.Nets(e.Nodes...)}
	switch e.Prefix {
	case "R", "C", "L":
		if len(e.Fields) != 1 || e.Value == nil {
			break
		}
		kinds := map[string]device.Kind{"R": device.Resistor, "C": device.Capacitor, "L": device.Inductor}
		keys := map[string]string{"R": "resistance", "C": "capacitance", "L": "inductance"}
		d.Type = kinds[e.Prefix]
		d.Parameters = []parameter.Parameter{n.parameter(keys[e.Prefix], e.Fields[0], path.Parameter(0))}
		return d, true
	case "V", "I":
		fields := e.Fields
		if len(fields) == 2 && strings.EqualFold(fields[0].Text, "DC") {
			fields = fields[1:]
		}
		if len(fields) != 1 {
			break
		}
		output := device.VoltageOutput
		if e.Prefix == "I" {
			output = device.CurrentOutput
		}
		if len(e.Nodes) != 2 {
			break
		}
		n.provenance.Set(path.Field("Positive"), s.Tokens[1].Span)
		n.provenance.Set(path.Field("Negative"), s.Tokens[2].Span)
		n.provenance.Set(path.Field("DC"), fields[0].Span)
		return device.IndependentSource{Header: d.Header, Output: output, Positive: reference.Net{Name: e.Nodes[0]}, Negative: reference.Net{Name: e.Nodes[1]}, DC: n.numericValue(fields[0].Text, fields[0].Span)}, true

	case "D", "M", "J":
		if len(e.Fields) != 1 {
			break
		}
		kinds := map[string]device.Kind{"D": device.Diode, "M": device.MOSFET, "J": device.JFET}
		d.Type = kinds[e.Prefix]
		d.Model = &reference.Model{Name: e.Fields[0].Text}
		n.provenance.Set(path.Field("Model"), e.Fields[0].Span)
		return d, true
	}
	n.fail(span, "unsupported device fields or element: "+e.Name)
	return nil, false
}
