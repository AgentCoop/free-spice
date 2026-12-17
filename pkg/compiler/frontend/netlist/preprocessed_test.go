package netlist_test

import (
	"context"
	"testing"

	"free-spice/pkg/compiler/frontend/netlist"
	"free-spice/pkg/compiler/frontend/preprocessor"
	"free-spice/pkg/compiler/frontend/source"
)

func TestParsePreprocessed(t *testing.T) {
	ctx := context.Background()
	src := source.New("deck.cir", "My title\n+ orphan\nR1 A B 1k\n & TC=1 # comment\n.END\n")
	policy := preprocessor.Policy{FullLineComments: "#", InlineComments: "#", Continuation: '&'}
	// With a custom marker, '+' is ordinary input, not a continuation.
	prepared, err := preprocessor.Process(ctx, src, preprocessor.Options{FirstLineIsTitle: true, Policy: &policy})
	if err != nil {
		t.Fatal(err)
	}
	if len(prepared.Lines) != 3 || prepared.Lines[1].Text != "R1 A B 1k TC=1" {
		t.Fatal(prepared.Lines)
	}
	r, err := netlist.ParsePreprocessed(ctx, prepared, true)
	if err != nil {
		t.Fatal(err)
	}
	if r.Document.Title != "My title" || r.Document.Statements[1].Element.Name != "R1" || r.Document.Statements[1].Span.End.Line != 4 {
		t.Fatal(r.Document)
	}
	// Preprocessing diagnostics survive the handoff, even on a partial AST.
	prepared, err = preprocessor.Process(ctx, source.New("bad.cir", "+ orphan\n.END\n"), preprocessor.Options{})
	if err != nil {
		t.Fatal(err)
	}
	r, err = netlist.ParsePreprocessed(ctx, prepared, true)
	if err != nil || len(r.Diagnostics) != 1 || r.Diagnostics[0].Code != "orphan-continuation" {
		t.Fatal(r, err)
	}
}
