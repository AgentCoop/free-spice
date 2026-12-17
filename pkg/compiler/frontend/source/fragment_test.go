package source

import "testing"

func TestFragmentSlice(t *testing.T) {
	src := New("x", "ABC\n+ DEF")
	b := NewFragmentBuilder(src)
	b.Append(0, 3)
	b.AppendSynthetic(4, ' ')
	b.Append(6, 9)
	f := b.Build()
	if f.Text != "ABC DEF" {
		t.Fatal(f.Text)
	}
	g := f.Slice(2, 6)
	if g.Text != "C DE" || g.Span(2, 3).Start.Line != 2 || g.Span(2, 3).Start.Column != 3 {
		t.Fatal(g)
	}
	if p := f.Slice(4, 4).Span(0, 0).Start; p.Line != 2 || p.Column != 3 {
		t.Fatal(p)
	}
	b.Append(0, 1)
	if f.Text != "ABC DEF" || f.SourceMap().Len() != 7 {
		t.Fatal("snapshot changed")
	}
}
