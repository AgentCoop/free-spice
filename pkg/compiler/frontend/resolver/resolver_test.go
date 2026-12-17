package resolver

import (
	"context"
	"free-spice/pkg/compiler/frontend/netlist"
	"free-spice/pkg/compiler/frontend/source"
	"testing"
)

func TestGraph(t *testing.T) {
	l := source.NewMemoryLoader(map[string]string{
		"main.cir":   ".INCLUDE \"lib/a.lib\"\n.LIB lib/a.lib\n.END\n",
		"lib/a.lib":  ".INCLUDE ../common.inc\n.MODEL D1 D(IS=1n)\n",
		"common.inc": ".PARAM X=1\n",
		"extra.lib":  ".MODEL D2 D(IS=2n)\n",
	})
	g, err := New(l, Options{Root: netlist.Options{RequireEnd: true}}).ResolveFile(context.Background(), "main.cir", LibrarySource{Path: "extra.lib"})
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Units) != 4 || len(g.Dependencies) != 4 || len(g.Libraries) != 1 || len(g.Diagnostics) != 0 {
		t.Fatalf("graph: %+v", g)
	}
	if g.Dependencies[0].To != g.Dependencies[2].To {
		t.Fatal("repeated include not interned")
	}
	if g.Dependencies[0].Location.Start.SourceID != g.Root {
		t.Fatal("missing source identity")
	}
}

func TestDiagnostics(t *testing.T) {
	l := source.NewMemoryLoader(map[string]string{"main.cir": ".INCLUDE a.lib\n.INCLUDE missing.lib\n.LIB file.lib FAST\n.END\n", "a.lib": ".INCLUDE main.cir\n"})
	g, err := New(l, Options{}).ResolveFile(context.Background(), "main.cir")
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"source-cycle", "source-load", "unsupported-library-section"} {
		found := false
		for _, d := range g.Diagnostics {
			if d.Code == code {
				found = true
			}
		}
		if !found {
			t.Errorf("missing %s: %v", code, g.Diagnostics)
		}
	}
}
