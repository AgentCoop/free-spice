package resolver

import (
	"context"
	"fmt"
	"strings"

	"free-spice/pkg/compiler/frontend/netlist"
	"free-spice/pkg/compiler/frontend/netlist/lexer"
	"free-spice/pkg/compiler/frontend/netlist/token"
	"free-spice/pkg/compiler/frontend/preprocessor"
	"free-spice/pkg/compiler/frontend/source"
)

// prepare caches physical preprocessing, never contextual syntax parsing.
func (s *session) prepare(ctx context.Context, src *source.Source, opt netlist.Options) (preprocessor.Result, error) {
	if unit, ok := s.graph.Units[src.ID()]; ok {
		return unit.Prepared, nil
	}
	p, err := preprocessor.Process(ctx, src, preprocessor.Options{FirstLineIsTitle: opt.FirstLineIsTitle, Policy: opt.PreprocessorPolicy})
	if err != nil {
		return preprocessor.Result{}, err
	}
	s.graph.Units[src.ID()] = Unit{Source: src, Prepared: p}
	s.graph.Diagnostics = append(s.graph.Diagnostics, p.Diagnostics...)
	return p, nil
}

func (s *session) visit(ctx context.Context, src *source.Source, opt netlist.Options) error {
	if u, ok := s.graph.Units[src.ID()]; ok && u.Document != nil {
		return nil
	}
	prepared, err := s.prepare(ctx, src, opt)
	if err != nil {
		return err
	}
	lines, err := s.expand(ctx, src, prepared)
	if err != nil {
		return err
	}
	prepared.Lines = lines
	prepared.Diagnostics = nil // already recorded once per source
	result, err := netlist.ParsePreprocessed(ctx, prepared, opt.RequireEnd)
	if err != nil {
		return err
	}
	unit := s.graph.Units[src.ID()]
	unit.Document = result.Document
	s.graph.Units[src.ID()] = unit
	s.graph.Diagnostics = append(s.graph.Diagnostics, result.Diagnostics...)
	return nil
}

// expand performs textual insertion at logical-statement boundaries. Each
// fragment retains its original source. Library imports stay as directives
// and are parsed as separate roots, not spliced into the caller's syntax.
func (s *session) expand(ctx context.Context, src *source.Source, p preprocessor.Result) ([]preprocessor.Line, error) {
	s.active[src.ID()] = true
	s.stack = append(s.stack, src.ID())
	defer func() { delete(s.active, src.ID()); s.stack = s.stack[:len(s.stack)-1] }()
	var out []preprocessor.Line
	for _, line := range p.Lines {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		s.expanded++
		if s.expanded > s.resolver.options.MaxExpandedLines {
			return nil, fmt.Errorf("maximum expanded source line count exceeded")
		}
		// Dependency directives are recognized before final netlist parsing.
		first := strings.Fields(line.Text)
		if len(first) == 0 {
			continue
		}
		name := strings.ToUpper(first[0])
		if name != ".INC" && name != ".INCLUDE" && name != ".LIB" && name != ".ENDL" {
			out = append(out, line)
			continue
		}
		ts, ds := lexer.Scan(line)
		if ds.HasErrors() {
			out = append(out, line)
			continue
		}
		span := line.Span(0, len(line.Text))
		if name == ".ENDL" || (name == ".LIB" && len(ts) != 2) {
			s.fail("unsupported-library-section", "library section syntax is not supported", span)
			out = append(out, line)
			continue
		}
		if len(ts) != 2 || ts[1].Kind == token.Assign {
			out = append(out, line)
			continue
		}
		path := ts[1].Text
		if len(path) >= 2 && ((path[0] == '"' && path[len(path)-1] == '"') || (path[0] == '\'' && path[len(path)-1] == '\'')) {
			path = path[1 : len(path)-1]
		}
		kind := Include
		if name == ".LIB" {
			kind = Library
			out = append(out, line)
		}
		edge := Dependency{From: src.ID(), Kind: kind, Path: path, Location: span}
		child, err := s.load(ctx, src, path)
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			s.graph.Dependencies = append(s.graph.Dependencies, edge)
			s.fail("source-load", err.Error(), span)
			continue
		}
		edge.To = child.ID()
		s.graph.Dependencies = append(s.graph.Dependencies, edge)
		if s.active[child.ID()] {
			var names []string
			for _, id := range s.stack {
				u, _ := s.graph.Sources.Get(id)
				names = append(names, u.Name())
			}
			names = append(names, child.Name())
			s.fail("source-cycle", strings.Join(names, " -> "), span)
			continue
		}
		if len(s.stack) >= s.resolver.options.MaxDepth {
			s.fail("source-depth", "maximum source dependency depth exceeded", span)
			continue
		}
		opt := s.resolver.dependencyOptions()
		if kind == Library {
			if err := s.visit(ctx, child, opt); err != nil {
				return nil, err
			}
			continue
		}
		childPrepared, err := s.prepare(ctx, child, opt)
		if err != nil {
			return nil, err
		}
		expanded, err := s.expand(ctx, child, childPrepared)
		if err != nil {
			return nil, err
		}
		out = append(out, expanded...)
	}
	return out, nil
}
