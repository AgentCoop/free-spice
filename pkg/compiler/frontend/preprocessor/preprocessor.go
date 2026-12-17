package preprocessor

import (
	"context"
	"fmt"
	"free-spice/pkg/compiler/frontend/diagnostic"
	"free-spice/pkg/compiler/frontend/source"
	"strings"
)

// Result contains logical statements for a single source. The title is
// separated from statements only when explicitly selected in Options.
type Result struct {
	Source      *source.Source
	Title       string
	Lines       []Line
	Diagnostics diagnostic.List
}

// Process normalizes a source independently of the netlist parser. Source
// loading, library expansion, and semantic interpretation are separate stages.
func Process(ctx context.Context, src *source.Source, opt Options) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	if src == nil {
		return Result{}, fmt.Errorf("nil preprocessing source")
	}
	policy := DefaultPolicy()
	if opt.Policy != nil {
		policy = *opt.Policy
	}
	result := Result{Source: src, Lines: []Line{}}
	text := src.Text()
	var state commentState
	logical := source.NewFragmentBuilder(src)
	flush := func() {
		if logical.Len() > 0 {
			result.Lines = append(result.Lines, logical.Build())
		}
		logical = source.NewFragmentBuilder(src)
	}
	for off := 0; off < len(text); {
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
		physical := readPhysical(text, off)
		lo, hi := physical.start, physical.end
		if off == 0 && strings.HasPrefix(text, "\xef\xbb\xbf") {
			lo += 3
		}
		// A traditional deck title is raw text, not a SPICE statement.
		if off == 0 && opt.FirstLineIsTitle {
			result.Title = strings.TrimSpace(text[lo:hi])
			off = physical.next
			continue
		}
		lo, hi = trim(text, lo, hi)
		off = physical.next
		if lo == hi || strings.IndexByte(policy.FullLineComments, text[lo]) >= 0 {
			continue
		}
		marker := lo
		continuation := policy.Continuation != 0 && text[lo] == policy.Continuation && (!policy.ContinuationColumnOne || lo == physical.start)
		if continuation {
			if logical.Len() == 0 {
				result.Diagnostics = append(result.Diagnostics, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "orphan-continuation", Message: "continuation without preceding statement", Span: src.Span(marker, marker+1)})
				continue
			}
			lo, hi = trim(text, lo+1, hi)
		} else {
			// A line containing only an inline comment does not interrupt an
			// otherwise valid continuation sequence.
			if strings.IndexByte(policy.InlineComments, text[lo]) >= 0 {
				continue
			}
			flush()
			state.reset()
		}
		hi = state.end(text, lo, hi, policy.InlineComments)
		lo, hi = trim(text, lo, hi)
		if lo == hi {
			continue
		}
		if continuation {
			logical.AppendSynthetic(marker, ' ')
		}
		logical.Append(lo, hi)
	}
	flush()
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	return result, nil
}
