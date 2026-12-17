// Package resolver discovers source dependencies without instantiating devices.
package resolver

import (
	"free-spice/pkg/compiler/frontend/diagnostic"
	"free-spice/pkg/compiler/frontend/netlist/ast"
	"free-spice/pkg/compiler/frontend/preprocessor"
	"free-spice/pkg/compiler/frontend/source"
)

type DependencyKind string

const (
	Include DependencyKind = "include"
	Library DependencyKind = "library"
)

// Dependency records every directive occurrence, even if its target was
// already parsed. To is zero for failed loads.
type Dependency struct {
	From     source.ID
	To       source.ID
	Kind     DependencyKind
	Path     string
	Location source.Span
}

type Unit struct {
	Source   *source.Source
	Prepared preprocessor.Result
	Document *ast.Document
}

// Graph preserves source documents and the dependency occurrence order.
// Textual includes are expanded in the root/import ASTs. Included-only units
// retain preprocessing results and have no independent Document. Scope merging
// and model binding are separate semantic operations.
type Graph struct {
	Root         source.ID
	Libraries    []source.ID
	Units        map[source.ID]Unit
	Dependencies []Dependency
	Sources      *source.Manager
	Diagnostics  diagnostic.List
}
