package catalog

import (
	"context"
	"errors"
	"testing"

	"free-spice/pkg/compiler/hir"
	"free-spice/pkg/compiler/hir/model"
	"free-spice/pkg/compiler/hir/parameter"
	"free-spice/pkg/compiler/hir/value"
)

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	m := &ModelDefinition{Name: "DFAST", Type: model.Diode, Parameters: []parameter.Parameter{parameter.Number("IS", 1e-9)}}
	if err := r.Register(Definition{Model: m}); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(Definition{Model: &ModelDefinition{Name: "dfast", Type: model.Diode}}); err == nil {
		t.Fatal("duplicate accepted")
	}
	if err := r.Register(Definition{Subcircuit: &hir.Subcircuit{Name: "dfast", Ports: hir.Ports("P", "N")}}); err != nil {
		t.Fatal(err)
	}
	m.Parameters[0].Value = value.Number(2)
	q := Query{Kind: ModelKind, Name: "dfast"}
	d, err := r.Resolve(context.Background(), q)
	if err != nil {
		t.Fatal(err)
	}
	if v, ok := value.AsNumber(d.Model.Parameters[0].Value); !ok || v != 1e-9 {
		t.Fatal("registration aliases parameters")
	}
	d.Model.Parameters[0].Value = value.Number(3)
	again, _ := r.Resolve(context.Background(), q)
	if v, ok := value.AsNumber(again.Model.Parameters[0].Value); !ok || v != 1e-9 {
		t.Fatal("lookup aliases parameters")
	}
}

func TestProviders(t *testing.T) {
	ctx := context.Background()
	q := Query{Kind: ModelKind, Name: "d1"}
	r := NewRegistry()
	fallback := ProviderFunc(func(context.Context, Query) (Definition, error) {
		return Definition{Model: &ModelDefinition{Name: "D1", Type: model.Diode}}, nil
	})
	if _, err := Resolve(ctx, q, r, fallback); err != nil {
		t.Fatal(err)
	}
	failure := errors.New("backend unavailable")
	bad := ProviderFunc(func(context.Context, Query) (Definition, error) { return Definition{}, failure })
	if _, err := Resolve(ctx, q, bad, fallback); !errors.Is(err, failure) {
		t.Fatalf("error masked: %v", err)
	}
	if _, err := Resolve(ctx, q, r); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing error: %v", err)
	}
}

func TestDefinitionQueryDoesNotValidatePayload(t *testing.T) {
	d := Definition{Model: &model.Model{Name: "D1", Type: model.Diode, Parameters: []parameter.Parameter{{Name: "IS"}}}}
	q, err := d.Query()
	if err != nil || q.Name != "D1" {
		t.Fatal(q, err)
	}
	if err := NewRegistry().Register(d); err == nil {
		t.Fatal("registry accepted invalid payload")
	}
	provider := ProviderFunc(func(context.Context, Query) (Definition, error) { return d, nil })
	if _, err := Resolve(context.Background(), q, provider); err == nil {
		t.Fatal("provider payload was not checked")
	}
}
