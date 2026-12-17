package source

import "sort"

// Segment maps logical bytes to original physical bytes. Synthetic bytes
// (such as a continuation separator) are explicitly marked.
type Segment struct {
	LogicalStart, LogicalEnd   int
	PhysicalStart, PhysicalEnd int
	Synthetic                  bool
}

// SourceMap is an immutable mapping within one source snapshot.
type SourceMap struct {
	src      *Source
	segments []Segment
	length   int
	anchor   int
}

func (m SourceMap) Source() *Source     { return m.src }
func (m SourceMap) Len() int            { return m.length }
func (m SourceMap) Segments() []Segment { return append([]Segment(nil), m.segments...) }

func (m SourceMap) bounds(start, end int) (int, int) {
	if start < 0 {
		start = 0
	}
	if start > m.length {
		start = m.length
	}
	if end < start {
		end = start
	}
	if end > m.length {
		end = m.length
	}
	return start, end
}
func (m SourceMap) offset(i int) int {
	j := sort.Search(len(m.segments), func(j int) bool { return m.segments[j].LogicalEnd > i })
	s := m.segments[j]
	return s.PhysicalStart + i - s.LogicalStart
}
func (m SourceMap) point(i int) int {
	if m.length == 0 {
		return m.anchor
	}
	if i == m.length {
		return m.segments[len(m.segments)-1].PhysicalEnd
	}
	return m.offset(i)
}
func (m SourceMap) Span(start, end int) Span {
	if m.src == nil {
		return Span{}
	}
	start, end = m.bounds(start, end)
	if start == end {
		p := m.point(start)
		return m.src.Span(p, p)
	}
	return m.src.Span(m.offset(start), m.offset(end-1)+1)
}
func (m SourceMap) Slice(start, end int) SourceMap {
	start, end = m.bounds(start, end)
	out := SourceMap{src: m.src, length: end - start, anchor: m.point(start)}
	if start == end {
		return out
	}
	for i := sort.Search(len(m.segments), func(i int) bool { return m.segments[i].LogicalEnd > start }); i < len(m.segments); i++ {
		s := m.segments[i]
		if s.LogicalStart >= end {
			break
		}
		a, b := s.LogicalStart, s.LogicalEnd
		if a < start {
			a = start
		}
		if b > end {
			b = end
		}
		out.segments = append(out.segments, Segment{LogicalStart: a - start, LogicalEnd: b - start, PhysicalStart: s.PhysicalStart + a - s.LogicalStart, PhysicalEnd: s.PhysicalStart + b - s.LogicalStart, Synthetic: s.Synthetic})
	}
	return out
}

// Fragment carries normalized text and its precise physical provenance.
// Use a builder or PhysicalFragment to construct mapped text.
type Fragment struct {
	Text    string
	mapping SourceMap
}

func (f Fragment) SourceMap() SourceMap     { return f.mapping }
func (f Fragment) Span(start, end int) Span { return f.mapping.Span(start, end) }
func (f Fragment) Slice(start, end int) Fragment {
	if f.mapping.Source() == nil {
		return Fragment{}
	}
	start, end = f.mapping.bounds(start, end)
	return Fragment{Text: f.Text[start:end], mapping: f.mapping.Slice(start, end)}
}

// FragmentBuilder accumulates a logical fragment from one physical source.
// Build transfers an immutable snapshot; subsequent appends do not change it.
type FragmentBuilder struct {
	src     *Source
	text    []byte
	mapping SourceMap
}

func NewFragmentBuilder(src *Source) *FragmentBuilder {
	return &FragmentBuilder{src: src, mapping: SourceMap{src: src}}
}
func (b *FragmentBuilder) Len() int { return len(b.text) }
func (b *FragmentBuilder) add(start, end int, text string, synthetic bool) {
	if start < 0 || end < start || end > len(b.src.Text()) || len(text) != end-start {
		panic("invalid fragment range")
	}
	if len(text) == 0 {
		return
	}
	n := b.mapping.length
	b.mapping.segments = append(b.mapping.segments, Segment{LogicalStart: n, LogicalEnd: n + len(text), PhysicalStart: start, PhysicalEnd: end, Synthetic: synthetic})
	b.mapping.length += len(text)
	b.text = append(b.text, text...)
}
func (b *FragmentBuilder) Append(start, end int) { b.add(start, end, b.src.Text()[start:end], false) }
func (b *FragmentBuilder) AppendSynthetic(offset int, value byte) {
	b.add(offset, offset+1, string([]byte{value}), true)
}
func (b *FragmentBuilder) Build() Fragment {
	m := b.mapping
	m.segments = append([]Segment(nil), m.segments...)
	return Fragment{Text: string(b.text), mapping: m}
}
func PhysicalFragment(src *Source, start, end int) Fragment {
	b := NewFragmentBuilder(src)
	b.mapping.anchor = start
	b.Append(start, end)
	return b.Build()
}
