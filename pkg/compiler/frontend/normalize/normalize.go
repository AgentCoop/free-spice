// Package normalize translates contextual netlist ASTs to source-independent
// definitions. Unsupported syntax fails explicitly; no partial program is
// passed to the core compiler.
package normalize

import "free-spice/pkg/compiler/hir/reference"

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"free-spice/pkg/compiler/frontend/diagnostic"
	"free-spice/pkg/compiler/frontend/netlist/ast"
	"free-spice/pkg/compiler/frontend/provenance"
	"free-spice/pkg/compiler/frontend/resolver"
	"free-spice/pkg/compiler/frontend/source"
	"free-spice/pkg/compiler/hir"
	"free-spice/pkg/compiler/hir/validation"
	core "free-spice/pkg/diagnostic"
	"free-spice/pkg/simulation"
	"free-spice/pkg/simulation/analysis"
)

type Result struct {
	Circuit     *hir.Circuit
	Modules     []hir.Module
	Simulation  simulation.Specification
	Diagnostics diagnostic.List
	Provenance  *provenance.Table
}

type normalizer struct {
	ctx        context.Context
	ds         diagnostic.List
	provenance *provenance.Table
}

func Graph(ctx context.Context, g *resolver.Graph) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	if g == nil {
		return Result{}, fmt.Errorf("missing source graph")
	}
	n := normalizer{ctx: ctx, ds: append(diagnostic.List(nil), g.Diagnostics...), provenance: provenance.New(g.Sources)}
	result := Result{}
	if n.ds.HasErrors() {
		result.Diagnostics = n.ds
		return result, nil
	}
	if g.Root != 0 {
		doc := g.Units[g.Root].Document
		if doc == nil {
			return Result{}, fmt.Errorf("missing root document")
		}
		c := hir.Circuit{Name: doc.Title}
		if c.Name == "" {
			c.Name = doc.File
		}
		n.document(validation.CircuitPath, g.Units[g.Root].Source)
		n.document(validation.CircuitPath.Design(), g.Units[g.Root].Source)
		n.document(simulation.Path, g.Units[g.Root].Source)
		n.declarations(doc.Statements, &c.Design.Scope, &c.Design.Network, &c, &result.Simulation.Analyses, validation.CircuitPath.Design(), 0)
		result.Circuit = &c
	}
	for i, id := range g.Libraries {
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
		doc := g.Units[id].Document
		if doc == nil {
			return Result{}, fmt.Errorf("missing library document %d", id)
		}
		path := validation.ModulePath(i)
		n.document(path, g.Units[id].Source)
		m := hir.Module{Name: doc.File}
		n.declarations(doc.Statements, &m.Scope, nil, nil, nil, path, 0)

		result.Modules = append(result.Modules, m)
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	if !n.ds.HasErrors() {
		p := hir.Program{Modules: result.Modules}
		if result.Circuit != nil {
			p.Circuit = *result.Circuit
		}
		err := hir.CheckIntegrity(p)
		code := "invalid-hir"
		if err == nil {
			err = validation.At(simulation.Path, result.Simulation.Validate())
			code = "invalid-simulation"
		}
		if err != nil {
			d := core.Diagnostic{Severity: core.Error, Code: code, Message: err.Error()}
			var v *validation.ValidationError
			if errors.As(err, &v) {
				d.Subject = v.Path
				d.Message = v.Err.Error()
			}
			n.ds = append(n.ds, n.provenance.Enrich(d))
		}
	}
	result.Diagnostics = n.ds
	result.Provenance = n.provenance
	if n.ds.HasErrors() {
		result.Circuit = nil
		result.Modules = nil
		result.Simulation = simulation.Specification{}
		result.Provenance = nil
	}
	return result, nil
}

func (n *normalizer) document(path validation.Path, src *source.Source) {
	if src != nil {
		n.provenance.Set(path, src.Span(0, len(src.Text())))
	}
}
func (n *normalizer) fail(s source.Span, message string) {
	n.ds = append(n.ds, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "normalization", Message: message, Span: s})
}

