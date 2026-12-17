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
	"free-spice/pkg/expression"
)

func TestSourceIndependentExpressions(t *testing.T) {
	ctx := context.Background()
	tree := expression.Add(expression.Multiply(expression.Var("BASE"), expression.Const(2)), expression.Const(100))
	md := model.Model{Name: "DFAST", Type: model.Diode, Parameters: []parameter.Parameter{{Name: "N", Value: value.Expression(expression.Var("IDEALITY"))}}}
	c := compiler.New()
	root := &hir.Circuit{Name: "programmatic", Design: hir.Design{Scope: hir.Scope{Parameters: []parameter.Parameter{parameter.Number("BASE", 1000)}, Functions: []hir.Function{{Name: "SCALE", Arguments: hir.FunctionArguments("X"), Body: expression.Multiply(expression.Var("X"), expression.Const(2))}}}, Network: hir.Network{Devices: []device.Device{device.Generic{Header: device.Header{Name: "R1", Parameters: []parameter.Parameter{{Name: "resistance", Value: value.Expression(tree)}}}, Type: device.Resistor, Terminals: reference.Nets("IN", "0")}}}}}
	program := &hir.Program{Circuit: *root, Modules: []hir.Module{{Name: "external", Scope: hir.Scope{Models: []model.Model{md}}}}}
	p, err := c.Prepare(ctx, compiler.Request{Program: program})
	if err != nil {
		t.Fatal(err)
	}
	got := p.Program().Circuit
	node, ok := value.AsExpression(got.Design.Network.Devices[0].(device.Generic).Parameters[0].Value)
	if !ok || node != tree {
		t.Fatal("expression identity not preserved")
	}
	if got.Design.Scope.Functions[0].Arguments[0].Name != "X" {
		t.Fatal("function argument lost")
	}
	root.Design.Scope.Functions[0].Arguments[0].Name = "changed"
	if p.Program().Circuit.Design.Scope.Functions[0].Arguments[0].Name != "X" {
		t.Fatal("prepared arguments alias input")
	}
	body := got.Design.Scope.Functions[0].Body
	if body.Kind() != expression.BinaryKind {
		t.Fatal("function body lost")
	}
	node, ok = value.AsExpression(p.Program().Modules[0].Scope.Models[0].Parameters[0].Value)
	if name, _ := node.Name(); !ok || name != "IDEALITY" {
		t.Fatal("model expression lost")
	}
	root.Design.Network.Devices[0] = device.Generic{Header: device.Header{Name: "R1", Parameters: []parameter.Parameter{{Name: "resistance", Value: value.Expression(expression.Expression{})}}}, Type: device.Resistor}
	program.Circuit = *root
	if _, err := c.Prepare(ctx, compiler.Request{Program: program}); err == nil {
		t.Fatal("invalid expression accepted")
	}
}
