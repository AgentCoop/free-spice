package catalog

import (
	"context"
	"testing"

	"free-spice/pkg/compiler/hir/model"
)

func TestModelFormulationOwnership(t *testing.T) {
	ctx := context.Background()
	r := NewRegistry()
	m := model.Model{Name: "MPOWER", Type: model.NMOS, Formulation: model.BSIM4Formulation}
	if err := r.Register(Definition{Model: &m}); err != nil {
		t.Fatal(err)
	}
	m.Formulation = model.MOS1Formulation
	q := Query{Kind: ModelKind, Name: "MPOWER"}
	d, err := r.Resolve(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	if d.Model.Formulation != model.BSIM4Formulation {
		t.Fatal("registration lost formulation")
	}
	d.Model.Formulation = model.MOS3Formulation
	d, err = r.Resolve(ctx, q)
	if err != nil {
		t.Fatal(err)
	}
	if d.Model.Formulation != model.BSIM4Formulation {
		t.Fatal("lookup changed registered formulation")
	}
}
