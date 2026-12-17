package resolver

import (
	"context"
	"fmt"

	"free-spice/pkg/compiler/frontend/diagnostic"
	"free-spice/pkg/compiler/frontend/netlist"
	"free-spice/pkg/compiler/frontend/source"
)

type Options struct {
	Root netlist.Options
	// MaxDepth limits recursive dependency traversal; zero uses 128.
	MaxDepth int
	// MaxExpandedLines bounds work across repeated includes; zero uses 1000000.
	MaxExpandedLines int
}

// LibrarySource is an additional externally supplied compilation root.
// Set exactly one of Path or Source.
type LibrarySource struct {
	Path   string
	Source *source.Source
}

type Resolver struct {
	loader  source.Loader
	options Options
}

func New(loader source.Loader, options Options) *Resolver {
	if options.MaxDepth <= 0 {
		options.MaxDepth = 128
	}
	if options.MaxExpandedLines <= 0 {
		options.MaxExpandedLines = 1000000
	}
	if options.Root.PreprocessorPolicy != nil {
		policy := *options.Root.PreprocessorPolicy
		options.Root.PreprocessorPolicy = &policy
	}
	return &Resolver{loader: loader, options: options}
}

type requestKey struct {
	parent source.ID
	path   string
}
type session struct {
	resolver *Resolver
	graph    *Graph
	active   map[source.ID]bool
	stack    []source.ID
	loaded   map[requestKey]*source.Source
	expanded int
}

func (r *Resolver) ResolveFile(ctx context.Context, path string, libraries ...LibrarySource) (*Graph, error) {
	if r.loader == nil {
		return nil, fmt.Errorf("source loader required")
	}
	src, err := r.loader.Load(ctx, source.Request{Path: path})
	if err != nil {
		return nil, err
	}
	return r.ResolveSource(ctx, src, libraries...)
}

func (r *Resolver) ResolveSource(ctx context.Context, root *source.Source, libraries ...LibrarySource) (*Graph, error) {
	if root == nil {
		return nil, fmt.Errorf("root source required")
	}
	return r.resolve(ctx, root, libraries)
}

// ResolveLibraries loads library sources for a programmatically constructed
// circuit. The graph has no source root (Root is zero).
func (r *Resolver) ResolveLibraries(ctx context.Context, libraries ...LibrarySource) (*Graph, error) {
	return r.resolve(ctx, nil, libraries)
}

func (r *Resolver) resolve(ctx context.Context, root *source.Source, libraries []LibrarySource) (*Graph, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s := &session{resolver: r, graph: &Graph{Sources: source.NewManager(), Units: make(map[source.ID]Unit)}, active: make(map[source.ID]bool), loaded: make(map[requestKey]*source.Source)}
	var err error
	if root != nil {
		src, err := s.intern(root)
		if err != nil {
			return nil, err
		}
		s.graph.Root = src.ID()
		if err := s.visit(ctx, src, r.options.Root); err != nil {
			return nil, err
		}
	}
	for _, lib := range libraries {
		if (lib.Path == "") == (lib.Source == nil) {
			return nil, fmt.Errorf("library requires exactly one path or source")
		}
		var unit *source.Source
		if lib.Source != nil {
			unit, err = s.intern(lib.Source)
		} else {
			unit, err = s.load(ctx, nil, lib.Path)
		}
		if err != nil {
			return nil, fmt.Errorf("external library: %w", err)
		}
		s.graph.Libraries = append(s.graph.Libraries, unit.ID())
		if err := s.visit(ctx, unit, r.dependencyOptions()); err != nil {
			return nil, err
		}
	}
	return s.graph, nil
}

func (s *session) intern(src *source.Source) (*source.Source, error) {
	if src != nil {
		if old, ok := s.graph.Sources.Lookup(src.Name()); ok && old.Text() != src.Text() {
			return nil, fmt.Errorf("source %q changed during compilation", src.Name())
		}
	}
	return s.graph.Sources.Add(src)
}

func (s *session) load(ctx context.Context, parent *source.Source, path string) (*source.Source, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	key := requestKey{path: path}
	if parent != nil {
		key.parent = parent.ID()
	}
	if src, ok := s.loaded[key]; ok {
		return src, nil
	}
	if s.resolver.loader == nil {
		return nil, fmt.Errorf("source loader required for %q", path)
	}
	src, err := s.resolver.loader.Load(ctx, source.Request{Parent: parent, Path: path})
	if err != nil {
		return nil, err
	}
	src, err = s.intern(src)
	if err != nil {
		return nil, err
	}
	s.loaded[key] = src
	return src, nil
}

func (s *session) fail(code, msg string, span source.Span) {
	s.graph.Diagnostics = append(s.graph.Diagnostics, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: code, Message: msg, Span: span})
}

// Dependency documents share lexical policies with the root, but do not
// inherit root-only title or end-of-deck requirements.
func (r *Resolver) dependencyOptions() netlist.Options {
	return netlist.Options{PreprocessorPolicy: r.options.Root.PreprocessorPolicy}
}
