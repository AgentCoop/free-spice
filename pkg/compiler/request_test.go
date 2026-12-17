package compiler_test

import (
	"context"
	"errors"
	"testing"

	"free-spice/pkg/compiler"
	"free-spice/pkg/compiler/hir"
	"free-spice/pkg/compiler/hir/parameter"
	"free-spice/pkg/compiler/hir/value"
)

func TestRequestIsolation(t *testing.T) {
	c := compiler.New()
	ctx := context.Background()
	program := &hir.Program{}
	req := compiler.Request{Program: program, Parameters: []parameter.Parameter{parameter.Number("X", 1)}}
	a, err := c.Prepare(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	req.Parameters[0].Value = value.Number(2)
	b, err := c.Prepare(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	got := a.Parameters()
	got[0].Value = value.Number(3)
	if n, _ := value.AsNumber(a.Parameters()[0].Value); n != 1 {
		t.Fatal("first request mutated")
	}
	if n, _ := value.AsNumber(b.Parameters()[0].Value); n != 2 {
		t.Fatal("second request mutated")
	}
	if _, err := c.Prepare(ctx, compiler.Request{Program: program, Parameters: []parameter.Parameter{{Name: "X"}}}); err == nil {
		t.Fatal("invalid override accepted")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := c.Prepare(cancelled, req); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
