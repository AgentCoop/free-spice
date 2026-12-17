// Package token defines netlist field tokens independently of the lexer.
package token

import "free-spice/pkg/compiler/frontend/source"

type Kind string

const (
	Word   Kind = "word"
	Quoted Kind = "quoted"
	Assign Kind = "assign"
)

// Token retains a mapped source fragment. Start and End are logical byte
// offsets within the input statement. JSON remains compatible with the
// existing inspection API.
type Token struct {
	Kind     Kind            `json:"kind"`
	Text     string          `json:"text"`
	Span     source.Span     `json:"span"`
	Fragment source.Fragment `json:"-"`
	Start    int             `json:"-"`
	End      int             `json:"-"`
}

func New(kind Kind, line source.Fragment, start, end int) Token {
	f := line.Slice(start, end)
	return Token{Kind: kind, Text: f.Text, Span: f.Span(0, len(f.Text)), Fragment: f, Start: start, End: end}
}
