package lexer

import "free-spice/pkg/compiler/frontend/netlist/token"

// Compatibility aliases; token owns the shared representation.
type Token = token.Token
type Kind = token.Kind

const (
	Word   = token.Word
	Quoted = token.Quoted
	Assign = token.Assign
)
