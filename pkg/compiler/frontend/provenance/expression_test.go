package provenance

import (
	"free-spice/pkg/compiler/frontend/source"
	"free-spice/pkg/expression"
	"testing"
)

func TestProvenance(t *testing.T) {
	src := source.New("deck", "X + X")
	x := expression.Var("X")
	var p Table
	p.Add(x, src.Span(0, 1))
	p.Add(x, src.Span(4, 5))
	spans := p.Spans(x)
	if len(spans) != 2 || spans[1].Start.Column != 5 {
		t.Fatal(spans)
	}
	spans[0] = source.Span{}
	if p.Spans(x)[0].Start.File != "deck" {
		t.Fatal("mutable provenance returned")
	}
	if len(p.Spans(expression.Var("X"))) != 0 {
		t.Fatal("identity confused with equivalence")
	}
}
