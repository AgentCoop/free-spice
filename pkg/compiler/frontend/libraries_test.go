package frontend_test

import (
	"context"
	"testing"

	"free-spice/pkg/compiler/frontend"
	"free-spice/pkg/compiler/frontend/source"
)

func TestPrepareWithExternalLibraries(t *testing.T) {
	ctx := context.Background()
	env, err := frontend.NewEnvironment(
		frontend.WithSourceLoader(source.NewMemoryLoader(map[string]string{
			"main.cir":       "D1 A 0 CUSTOM\nX1 A 0 FILTER\n.END\n",
			"lib/diodes.lib": ".MODEL DFAST D(IS=1n)\n",
		})),
		frontend.WithLibraryFile("lib/diodes.lib"),
		frontend.WithLibrarySource(source.New("virtual.lib", ".MODEL DSLOW D(IS=2n)\n")),
	)
	if err != nil {
		t.Fatal(err)
	}
	c := env
	a, err := c.PrepareFile(ctx, "main.cir")
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Units) != 3 || len(a.Libraries) != 2 || len(a.Diagnostics) != 0 {
		t.Fatal(a)
	}
	b, err := c.PrepareFile(ctx, "main.cir")
	if err != nil {
		t.Fatal(err)
	}
	if a == b || a.Sources == b.Sources {
		t.Fatal("sessions share mutable source graph")
	}
}
