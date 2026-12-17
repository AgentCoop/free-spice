// Package compiler prepares source-independent programs for semantic
// compilation. Semantic binding, elaboration and topology are future stages.
package compiler

import (
	"context"
	"fmt"

	"free-spice/pkg/compiler/hir"
	"free-spice/pkg/compiler/hir/parameter"
)

// Compiler operates on structured programs only.
type Compiler struct{}

// New constructs a compiler. Native device registries and compilation
// policies can be introduced when their consuming stages are implemented.
func New() *Compiler { return &Compiler{} }

// Prepare validates and snapshots a complete program. It is not numerical
// compilation and does not resolve symbols or evaluate parameters.
func (c *Compiler) Prepare(ctx context.Context, req Request) (*Preparation, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if req.Program == nil {
		return nil, fmt.Errorf("compiler request requires a program")
	}
	if err := hir.CheckIntegrity(*req.Program); err != nil {
		return nil, err
	}
	if err := parameter.ValidateAll(req.Parameters); err != nil {
		return nil, err
	}
	p := &Preparation{program: req.Program.Clone(), parameters: parameter.Clone(req.Parameters)}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return p, nil
}
