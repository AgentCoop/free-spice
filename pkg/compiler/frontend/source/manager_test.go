package source

import (
	"context"
	"testing"
	"testing/fstest"
)

func TestManagerSnapshots(t *testing.T) {
	m := NewManager()
	a, err := m.Add(New("main.cir", "R1 1 0 1k"))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := m.Add(New("main.cir", "R1 1 0 1k"))
	c, _ := m.Add(New("main.cir", "R1 1 0 2k"))
	if a != b || a.ID() == c.ID() || a.Position(0).SourceID != a.ID() {
		t.Fatal("snapshot identity")
	}
	old, _ := m.Get(a.ID())
	if old.Text() != "R1 1 0 1k" {
		t.Fatal("old snapshot changed")
	}
}

func TestLoaders(t *testing.T) {
	ctx := context.Background()
	for _, l := range []Loader{
		NewMemoryLoader(map[string]string{"models/a.lib": "a"}),
		NewFSLoader(fstest.MapFS{"models/a.lib": &fstest.MapFile{Data: []byte("a")}}),
	} {
		s, err := l.Load(ctx, Request{Parent: New("project/main.cir", ""), Path: "../models/a.lib"})
		if err != nil || s.Name() != "models/a.lib" || s.Text() != "a" {
			t.Fatalf("load: %v %v", s, err)
		}
		for _, p := range []string{"../../outside", "/etc/passwd", "C:\\a", ""} {
			if _, err := l.Load(ctx, Request{Parent: New("project/main.cir", ""), Path: p}); err == nil {
				t.Errorf("accepted %q", p)
			}
		}
	}
}
