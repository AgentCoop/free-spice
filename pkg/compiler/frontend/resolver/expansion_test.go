package resolver

import (
	"context"
	"free-spice/pkg/compiler/frontend/netlist"
	"free-spice/pkg/compiler/frontend/source"
	"testing"
)

func TestTextualIncludes(t *testing.T) {
	l := source.NewMemoryLoader(map[string]string{
		"main.cir":   ".SUBCKT F A B\n.INCLUDE body.inc\nX1 IN OUT F\n.INCLUDE repeat.inc\n.INCLUDE repeat.inc\n.END\n",
		"body.inc":   "R1 A B {BASE *\n+ 2}\n.ENDS F\n",
		"repeat.inc": ".PARAM BASE=1k\n",
	})
	g, err := New(l, Options{Root: netlist.Options{RequireEnd: true}}).ResolveFile(context.Background(), "main.cir")
	if err != nil || len(g.Diagnostics) != 0 {
		t.Fatal(g, err)
	}
	doc := g.Units[g.Root].Document
	if len(doc.Statements) != 5 || len(doc.Statements[0].Subcircuit.Body) != 1 {
		t.Fatal(doc)
	}
	r := doc.Statements[0].Subcircuit.Body[0]
	if r.Span.Start.File != "body.inc" || r.Span.Start.SourceID != g.Dependencies[0].To {
		t.Fatal(r.Span)
	}
	f := r.Element.Value.Fragment
	if f.Text != "{BASE * 2}" || f.Span(8, 9).Start.Line != 2 {
		t.Fatal(f)
	}
	if g.Units[g.Dependencies[0].To].Document != nil {
		t.Fatal("included fragment was parsed independently")
	}
	if g.Dependencies[1].To != g.Dependencies[2].To {
		t.Fatal("repeated source not reused")
	}
}

func TestExpansionLimit(t *testing.T) {
	l := source.NewMemoryLoader(map[string]string{"main": ".INCLUDE child\n.END", "child": "R1 1 0 1k\nR2 2 0 1k"})
	if _, err := New(l, Options{MaxExpandedLines: 2}).ResolveFile(context.Background(), "main"); err == nil {
		t.Fatal("limit not enforced")
	}
}
