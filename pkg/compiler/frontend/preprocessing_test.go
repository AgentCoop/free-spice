package frontend_test

import (
	"context"
	"testing"

	"free-spice/pkg/compiler/frontend"
	"free-spice/pkg/compiler/frontend/netlist"
	"free-spice/pkg/compiler/frontend/preprocessor"
	"free-spice/pkg/compiler/frontend/resolver"
	"free-spice/pkg/compiler/frontend/source"
)

func TestEnvironmentPreprocessingPolicy(t *testing.T) {
	policy := preprocessor.Policy{FullLineComments: "#", InlineComments: "#", Continuation: '&'}
	env, err := frontend.NewEnvironment(
		frontend.WithSourceLoader(source.NewMemoryLoader(map[string]string{
			"root.cir":  "Root title\n.INCLUDE lib/a.lib # note\nR1 A 0 1k\n & TC=1\n.END\n",
			"lib/a.lib": "# comment\n.MODEL D1 D(IS=1n) # note\n",
			"extra.lib": ".PARAM X=1 # note\n",
		})),
		frontend.WithLibraryFile("extra.lib"),
		frontend.WithResolutionOptions(resolver.Options{Root: netlist.Options{FirstLineIsTitle: true, RequireEnd: true, PreprocessorPolicy: &policy}}),
	)
	if err != nil {
		t.Fatal(err)
	}
	// Environment owns a policy snapshot, not the caller's pointer.
	policy = preprocessor.Policy{}
	p, err := env.PrepareFile(context.Background(), "root.cir")
	if err != nil {
		t.Fatal(err)
	}
	g := p
	if len(g.Diagnostics) != 0 || len(g.Units) != 3 || len(g.Dependencies) != 1 {
		t.Fatalf("graph: %+v", g)
	}
	if root := g.Units[g.Root].Document; root.Title != "Root title" || root.Statements[1].Raw != "R1 A 0 1k TC=1" {
		t.Fatal(root)
	}
	lib := g.Units[g.Dependencies[0].To]
	if lib.Document != nil || lib.Prepared.Title != "" || len(lib.Prepared.Lines) != 1 || g.Units[g.Root].Document.Statements[0].Model.Name != "D1" {
		t.Fatal(lib)
	}
	extra := g.Units[g.Libraries[0]].Document
	if extra.Title != "" || len(extra.Statements) != 1 || extra.Statements[0].Parameters[0].Value.Text != "1" {
		t.Fatal(extra)
	}
}
