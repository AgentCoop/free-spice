// Package diagnostic augments source-independent problems with physical
// locations for frontend inspection and reporting.
package diagnostic

import "free-spice/pkg/compiler/hir/validation"

import (
	"fmt"
	"free-spice/pkg/compiler/frontend/source"

	core "free-spice/pkg/diagnostic"
	"strings"
)

type Severity = core.Severity

const (
	Error   = core.Error
	Warning = core.Warning
)

type Diagnostic struct {
	Severity Severity        `json:"severity"`
	Code     string          `json:"code"`
	Message  string          `json:"message"`
	Span     source.Span     `json:"span"`
	Subject  validation.Path `json:"subject,omitempty"`
}

func FromCore(d core.Diagnostic, span source.Span) Diagnostic {
	return Diagnostic{Severity: d.Severity, Code: d.Code, Message: d.Message, Span: span, Subject: d.Subject}
}
func (d Diagnostic) Core() core.Diagnostic {
	return core.Diagnostic{Severity: d.Severity, Code: d.Code, Message: d.Message, Subject: d.Subject}
}
func (d Diagnostic) String() string {
	if d.Span.Start.File == "" {
		return d.Core().String()
	}
	return fmt.Sprintf("%s: %s [%s]: %s", d.Span.Start, d.Severity, d.Code, d.Message)
}

type List []Diagnostic

func (l List) HasErrors() bool {
	for _, d := range l {
		if d.Severity == Error {
			return true
		}
	}
	return false
}
func (l List) Error() string {
	var lines []string
	for _, d := range l {
		lines = append(lines, d.String())
	}
	return strings.Join(lines, "\n")
}
