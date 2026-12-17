// Package provenance owns optional source attribution for normalized circuit and
// simulation occurrences and immutable expression nodes. It is never required by HIR
// validation or core compilation.
package provenance

import (
	"fmt"

	"free-spice/pkg/compiler/frontend/source"
	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/expression"
)

// Location associates a physical span with its immutable source snapshot.
// Source IDs alone are session-local and can collide across library imports.
type Location struct {
	Span   source.Span
	Source *source.Source
}

// Table belongs to a particular normalized circuit and simulation snapshot. It is mutable during
// normalization/composition, not safe for concurrent writes. A zero table
// is usable without a source manager (spans only).
type Table struct {
	sources      *source.Manager
	declarations map[validation.Path]Location
	expressions  map[expression.Expression][]Location
}

func New(sources *source.Manager) *Table { return &Table{sources: sources} }
func (t *Table) location(span source.Span) Location {
	l := Location{Span: span}
	if t.sources != nil && span.Start.SourceID != 0 {
		if s, ok := t.sources.Get(span.Start.SourceID); ok && s.Name() == span.Start.File {
			l.Source = s
		}
	}
	return l
}
func (t *Table) Set(path validation.Path, span source.Span) {
	if path == "" || span.Start.File == "" {
		return
	}
	if t.declarations == nil {
		t.declarations = make(map[validation.Path]Location)
	}
	t.declarations[path] = t.location(span)
}

// Lookup retrieves the exact occurrence without fallback.
func (t *Table) Lookup(path validation.Path) (Location, bool) {
	if t == nil {
		return Location{}, false
	}
	l, ok := t.declarations[path]
	return l, ok
}

// Resolve searches the occurrence and its ancestors. The returned path
// identifies the actual attribution, which may be less precise.
func (t *Table) Resolve(path validation.Path) (Location, validation.Path, bool) {
	for p := path; p != ""; p = p.Parent() {
		if l, ok := t.Lookup(p); ok {
			return l, p, true
		}
	}
	return Location{}, "", false
}

// Add records a source occurrence of an immutable expression node.
func (t *Table) Add(node expression.Expression, span source.Span) {
	if node.Kind() == expression.InvalidKind || span.Start.File == "" {
		return
	}
	if t.expressions == nil {
		t.expressions = make(map[expression.Expression][]Location)
	}
	t.expressions[node] = append(t.expressions[node], t.location(span))
}
func (t *Table) Locations(node expression.Expression) []Location {
	if t == nil {
		return nil
	}
	return append([]Location(nil), t.expressions[node]...)
}
func (t *Table) Spans(node expression.Expression) []source.Span {
	locations := t.Locations(node)
	var out []source.Span
	for _, l := range locations {
		out = append(out, l.Span)
	}
	return out
}

// AppendLibraries copies provenance from a library-only result into a
// destination whose Program.Modules are being appended at offset. It
// preserves source snapshots, including colliding session-local IDs.
// The caller must append the modules in their original order.
func (t *Table) AppendLibraries(offset int, other *Table) error {
	if t == nil || other == nil || t == other || offset < 0 {
		return fmt.Errorf("invalid library provenance composition")
	}
	pending := make(map[validation.Path]Location, len(other.declarations))
	for p, l := range other.declarations {
		index, ok := p.ModuleIndex()
		if !ok || index+offset < index {
			return fmt.Errorf("not a library occurrence: %s", p)
		}
		next, _ := p.RebaseModule(index + offset)
		if _, ok := t.Lookup(next); ok {
			return fmt.Errorf("duplicate provenance occurrence: %s", next)
		}
		pending[next] = l
	}
	if t.declarations == nil {
		t.declarations = make(map[validation.Path]Location)
	}
	for p, l := range pending {
		t.declarations[p] = l
	}
	if t.expressions == nil {
		t.expressions = make(map[expression.Expression][]Location)
	}
	for e, ls := range other.expressions {
		t.expressions[e] = append(t.expressions[e], ls...)
	}
	return nil
}
