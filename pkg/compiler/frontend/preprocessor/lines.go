package preprocessor

import (
	"context"
	"free-spice/pkg/compiler/frontend/diagnostic"
	"free-spice/pkg/compiler/frontend/source"
)

// Line is a mapped logical source fragment.
type Line = source.Fragment

// Lines is the compatibility helper for default single-source preprocessing.
// Prefer Process for configurable policies, title information and cancellation.
func Lines(src *source.Source, skipTitle bool) ([]Line, diagnostic.List) {
	r, err := Process(context.Background(), src, Options{FirstLineIsTitle: skipTitle})
	if err != nil {
		return nil, diagnostic.List{{Severity: diagnostic.Error, Code: "preprocess-source", Message: err.Error()}}
	}
	return r.Lines, r.Diagnostics
}
