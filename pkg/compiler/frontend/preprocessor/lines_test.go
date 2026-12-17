package preprocessor

import (
	"free-spice/pkg/compiler/frontend/source"
	"testing"
)

func TestPhysicalMapping(t *testing.T) {
	src := source.New("test", "\ufeff* comment\r\n R1 A B {A\r\n  + B}; comment\r\n")
	lines, ds := Lines(src, false)
	if len(ds) != 0 || len(lines) != 1 {
		t.Fatalf("lines=%v diagnostics=%v", lines, ds)
	}
	l := lines[0]
	if l.Text != "R1 A B {A B}" {
		t.Fatalf("text=%q", l.Text)
	}
	i := len(l.Text) - 2
	s := l.Span(i, i+1)
	if s.Start.Line != 3 || s.Start.Column != 5 || s.End.Column != 6 {
		t.Fatalf("span=%+v", s)
	}
}
