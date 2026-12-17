package compiler

import (
	"free-spice/pkg/compiler/hir"
	"free-spice/pkg/compiler/hir/parameter"
)

// Request describes a complete structured program and per-compilation
// parameter overrides. It never contains source acquisition settings.
type Request struct {
	Program    *hir.Program
	Parameters []parameter.Parameter
}
