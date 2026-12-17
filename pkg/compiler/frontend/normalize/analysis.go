package normalize

import (
	"strings"

	"free-spice/pkg/compiler/frontend/netlist/ast"
	"free-spice/pkg/compiler/frontend/netlist/token"
	"free-spice/pkg/compiler/hir/validation"
	"free-spice/pkg/compiler/hir/value"
	"free-spice/pkg/simulation/analysis"
)

func (n *normalizer) analysisValue(t token.Token, path validation.Path) value.Numeric {
	n.provenance.Set(path, t.Span)
	return n.numericValue(t.Text, t.Span)
}

func (n *normalizer) analysis(analyses *[]analysis.Analysis, s ast.Statement, path validation.Path) {
	if s.Directive == nil {
		n.fail(s.Span, "missing analysis")
		return
	}
	args := s.Directive.Arguments
	var a analysis.Analysis
	switch s.Directive.Name {
	case ".OP":
		if len(args) != 0 {
			break
		}
		a = analysis.OperatingPoint{}
	case ".TRAN":
		if len(args) < 2 || len(args) > 4 {
			break
		}
		config := analysis.Transient{
			OutputStep: n.analysisValue(args[0], path.Field("OutputStep")),
			StopTime:   n.analysisValue(args[1], path.Field("StopTime")),
		}
		if len(args) > 2 {
			v := n.analysisValue(args[2], path.Field("StartTime"))
			config.StartTime = v
		}
		if len(args) > 3 {
			v := n.analysisValue(args[3], path.Field("MaxStep"))
			config.MaxStep = v
		}
		a = config
	case ".AC":
		if len(args) != 4 {
			break
		}
		var mode analysis.SweepMode
		switch strings.ToLower(args[0].Text) {
		case "lin":
			mode = analysis.LinearSweep
		case "dec":
			mode = analysis.DecadeSweep
		case "oct":
			mode = analysis.OctaveSweep
		default:
			n.fail(args[0].Span, "unsupported AC sweep mode: "+args[0].Text)
			return
		}
		sweep := path.Field("Sweep")
		n.provenance.Set(sweep, s.Span)
		n.provenance.Set(sweep.Field("Mode"), args[0].Span)
		a = analysis.AC{Sweep: analysis.FrequencySweep{
			Mode:           mode,
			Points:         n.analysisValue(args[1], sweep.Field("Points")),
			StartFrequency: n.analysisValue(args[2], sweep.Field("StartFrequency")),
			StopFrequency:  n.analysisValue(args[3], sweep.Field("StopFrequency")),
		}}
	}
	if a == nil {
		n.fail(s.Span, "unsupported analysis: "+s.Raw)
		return
	}
	n.provenance.Set(path, s.Span)
	*analyses = append(*analyses, a)
}
