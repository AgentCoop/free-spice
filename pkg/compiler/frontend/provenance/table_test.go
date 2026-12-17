package provenance

import (
	"testing"

	"free-spice/pkg/compiler/frontend/source"
	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/diagnostic"
	"free-spice/pkg/expression"
)

func TestLookupAndEnrich(t *testing.T) {
	src := source.New("deck", "D1 A 0 MD")
	p := validation.CircuitPath.Design().Model(0)
	var table Table
	table.Set(p, src.Span(0, 9))
	table.Set(p.Field("Model"), src.Span(7, 9))
	d := diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "undefined-model", Message: "missing model MD", Subject: p.Field("Model").Field("Name")}
	l, actual, ok := table.Resolve(d.Subject)
	if !ok || actual != p.Field("Model") || l.Span.Start.Column != 8 {
		t.Fatal(l, actual, ok)
	}
	enriched := table.Enrich(d)
	if enriched.Span.Start.Column != 8 || enriched.Core() != d {
		t.Fatal(enriched)
	}
	if _, _, ok := table.Resolve(validation.ModulePath(1).Model(0)); ok {
		t.Fatal("incorrect attribution across roots")
	}
	var absent *Table
	if got := absent.Enrich(d); got.Span.Start.File != "" || got.String() != d.String() {
		t.Fatal(got)
	}
}
func TestLibraryComposition(t *testing.T) {
	a, b := source.NewManager(), source.NewManager()
	sa, _ := a.Add(source.New("same.lib", "R1 A B 1k"))
	sb, _ := b.Add(source.New("same.lib", "R2 C D 2k"))
	if sa.ID() != sb.ID() {
		t.Fatal("expected session-local ID collision")
	}
	t1, t2 := New(a), New(b)
	p := validation.ModulePath(0).Model(0)
	t1.Set(p, sa.Span(0, 9))
	t2.Set(p, sb.Span(0, 9))
	e := expression.Var("X")
	t2.Add(e, sb.Span(0, 1))
	if err := t1.AppendLibraries(1, t2); err != nil {
		t.Fatal(err)
	}
	l, ok := t1.Lookup(validation.ModulePath(1).Model(0))
	if !ok || l.Source != sb {
		t.Fatal(l)
	}
	original, _ := t1.Lookup(p)
	if original.Source != sa {
		t.Fatal(original)
	}
	if got := t1.Locations(e); len(got) != 1 || got[0].Source != sb {
		t.Fatal(got)
	}
	if err := t1.AppendLibraries(1, t2); err == nil {
		t.Fatal("duplicate merge accepted")
	}
	if len(t1.Locations(e)) != 1 {
		t.Fatal("failed merge mutated expressions")
	}
	if _, ok := t2.Lookup(validation.ModulePath(1).Model(0)); ok {
		t.Fatal("input table mutated")
	}
}
