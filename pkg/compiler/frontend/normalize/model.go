package normalize

import (
	"strings"

	"free-spice/pkg/compiler/frontend/netlist/ast"
	"free-spice/pkg/compiler/frontend/netlist/lexer"
	"free-spice/pkg/compiler/frontend/netlist/token"
	"free-spice/pkg/compiler/frontend/source"
	"free-spice/pkg/compiler/hir/model"
	"free-spice/pkg/compiler/hir/validation"
)

// Initial shared model spellings only. Dialect-specific formulations and
// parameter semantics (especially LEVEL) require explicit policies.
func (n *normalizer) model(m *ast.Model, span source.Span, path validation.Path) (model.Model, bool) {
	kinds := map[string]model.Type{"D": model.Diode, "NPN": model.NPN, "PNP": model.PNP, "NMOS": model.NMOS, "PMOS": model.PMOS, "NJF": model.NJFET, "PJF": model.PJFET}
	kind, ok := kinds[strings.ToUpper(m.Type)]
	if !ok {
		n.fail(span, "unsupported model type: "+m.Type)
		return model.Model{}, false
	}
	out := model.Model{Name: m.Name, Type: kind}
	fields := m.Fields
	if len(fields) == 1 && strings.HasPrefix(fields[0].Text, "(") && strings.HasSuffix(fields[0].Text, ")") {
		f := fields[0].Fragment
		if f.SourceMap().Source() == nil {
			n.fail(span, "missing model field source mapping")
			return out, false
		}
		ts, diags := lexer.Scan(f.Slice(1, len(f.Text)-1))
		n.ds = append(n.ds, diags...)
		fields = ts
	}
	for i := 0; i < len(fields); i += 3 {
		if i+2 >= len(fields) || fields[i].Kind != token.Word || !identifier(fields[i].Text) || fields[i+1].Kind != token.Assign {
			n.fail(span, "unsupported model parameter syntax")
			return out, false
		}
		if strings.EqualFold(fields[i].Text, "LEVEL") || strings.EqualFold(fields[i].Text, "VERSION") {
			n.fail(fields[i].Span, "model formulation selection requires dialect normalization")
			return out, false
		}
		paramPath := path.Parameter(len(out.Parameters))
		out.Parameters = append(out.Parameters, n.parameter(strings.ToUpper(fields[i].Text), fields[i+2], paramPath))
		n.provenance.Set(paramPath, source.Span{Start: fields[i].Span.Start, End: fields[i+2].Span.End})
		n.provenance.Set(paramPath.Field("Name"), fields[i].Span)
	}
	return out, true
}