func (n *normalizer) declarations(stmts []ast.Statement, scope *hir.Scope, network *hir.Network, c *hir.Circuit, analyses *[]analysis.Analysis, parent validation.Path, depth int) {
	if depth > 128 {
		n.fail(source.Span{}, "maximum declaration nesting depth exceeded")
		return
	}
	for _, s := range stmts {
		if n.ctx.Err() != nil {
			return
		}
		switch s.Kind {
		case ast.ParameterKind:
			for _, p := range s.Parameters {
				i := len(scope.Parameters)
				scope.Parameters = append(scope.Parameters, n.astParameter(p, parent.ScopeParameter(i)))

			}
		case ast.SubcircuitKind:
			if s.Subcircuit == nil {
				n.fail(s.Span, "missing subcircuit")
				continue
			}
			sub := s.Subcircuit
			i := len(scope.Subcircuits)
			path := parent.Subcircuit(i)
			n.provenance.Set(path, s.Span)
			n.provenance.Set(path.Design(), s.Span)
			for i := range sub.Ports {
				if i+2 < len(s.Tokens) {
					n.provenance.Set(path.Port(i), s.Tokens[i+2].Span)
				}
			}
			out := hir.Subcircuit{Name: sub.Name, Ports: hir.Ports(sub.Ports...), Parameters: n.parameters(sub.Parameters, path, "Parameters")}
			n.declarations(sub.Body, &out.Design.Scope, &out.Design.Network, nil, nil, path.Design(), depth+1)
			scope.Subcircuits = append(scope.Subcircuits, out)

		case ast.ModelKind:
			if s.Model == nil {
				n.fail(s.Span, "missing model")
				continue
			}
			i := len(scope.Models)
			path := parent.Model(i)
			if m, ok := n.model(s.Model, s.Span, path); ok {
				n.provenance.Set(path, s.Span)
				scope.Models = append(scope.Models, m)

			}
		case ast.ElementKind:
			if s.Element == nil {
				n.fail(s.Span, "missing element")
				continue
			}
			if network == nil {
				n.fail(s.Span, "electrical instances in a library root are unsupported")
				continue
			}
			if s.Element.Prefix == "X" {
				i := len(network.Instances)
				path := parent.Instance(i)
				d := n.instance(s, path)
				n.provenance.Set(path, s.Span)
				network.Instances = append(network.Instances, d)

			} else {
				i := len(network.Devices)
				path := parent.Device(i)
				d, ok := n.device(s, path)
				if !ok {
					continue
				}
				n.provenance.Set(path, s.Span)
				network.Devices = append(network.Devices, d)

			}
		case ast.AnalysisKind:
			if analyses == nil {
				n.fail(s.Span, "analysis outside root circuit")
				continue
			}
			n.analysis(analyses, s, simulation.AnalysisPath(len(*analyses)))
		case ast.EndKind:
			// Deck terminator has no electrical meaning.
		case ast.DirectiveKind:
			if c != nil && s.Directive != nil && s.Directive.Name == ".GLOBAL" && len(s.Directive.Arguments) > 0 {
				for _, a := range s.Directive.Arguments {
					n.provenance.Set(validation.CircuitPath.GlobalNet(len(c.GlobalNets)), a.Span)
					c.GlobalNets = append(c.GlobalNets, reference.Net{Name: a.Text})
				}
			} else if c != nil && s.Directive != nil && s.Directive.Name == ".TITLE" {
				var words []string
				for _, a := range s.Directive.Arguments {
					words = append(words, a.Text)
				}
				c.Name = strings.Join(words, " ")
				n.provenance.Set(validation.CircuitPath.Field("Name"), s.Span)
			} else {
				n.fail(s.Span, "unsupported directive: "+s.Raw)
			}
		default:
			n.fail(s.Span, "unsupported statement: "+s.Raw)
		}
	}
}
