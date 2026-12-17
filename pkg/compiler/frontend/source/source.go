// Package source manages source snapshots, mapped fragments and loading.
package source

import (
	"sort"
)

// Source holds an immutable snapshot of a file and its line index.
type Source struct {
	id    ID
	name  string
	text  string
	lines []int
}

func New(name, text string) *Source {
	s := &Source{name: name, text: text, lines: []int{0}}
	for i := 0; i < len(text); i++ {
		if text[i] == '\n' {
			s.lines = append(s.lines, i+1)
		}
	}
	return s
}

func (s *Source) ID() ID { return s.id }

func (s *Source) Name() string { return s.name }
func (s *Source) Text() string { return s.text }

// Position returns the physical location of an offset, clamped to the source.
func (s *Source) Position(offset int) Position {
	if offset < 0 {
		offset = 0
	}
	if offset > len(s.text) {
		offset = len(s.text)
	}
	n := sort.Search(len(s.lines), func(i int) bool { return s.lines[i] > offset }) - 1
	return Position{SourceID: s.id, File: s.name, Offset: offset, Line: n + 1, Column: offset - s.lines[n] + 1}
}

func (s *Source) Span(start, end int) Span {
	return Span{Start: s.Position(start), End: s.Position(end)}
}
