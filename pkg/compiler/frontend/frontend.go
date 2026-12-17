package frontend

import (
	"context"
	"fmt"

	"free-spice/pkg/compiler/frontend/resolver"
	"free-spice/pkg/compiler/frontend/source"
)

// Prepare resolves source dependencies and builds contextual netlist ASTs.
func Prepare(ctx context.Context, loader source.Loader, opt resolver.Options, req Request) (*resolver.Graph, error) {
	if (req.Path == "") == (req.Root == nil) {
		return nil, fmt.Errorf("frontend request requires exactly one root path or source")
	}
	r := resolver.New(loader, opt)
	if req.Root != nil {
		return r.ResolveSource(ctx, req.Root, req.Libraries...)
	}
	return r.ResolveFile(ctx, req.Path, req.Libraries...)
}

// Prepare resolves source input with the reusable frontend configuration.
func (e *Environment) Prepare(ctx context.Context, req Request) (*resolver.Graph, error) {
	req.Libraries = append(append([]resolver.LibrarySource(nil), e.libraries...), req.Libraries...)
	return Prepare(ctx, e.loader, e.resolution, req)
}

func (e *Environment) PrepareFile(ctx context.Context, path string) (*resolver.Graph, error) {
	return e.Prepare(ctx, Request{Path: path})
}

func (e *Environment) PrepareSource(ctx context.Context, src *source.Source) (*resolver.Graph, error) {
	return e.Prepare(ctx, Request{Root: src})
}

// PrepareLibraries resolves independent source library roots without
// manufacturing a dummy netlist for programmatic circuit construction.
func (e *Environment) PrepareLibraries(ctx context.Context, libraries ...resolver.LibrarySource) (*resolver.Graph, error) {
	all := append(append([]resolver.LibrarySource(nil), e.libraries...), libraries...)
	return resolver.New(e.loader, e.resolution).ResolveLibraries(ctx, all...)
}
