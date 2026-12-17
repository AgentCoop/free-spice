package preprocessor

import (
	"context"
	"errors"
	"free-spice/pkg/compiler/frontend/source"
	"strings"
	"testing"
)

func TestProcessTitleAndMap(t *testing.T) {
	m := source.NewManager()
	src, err := m.Add(source.New("deck.cir", "\ufeff My RC deck\r\nR1 A B {A\r\n* comment\r\n  + B}; trailing\r\n.END"))
	if err != nil {
		t.Fatal(err)
	}
	r, err := Process(context.Background(), src, Options{FirstLineIsTitle: true})
	if err != nil || len(r.Diagnostics) != 0 || len(r.Lines) != 2 || r.Title != "My RC deck" {
		t.Fatalf("result: %+v %v", r, err)
	}
	l := r.Lines[0]
	if l.Text != "R1 A B {A B}" {
		t.Fatal(l.Text)
	}
	sm := l.SourceMap()
	seg := sm.Segments()
	if len(seg) != 3 || !seg[1].Synthetic || sm.Len() != len(l.Text) || sm.Source() != src {
		t.Fatal(seg)
	}
	if s := sm.Span(9, 10); s.Start.Line != 4 || s.Start.Column != 3 || s.Start.SourceID != src.ID() {
		t.Fatal(s)
	}
	if s := sm.Span(10, 11); s.Start.Line != 4 || s.Start.Column != 5 {
		t.Fatal(s)
	}
	if s := sm.Span(0, len(l.Text)); s.Start.Line != 2 || s.End.Line != 4 || s.End.Column != 7 {
		t.Fatal(s)
	}
	seg[0].PhysicalStart = 999
	if sm.Segments()[0].PhysicalStart == 999 {
		t.Fatal("source map was mutable")
	}
	if s := sm.Span(len(l.Text), len(l.Text)); s.Start.Column != 7 || s.Start != s.End {
		t.Fatal(s)
	}
}

func TestPolicy(t *testing.T) {
	p := Policy{FullLineComments: "#", InlineComments: "$", Continuation: '&'}
	r, err := Process(context.Background(), source.New("x", "# skip\nR1 A B {X$Y\n & Z} $ cut\n.INCLUDE \"a$b.lib\" $ cut\n* retained\n"), Options{Policy: &p})
	if err != nil || len(r.Diagnostics) != 0 || len(r.Lines) != 3 {
		t.Fatalf("%+v %v", r, err)
	}
	if r.Lines[0].Text != "R1 A B {X$Y Z}" || r.Lines[1].Text != ".INCLUDE \"a$b.lib\"" || r.Lines[2].Text != "* retained" {
		t.Fatal(r.Lines)
	}
	p = Policy{}
	r, err = Process(context.Background(), source.New("x", "* not stripped\n+ not folded\nR1 A B 1k ; preserved"), Options{Policy: &p})
	if err != nil || len(r.Lines) != 3 || len(r.Diagnostics) != 0 {
		t.Fatal(r, err)
	}
}

func TestContinuationAndComments(t *testing.T) {
	r, err := Process(context.Background(), source.New("x", "+ orphan\nR1 A B 1k\n+ ; ignored\n\n; comment\n+ TC=1\n"), Options{})
	if err != nil || len(r.Diagnostics) != 1 || r.Diagnostics[0].Code != "orphan-continuation" || len(r.Lines) != 1 || r.Lines[0].Text != "R1 A B 1k TC=1" {
		t.Fatal(r, err)
	}
	p := DefaultPolicy()
	p.ContinuationColumnOne = true
	r, err = Process(context.Background(), source.New("x", "A\n + B\n+ C"), Options{Policy: &p})
	if err != nil || len(r.Lines) != 2 || r.Lines[1].Text != "+ B C" {
		t.Fatal(r, err)
	}
}

func TestCancellationAndLongLine(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Process(ctx, source.New("x", "R1 A B 1k"), Options{}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := Process(context.Background(), nil, Options{}); err == nil {
		t.Fatal("nil source accepted")
	}
	text := "R1 A B 1k" + strings.Repeat("\n+ x", 10000)
	r, err := Process(context.Background(), source.New("x", text), Options{})
	if err != nil || len(r.Lines) != 1 || len(r.Lines[0].Text) != len("R1 A B 1k")+20000 || len(r.Lines[0].SourceMap().Segments()) != 20001 {
		t.Fatal("long continuation failed", err)
	}
}
