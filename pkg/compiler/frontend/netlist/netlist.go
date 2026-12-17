package netlist

import (
	"context"
	"free-spice/pkg/compiler/frontend/netlist/parser"
	"free-spice/pkg/compiler/frontend/preprocessor"
	"free-spice/pkg/compiler/frontend/source"
	"os"
)

// Options configures source parsing. It does not configure circuit semantics.
type Options = parser.Options
type Result = parser.Result

// Parse parses a source snapshot, preserving diagnostics and a partial AST.
func Parse(ctx context.Context, src *source.Source, options Options) (Result, error) {
	return parser.Parse(ctx, src, options)
}

// ParseString parses a named in-memory netlist.
func ParseString(ctx context.Context, name, text string, options Options) (Result, error) {
	return Parse(ctx, source.New(name, text), options)
}

// ParseFile reads and parses a single file. Include and library directives
// remain in the AST; the compiler's library resolver will expand them.
func ParseFile(ctx context.Context, path string, options Options) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return Result{}, err
	}
	return ParseString(ctx, path, string(b), options)
}

// ParsePreprocessed parses an already normalized source without running the
// preprocessor again. It preserves the preprocessing diagnostics.
func ParsePreprocessed(ctx context.Context, prepared preprocessor.Result, requireEnd bool) (Result, error) {
	return parser.ParsePreprocessed(ctx, prepared, requireEnd)
}
