package frontend

import (
	"free-spice/pkg/compiler/frontend/resolver"
	"free-spice/pkg/compiler/frontend/source"
)

// Request specifies one source root (path or snapshot) and additional
// independent source libraries. For library-only input use PrepareLibraries.
type Request struct {
	Path      string
	Root      *source.Source
	Libraries []resolver.LibrarySource
}
