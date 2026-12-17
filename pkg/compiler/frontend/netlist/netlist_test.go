package netlist_test

import (
	"context"
	"strings"
	"testing"

	"free-spice/pkg/compiler/frontend/netlist"
	"free-spice/pkg/compiler/frontend/netlist/ast"
)

func TestParseHierarchy(t *testing.T) {
	text := `* example
.PARAM BASE=10k SCALE = 2
.SUBCKT FILTER IN OUT PARAMS: RVAL={BASE * SCALE}
R1 IN 1 {RVAL}
C1 1 OUT 100n
E1 OUT 0 VALUE={
+ IF(V(IN)>2.5, 5, 0)} ; comparator
.ENDS FILTER
X1 VIN VOUT FILTER PARAMS: RVAL=2k
.MODEL DFAST D(IS=1n)
.INCLUDE "models with spaces.lib"
.TRAN 1u 10m
.END
`
	result, err := netlist.ParseString(context.Background(), "test.cir", text, netlist.Options{RequireEnd: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Diagnostics) != 0 {
		t.Fatal(result.Diagnostics)
	}
	s := result.Document.Statements
	if len(s) != 7 {
		t.Fatalf("statements = %d", len(s))
	}
	if s[0].Parameters[1].Value.Text != "2" {
		t.Fatal(s[0])
	}
	sub := s[1].Subcircuit
	if sub.Name != "FILTER" || len(sub.Body) != 3 || sub.End == nil {
		t.Fatal(sub)
	}
	if sub.Body[0].Element.Nodes[1] != "1" {
		t.Fatal("numeric node lost")
	}
	tok := sub.Body[2].Tokens[len(sub.Body[2].Tokens)-1]
	if tok.Span.Start.Line != 6 || tok.Span.End.Line != 7 || !strings.Contains(tok.Text, "IF(V(IN)>2.5") {
		t.Fatal(tok)
	}
	if s[2].Element.Target != "FILTER" || s[2].Element.Parameters[0].Value.Text != "2k" {
		t.Fatal(s[2])
	}
	if s[3].Model.Type != "D" || s[3].Model.Fields[0].Text != "(IS=1n)" {
		t.Fatal(s[3])
	}
	if s[4].Include.Path != "models with spaces.lib" || s[5].Kind != ast.AnalysisKind || s[6].Kind != ast.EndKind {
		t.Fatal(s)
	}
}

func TestMalformed(t *testing.T) {
	cases := []struct{ text, code string }{
		{"+ orphan\n", "orphan-continuation"},
		{"R1 A\n", "invalid-element"},
		{"R1 A B {X\n", "unterminated-field"},
		{"R1 A B {X)\n", "unbalanced-group"},
		{".PARAM X=\n", "missing-value"},
		{".SUBCKT A P N\n.ENDS B\n", "mismatched-ends"},
		{".SUBCKT A P N\n", "unclosed-subcircuit"},
		{".ENDS\n", "orphan-ends"},
		{".END\nR1 A B 1k\n", "after-end"},
		{".TRAN 1u\n", "invalid-analysis"},
	}
	for _, tc := range cases {
		t.Run(tc.code, func(t *testing.T) {
			r, err := netlist.ParseString(context.Background(), "bad.cir", tc.text, netlist.Options{})
			if err != nil {
				t.Fatal(err)
			}
			for _, d := range r.Diagnostics {
				if d.Code == tc.code {
					return
				}
			}
			t.Fatalf("missing diagnostic %s: %v", tc.code, r.Diagnostics)
		})
	}
}

func TestTitleAndUnknown(t *testing.T) {
	r, err := netlist.ParseString(context.Background(), "test.cir", "RC circuit\r\nR1 1 0 1k\r\n.FUTURE 42\r\n", netlist.Options{FirstLineIsTitle: true, RequireEnd: true})
	if err != nil {
		t.Fatal(err)
	}
	if r.Document.Title != "RC circuit" || len(r.Document.Statements) != 2 || r.Document.Statements[1].Kind != ast.ExtensionKind {
		t.Fatal(r)
	}
	if !r.Diagnostics.HasErrors() || len(r.Diagnostics) != 2 {
		t.Fatal(r.Diagnostics)
	}
}

func FuzzParse(f *testing.F) {
	f.Add("R1 1 0 1k\n.END\n")
	f.Add(".SUBCKT A P N\n+ PARAMS: R=1k\n.ENDS\n")
	f.Fuzz(func(t *testing.T, text string) {
		r, err := netlist.ParseString(context.Background(), "fuzz", text, netlist.Options{})
		if err != nil || r.Document == nil {
			t.Fatalf("unexpected result: %v", err)
		}
	})
}
