package normalize

import (
	"strings"

	"free-spice/pkg/compiler/frontend/literal"
	"free-spice/pkg/compiler/frontend/netlist/ast"
	"free-spice/pkg/compiler/frontend/netlist/token"
	"free-spice/pkg/compiler/frontend/source"
	"free-spice/pkg/compiler/hir/parameter"
	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/compiler/hir/value"
	"free-spice/pkg/expression"
)

// Only numeric literals and single braced symbolic references are supported
// until the expression parser is implemented. No arithmetic is guessed.
func (n *normalizer) value(text string, span source.Span) value.Value {
	return n.numericValue(text, span)
}

func (n *normalizer) numericValue(text string, span source.Span) value.Numeric {
	if v, err := literal.ParseNumber(text); err == nil {
		return value.Number(v)
	}
	t := strings.TrimSpace(text)
	if len(t) >= 3 && t[0] == '{' && t[len(t)-1] == '}' {
		name := strings.TrimSpace(t[1 : len(t)-1])
		if v, err := literal.ParseNumber(name); err == nil {
			return value.Number(v)
		}
		if identifier(name) {
			e := expression.Var(name)
			n.provenance.Add(e, span)
			return value.Expression(e)
		}
	}
	n.fail(span, "unsupported value (expression parser pending): "+text)
	return nil
}
func identifier(s string) bool {
	if s == "" {
		return false
	}
	for i, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' || i > 0 && c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}
func (n *normalizer) parameter(name string, t token.Token, path validation.Path) parameter.Parameter {
	n.provenance.Set(path, t.Span)
	n.provenance.Set(path.Field("Value"), t.Span)
	return parameter.Parameter{Name: name, Value: n.value(t.Text, t.Span)}
}
func (n *normalizer) astParameter(p ast.Parameter, path validation.Path) parameter.Parameter {
	n.provenance.Set(path, p.Span)
	n.provenance.Set(path.Field("Value"), p.Value.Span)
	return parameter.Parameter{Name: p.Name, Value: n.value(p.Value.Text, p.Value.Span)}
}
func (n *normalizer) parameters(ps []ast.Parameter, parent validation.Path, field string) []parameter.Parameter {
	var out []parameter.Parameter
	for i, p := range ps {
		out = append(out, n.astParameter(p, parent.Index(field, i)))
	}
	return out
}
