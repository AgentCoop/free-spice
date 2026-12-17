package provenance

import (
	frontenddiag "free-spice/pkg/compiler/frontend/diagnostic"
	"free-spice/pkg/compiler/frontend/source"
	"free-spice/pkg/diagnostic"
)

// Enrich attaches the best available source location without changing the
// original semantic diagnostic or requiring provenance to exist.
func (t *Table) Enrich(d diagnostic.Diagnostic) frontenddiag.Diagnostic {
	l, _, ok := t.Resolve(d.Subject)
	if !ok {
		return frontenddiag.FromCore(d, source.Span{})
	}
	return frontenddiag.FromCore(d, l.Span)
}
