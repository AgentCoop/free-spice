package catalog

import (
	"context"
	"testing"

	"free-spice/pkg/compiler/hir"
	"free-spice/pkg/compiler/hir/model"
	"free-spice/pkg/compiler/hir/parameter"
	"free-spice/pkg/compiler/hir/value"
)

func TestResolveModule(t *testing.T) {
	ctx := context.Background()
	r := NewRegistry()
	md := model.Model{Name: "DFAST", Type: model.Diode, Parameters: []parameter.Parameter{parameter.Number("IS", 1e-9)}}
	if err := r.Register(Definition{Model: &md}); err != nil {
		t.Fatal(err)
	}
	fallback := ProviderFunc(func(ctx context.Context, q Query) (Definition, error) {
		return Definition{Subcircuit: &hir.Subcircuit{Name: q.Name}}, nil
	})
	queries := []Query{{Kind: ModelKind, Name: "dfast"}, {Kind: SubcircuitKind, Name: "FILTER"}}
	m, err := ResolveModule(ctx, "external", queries, r, fallback)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Scope.Models) != 1 || len(m.Scope.Subcircuits) != 1 || m.Scope.Models[0].Name != "DFAST" || m.Scope.Subcircuits[0].Name != "FILTER" {
		t.Fatal(m)
	}
	m.Scope.Models[0].Parameters[0].Value = value.Number(2)
	d, err := r.Resolve(ctx, queries[0])
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := value.AsNumber(d.Model.Parameters[0].Value); n != 1e-9 {
		t.Fatal("registry aliases module")
	}
	if _, err := ResolveModule(ctx, "external", []Query{queries[0], queries[0]}, r); err == nil {
		t.Fatal("duplicate query")
	}
	if _, err := ResolveModule(ctx, "external", []Query{queries[1]}, r); err == nil {
		t.Fatal("missing query")
	}
}
