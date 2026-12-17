// Package diagnostic describes source-independent problems and subjects.
package diagnostic

import (
	"fmt"
	"strings"

	"free-spice/pkg/compiler/hir/validation"
)

type Severity string

const (
	Error   Severity = "error"
	Warning Severity = "warning"
)

// Diagnostic identifies a semantic problem, optionally at a HIR occurrence.
// Source attribution is performed separately by the frontend.
type Diagnostic struct {
	Severity Severity        `json:"severity"`
	Code     string          `json:"code"`
	Message  string          `json:"message"`
	Subject  validation.Path `json:"subject,omitempty"`
}

func (d Diagnostic) String() string {
	prefix := ""
	if d.Subject != "" {
		prefix = string(d.Subject) + ": "
	}
	return fmt.Sprintf("%s%s [%s]: %s", prefix, d.Severity, d.Code, d.Message)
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
