package frontend_test

import (
	"context"
	"free-spice/pkg/compiler/frontend"
	"free-spice/pkg/compiler/frontend/dialect/pspice"
	"free-spice/pkg/compiler/frontend/netlist"
	"free-spice/pkg/compiler/frontend/preprocessor"
	"free-spice/pkg/compiler/frontend/resolver"
	"free-spice/pkg/compiler/frontend/source"
	"testing"
)

func TestDialectPolicy(t *testing.T) {
	for _, opts := range [][]frontend.Option{
		{frontend.WithDialect(pspice.New())},
		{frontend.WithDialect(pspice.New()), frontend.WithResolutionOptions(resolver.Options{Root: netlist.Options{PreprocessorPolicy: &preprocessor.Policy{FullLineComments: "#"}}})},
	} {
		env, err := frontend.NewEnvironment(opts...)
		if err != nil {
			t.Fatal(err)
		}
		input := "* comment\n.END"
		if len(opts) == 2 {
			input = "# comment\n.END"
		}
		p, err := env.PrepareSource(context.Background(), source.New("x", input))
		if err != nil || len(p.Diagnostics) != 0 || len(p.Units[p.Root].Document.Statements) != 1 {
			t.Fatal(p, err)
		}
	}
}
